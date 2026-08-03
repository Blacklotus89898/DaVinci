package store

import (
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/blacklotus88888/knowledge-service/internal/chunker"
	"github.com/blacklotus88888/knowledge-service/internal/embed"
)

type pendingDoc struct {
	relPath string
	title   string
	chunks  []chunker.Chunk
}

// Ingest walks docsPath for .md files and re-indexes them into s.
// Documents whose source .md file no longer exists under docsPath are pruned, so
// the index always reflects the current state of the markdown tree.
// After all docs are committed, IDF and vectors are rebuilt over the full corpus
// and the search-result cache is purged.
//
// An unreadable docsPath is an error and leaves the index untouched — a typo'd or
// unmounted path must not be mistaken for "the corpus is now empty". An existing
// but empty directory, by contrast, legitimately prunes the whole index.
func Ingest(s *Store, docsPath string) error {
	docs, err := loadDocs(docsPath)
	if err != nil {
		return err
	}

	if err := writeDocs(s, docs); err != nil {
		return err
	}

	// Prune documents whose source .md files no longer exist in docsPath.
	// This must run even when the walk found nothing, otherwise emptying the docs
	// tree would leave the entire previous index being served as if it were current.
	walked := make(map[string]bool, len(docs))
	for _, d := range docs {
		walked[d.relPath] = true
	}
	if err := pruneStale(s, walked); err != nil {
		return fmt.Errorf("prune stale documents: %w", err)
	}

	// Recompute IDF from the full corpus (all docs, not just the batch) and
	// re-vectorize all chunks so stored vectors match the updated IDF.
	s.rebuildVocabAndVectors()

	// The corpus just changed, so every cached search result is potentially stale.
	// Without this an agent that searches (miss), writes the missing doc, then
	// searches again keeps getting the cached miss for the life of the process.
	s.invalidateVecs()
	InvalidateCache(s)
	return nil
}

// writeDocs upserts every document and its chunks in a single transaction.
func writeDocs(s *Store, docs []pendingDoc) error {
	if len(docs) == 0 {
		return nil
	}

	// Use current in-memory IDF as a placeholder; rebuildVocabAndVectors corrects it.
	s.mu.RLock()
	idf := s.idf
	s.mu.RUnlock()
	idfDefault := embed.SmoothedIDF(idfLen(idf)+10, 0)

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	docStmt, err := tx.Prepare(
		`INSERT INTO documents(path, title) VALUES(?,?)
		 ON CONFLICT(path) DO UPDATE SET title=excluded.title, ingested_at=CURRENT_TIMESTAMP`,
	)
	if err != nil {
		return err
	}
	defer docStmt.Close()

	chunkStmt, err := tx.Prepare(
		`INSERT INTO chunks(doc_id, chunk_idx, heading, content, vector, content_hash) VALUES(?,?,?,?,?,?)
		 ON CONFLICT(doc_id, chunk_idx) DO UPDATE SET
		   heading=excluded.heading, content=excluded.content,
		   vector=excluded.vector, content_hash=excluded.content_hash`,
	)
	if err != nil {
		return err
	}
	defer chunkStmt.Close()

	for _, doc := range docs {
		if _, err := docStmt.Exec(doc.relPath, doc.title); err != nil {
			return fmt.Errorf("insert document %s: %w", doc.relPath, err)
		}

		var docID int64
		if err := tx.QueryRow(`SELECT id FROM documents WHERE path=?`, doc.relPath).Scan(&docID); err != nil {
			return fmt.Errorf("fetch doc id for %s: %w", doc.relPath, err)
		}

		// Snapshot what is already indexed for this doc so unchanged chunks can be
		// left alone instead of being re-embedded.
		existing, err := existingChunks(tx, docID)
		if err != nil {
			return fmt.Errorf("read existing chunks of %s: %w", doc.relPath, err)
		}

		// Delete FTS entries for this doc's existing chunks before replacing them.
		for _, prev := range existing {
			if _, err := tx.Exec(`DELETE FROM chunks_fts WHERE rowid=?`, prev.id); err != nil {
				return err
			}
		}

		// Remove stale chunks (chunk_idx >= new count).
		if _, err := tx.Exec(`DELETE FROM chunks WHERE doc_id=? AND chunk_idx>=?`, docID, len(doc.chunks)); err != nil {
			return err
		}

		wantVecBytes := 4 * s.vectorDims()
		for i, ch := range doc.chunks {
			hash := contentHash(ch.Heading, ch.Content)

			// Skip chunks whose text is byte-identical to what is already indexed
			// and which already carry a usable vector. Without this, a single
			// write_knowledge call re-embedded every chunk in the corpus (~248
			// Ollama HTTP round-trips), blocking the stdio request/response loop
			// for seconds, only for rebuildVocabAndVectors to discard the result.
			if prev, ok := existing[i]; ok && prev.hash == hash && prev.vecBytes == wantVecBytes {
				continue
			}

			v := s.vectorizeChunk(ch.Heading, ch.Content, idf, idfDefault)
			blob := embed.ToBytes(v)
			if _, err := chunkStmt.Exec(docID, i, ch.Heading, ch.Content, blob, hash); err != nil {
				return fmt.Errorf("insert chunk %d of %s: %w", i, doc.relPath, err)
			}
		}

		// Re-insert FTS for this doc's current chunks only.
		if _, err := tx.Exec(
			`INSERT INTO chunks_fts(rowid, heading, content)
			 SELECT id, heading, content FROM chunks WHERE doc_id=?`, docID,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// indexedChunk is the already-persisted state of one chunk of a document.
type indexedChunk struct {
	id       int64
	hash     string // content_hash, empty when written before the v2 migration
	vecBytes int    // length of the stored vector blob, 0 when NULL
}

// existingChunks returns the currently indexed chunks of a document, keyed by chunk_idx.
func existingChunks(tx *sql.Tx, docID int64) (map[int]indexedChunk, error) {
	rows, err := tx.Query(
		`SELECT chunk_idx, id, COALESCE(content_hash, ''), COALESCE(length(vector), 0)
		 FROM chunks WHERE doc_id=?`, docID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int]indexedChunk)
	for rows.Next() {
		var idx int
		var c indexedChunk
		if err := rows.Scan(&idx, &c.id, &c.hash, &c.vecBytes); err != nil {
			return nil, err
		}
		out[idx] = c
	}
	return out, rows.Err()
}

// pruneStale deletes indexed documents whose path was not seen in the current walk.
// Ingest only upserts what it finds; without this, deleted files persist forever.
// Failures are propagated rather than swallowed — a half-pruned index silently
// serving deleted documents is worse than a loud ingest failure.
func pruneStale(s *Store, walked map[string]bool) error {
	rows, err := s.DB.Query(`SELECT path FROM documents`)
	if err != nil {
		return fmt.Errorf("list indexed documents: %w", err)
	}
	var stale []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan document path: %w", err)
		}
		if !walked[p] {
			stale = append(stale, p)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	for _, p := range stale {
		if _, err := s.DeleteDocument(p); err != nil {
			return fmt.Errorf("delete stale document %s: %w", p, err)
		}
	}
	return nil
}

func loadDocs(root string) ([]pendingDoc, error) {
	var docs []pendingDoc
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		data, err := os.ReadFile(p) //nolint:gosec // p comes from filepath.WalkDir within the trusted DOCS_PATH directory
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		chunks := chunker.Split(string(data))
		if len(chunks) == 0 {
			return nil
		}
		title := chunks[0].Heading
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(p), ".md")
		}
		rel, _ := filepath.Rel(root, p)
		docs = append(docs, pendingDoc{relPath: filepath.ToSlash(rel), title: title, chunks: chunks})
		return nil
	})
	return docs, err
}
