package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// openTemp opens an in-memory (or temp-file) store for testing.
func openTemp(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// seedDocs writes a small docs tree and ingests it.
func seedDocs(t *testing.T, s *Store) string {
	t.Helper()
	dir := t.TempDir()

	writeFile := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("writeFile %s: %v", name, err)
		}
	}

	writeFile("argocd.md", `# ArgoCD
Overview of ArgoCD deployment.

## OOM Fix
ArgoCD was killed by OOM when too many completed pods accumulated.
Fix: deploy pod-cleanup CronJob to prune pods every 15 minutes.

## Sync Retry
Increase the retry backoff in the ArgoCD configmap to avoid cascade failures.
`)

	writeFile("cilium.md", `# Cilium CNI
Cilium provides eBPF-based networking for Kubernetes.

## Installation
Install Cilium via Helm chart with kubeProxyReplacement enabled.
`)

	if err := Ingest(s, dir); err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	return dir
}

// --- Correctness tests ---

func TestIngestAndFTSSearch(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	results, err := Hybrid(s, "oom fix pod cleanup", 5, false)
	if err != nil {
		t.Fatalf("Hybrid: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected results, got none")
	}
	// Top result should be about OOM.
	top := results[0]
	if !strings.Contains(strings.ToLower(top.Heading+top.Content), "oom") {
		t.Errorf("top result doesn't mention OOM: heading=%q", top.Heading)
	}
}

func TestVectorSearchReturnsRelevant(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	results, err := Hybrid(s, "ebpf networking kubernetes", 5, false)
	if err != nil {
		t.Fatalf("Hybrid: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected results")
	}
	found := false
	for _, r := range results {
		if strings.Contains(strings.ToLower(r.Content+r.Heading), "ebpf") ||
			strings.Contains(strings.ToLower(r.Content), "cilium") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected a Cilium-related result; got: %+v", results)
	}
}

func TestSearchEmptyDB(t *testing.T) {
	s := openTemp(t)
	results, err := Hybrid(s, "anything", 5, false)
	if err != nil {
		t.Fatalf("Hybrid on empty DB: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty DB, got %d", len(results))
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)
	results, err := Hybrid(s, "", 5, false)
	if err != nil {
		t.Fatalf("Hybrid with empty query: %v", err)
	}
	// An empty query (all stop words or empty string) should return 0 results gracefully.
	_ = results
}

func TestLRUCacheHit(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	// Prime the cache.
	r1, _ := Hybrid(s, "argocd sync retry", 3, false)
	// Second call should be a cache hit (same results).
	r2, _ := Hybrid(s, "argocd sync retry", 3, false)

	if len(r1) != len(r2) {
		t.Errorf("cache hit returned different result count: %d vs %d", len(r1), len(r2))
	}
	for i := range r1 {
		if r1[i].ID != r2[i].ID {
			t.Errorf("result[%d] ID differs: %d vs %d", i, r1[i].ID, r2[i].ID)
		}
	}
}

func TestCacheIsolation(t *testing.T) {
	// Two separate Stores must have independent caches.
	s1 := openTemp(t)
	s2 := openTemp(t)
	seedDocs(t, s1)
	// s2 has no data; its cache should be empty regardless of s1.
	results, _ := Hybrid(s2, "argocd", 5, false)
	if len(results) != 0 {
		t.Errorf("s2 should have no results, got %d", len(results))
	}
}

func TestWriteChunk(t *testing.T) {
	s := openTemp(t)
	err := s.WriteChunk("solutions/test.md", "Fix for Foo", "Run kubectl rollout restart to fix foo.")
	if err != nil {
		t.Fatalf("WriteChunk: %v", err)
	}

	results, err := Hybrid(s, "fix foo restart", 5, false)
	if err != nil {
		t.Fatalf("Hybrid after write: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected to find the written chunk")
	}
}

func TestReIngestPreservesOtherDocs(t *testing.T) {
	s := openTemp(t)
	dir := seedDocs(t, s)

	// Re-ingest only the argocd doc (simulate partial re-ingest by adding a new file).
	if err := os.WriteFile(filepath.Join(dir, "new.md"), []byte("# New\n## Section\nNew content.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Ingest(s, dir); err != nil {
		t.Fatalf("re-ingest: %v", err)
	}

	// Cilium doc should still be findable via FTS after re-ingest.
	results, err := Hybrid(s, "cilium ebpf", 5, false)
	if err != nil {
		t.Fatalf("Hybrid: %v", err)
	}
	found := false
	for _, r := range results {
		if strings.Contains(strings.ToLower(r.Content+r.Heading), "cilium") {
			found = true
		}
	}
	if !found {
		t.Error("cilium doc lost from FTS after re-ingest of partial set")
	}
}

func TestIngestInvalidatesSearchCache(t *testing.T) {
	s := openTemp(t)
	dir := seedDocs(t, s)

	// Prime the cache with a miss for a term that does not exist yet.
	const query = "zookeeper ensemble quorum"
	before, err := Hybrid(s, query, 5, false)
	if err != nil {
		t.Fatalf("Hybrid (priming): %v", err)
	}
	if len(before) != 0 {
		t.Fatalf("expected 0 results before the doc exists, got %d", len(before))
	}

	// Add a doc containing that term and re-ingest, exactly as write_knowledge does.
	if err := os.WriteFile(filepath.Join(dir, "zookeeper.md"),
		[]byte("# Zookeeper\n\n## Ensemble Quorum\nA zookeeper ensemble needs a quorum of nodes to elect a leader.\n"),
		0o600); err != nil {
		t.Fatal(err)
	}
	if err := Ingest(s, dir); err != nil {
		t.Fatalf("Ingest: %v", err)
	}

	// Without cache invalidation in Ingest this still returns the cached miss.
	after, err := Hybrid(s, query, 5, false)
	if err != nil {
		t.Fatalf("Hybrid (after write): %v", err)
	}
	if len(after) == 0 {
		t.Fatal("newly ingested doc not found — Ingest did not invalidate the search cache")
	}
	found := false
	for _, r := range after {
		if r.Path == "zookeeper.md" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected zookeeper.md in results, got: %+v", after)
	}
}

func TestIngestEmptyDirPrunesEverything(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	docs, err := s.ListDocuments("")
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if len(docs) == 0 {
		t.Fatal("expected seeded documents before pruning")
	}

	// Point Ingest at an existing but empty directory: every indexed document is
	// now stale and must be pruned, not silently served as if it were current.
	if err := Ingest(s, t.TempDir()); err != nil {
		t.Fatalf("Ingest on empty dir: %v", err)
	}

	docs, err = s.ListDocuments("")
	if err != nil {
		t.Fatalf("ListDocuments after prune: %v", err)
	}
	if len(docs) != 0 {
		t.Errorf("expected an empty store after ingesting an empty dir, got %d docs: %+v", len(docs), docs)
	}

	results, err := Hybrid(s, "argocd oom", 5, false)
	if err != nil {
		t.Fatalf("Hybrid after prune: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected no search results after pruning, got %d", len(results))
	}
}

func TestReIngestSkipsEmbeddingUnchangedChunks(t *testing.T) {
	s := openTemp(t)
	p := newFakeProvider(64)
	s.SetProvider(p)

	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.md", "# A\n\n## Alpha\nAlpha body.\n\n## Beta\nBeta body.\n")
	write("b.md", "# B\n\n## Gamma\nGamma body.\n")

	if err := Ingest(s, dir); err != nil {
		t.Fatalf("first Ingest: %v", err)
	}
	first := p.Calls()
	if first == 0 {
		t.Fatal("expected the first ingest to embed chunks")
	}

	// Second ingest of an unchanged corpus must not embed anything at all.
	p.Reset()
	if err := Ingest(s, dir); err != nil {
		t.Fatalf("second Ingest: %v", err)
	}
	if n := p.Calls(); n != 0 {
		t.Errorf("re-ingest of unchanged corpus made %d embed calls, want 0", n)
	}

	// Changing one section must re-embed only that section, not the whole corpus.
	write("a.md", "# A\n\n## Alpha\nAlpha body REVISED.\n\n## Beta\nBeta body.\n")
	p.Reset()
	if err := Ingest(s, dir); err != nil {
		t.Fatalf("third Ingest: %v", err)
	}
	if n := p.Calls(); n != 1 {
		t.Errorf("edit of one section made %d embed calls, want 1", n)
	}

	// The revised text must actually be searchable, i.e. the skip did not drop it.
	results, err := Hybrid(s, "revised", 5, false)
	if err != nil {
		t.Fatalf("Hybrid: %v", err)
	}
	found := false
	for _, r := range results {
		if strings.Contains(r.Content, "REVISED") {
			found = true
		}
	}
	if !found {
		t.Errorf("revised content not searchable after incremental ingest: %+v", results)
	}
}

func TestReIngestRevectorizesOnProviderDimensionChange(t *testing.T) {
	// Vectors left behind by a differently-dimensioned provider are unusable, so
	// a matching content hash must not be enough to skip them.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("# A\n\n## Alpha\nAlpha body.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(t.TempDir(), "dims.db")

	s1, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	s1.SetProvider(newFakeProvider(64))
	if err := Ingest(s1, dir); err != nil {
		t.Fatalf("Ingest with 64-dim provider: %v", err)
	}
	if err := s1.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	p2 := newFakeProvider(128)
	s2.SetProvider(p2)
	if err := Ingest(s2, dir); err != nil {
		t.Fatalf("Ingest with 128-dim provider: %v", err)
	}
	if p2.Calls() == 0 {
		t.Error("switching to a different-dimension provider did not re-embed anything")
	}
}

func TestOpenMigratesLegacySchema(t *testing.T) {
	// A v1 database has no chunks.content_hash column; Open must add it rather
	// than failing or silently leaving queries broken.
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.DB.Exec(`ALTER TABLE chunks DROP COLUMN content_hash`); err != nil {
		t.Fatalf("simulate v1 schema: %v", err)
	}
	if _, err := s.DB.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatalf("stamp v1: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("reopen legacy db: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })

	has, err := hasColumn(s2.DB, "chunks", "content_hash")
	if err != nil {
		t.Fatalf("hasColumn: %v", err)
	}
	if !has {
		t.Error("migration did not add chunks.content_hash")
	}
	var ver int
	if err := s2.DB.QueryRow(`PRAGMA user_version`).Scan(&ver); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if ver != currentSchemaVersion {
		t.Errorf("user_version = %d after migration, want %d", ver, currentSchemaVersion)
	}

	// And the migrated database still works end to end.
	if err := s2.WriteChunk("solutions/x.md", "Heading", "body text"); err != nil {
		t.Fatalf("WriteChunk on migrated db: %v", err)
	}
}

func TestOpenRejectsNewerSchema(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "future.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.DB.Exec(`PRAGMA user_version = 999`); err != nil {
		t.Fatalf("stamp future version: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := Open(dbPath); err == nil {
		t.Error("expected Open to reject a database from a newer binary")
	}
}

func TestIngestMissingDirIsAnErrorAndKeepsIndex(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	// A missing path is a configuration error, not "the corpus is empty" — the
	// existing index must survive so a typo'd DOCS_PATH cannot wipe the KB.
	if err := Ingest(s, filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Error("expected an error for a missing docs directory")
	}
	docs, _ := s.ListDocuments("")
	if len(docs) == 0 {
		t.Error("index was wiped by a failed ingest of a missing directory")
	}
}

func TestResultLimit(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)
	results, err := Hybrid(s, "kubernetes", 1, false)
	if err != nil {
		t.Fatalf("Hybrid: %v", err)
	}
	if len(results) > 1 {
		t.Errorf("expected ≤1 result with limit=1, got %d", len(results))
	}
}

func TestListDocuments(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	docs, err := s.ListDocuments("")
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	if len(docs) < 2 {
		t.Fatalf("expected ≥2 docs, got %d", len(docs))
	}
	for _, d := range docs {
		if d.Path == "" {
			t.Error("doc has empty path")
		}
		if len(d.Headings) == 0 {
			t.Errorf("doc %s has no headings", d.Path)
		}
	}
}

func TestListDocumentsFilter(t *testing.T) {
	s := openTemp(t)
	_ = s.WriteChunk("solutions/foo.md", "Foo Fix", "Content.")
	_ = s.WriteChunk("runbooks/bar.md", "Bar Guide", "Content.")

	docs, err := s.ListDocuments("solutions/")
	if err != nil {
		t.Fatalf("ListDocuments: %v", err)
	}
	for _, d := range docs {
		if !strings.HasPrefix(d.Path, "solutions/") {
			t.Errorf("filter didn't work: got path %q", d.Path)
		}
	}
}

func TestDeleteDocument(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	// Confirm searchable before delete.
	r1, _ := Hybrid(s, "argocd oom", 5, false)
	if len(r1) == 0 {
		t.Fatal("expected results before delete")
	}

	// Find the path of the argocd doc.
	docs, _ := s.ListDocuments("")
	var argoPath string
	for _, d := range docs {
		if strings.Contains(d.Path, "argocd") {
			argoPath = d.Path
			break
		}
	}
	if argoPath == "" {
		t.Fatal("could not find argocd doc path")
	}

	n, err := s.DeleteDocument(argoPath)
	if err != nil {
		t.Fatalf("DeleteDocument: %v", err)
	}
	if n == 0 {
		t.Error("expected chunks > 0 deleted")
	}

	// Should no longer appear in search.
	r2, _ := Hybrid(s, "argocd oom", 5, false)
	for _, r := range r2 {
		if r.Path == argoPath {
			t.Errorf("deleted doc still in results: %+v", r)
		}
	}
}

func TestDeleteNotFound(t *testing.T) {
	s := openTemp(t)
	_, err := s.DeleteDocument("does-not-exist.md")
	if err == nil {
		t.Error("expected error for nonexistent path")
	}
}

func TestFTSPrefixMatch(t *testing.T) {
	s := openTemp(t)
	seedDocs(t, s)

	// "kube" should match "Kubernetes" via prefix query.
	results, err := Hybrid(s, "kube cilium", 5, false)
	if err != nil {
		t.Fatalf("Hybrid: %v", err)
	}
	found := false
	for _, r := range results {
		if strings.Contains(strings.ToLower(r.Content+r.Heading), "cilium") ||
			strings.Contains(strings.ToLower(r.Content+r.Heading), "kubernetes") {
			found = true
		}
	}
	if !found {
		t.Errorf("prefix query 'kube' didn't match 'Kubernetes'; results: %+v", results)
	}
}

func TestBuildFTSQuerySynonymSafety(t *testing.T) {
	// AND query must use raw tokens only — no SRE synonym expansion.
	// "OOMKilled" should produce AND query with "oomkilled*" only, not "oom*".
	// If "oom*" were injected into the AND query it would fail recall for docs
	// that only write "OOMKilled" (FTS5 treats it as one token, not two).
	andQ, orQ := buildFTSQuery("OOMKilled")
	if andQ != "oomkilled*" {
		t.Errorf("AND query = %q; want 'oomkilled*' (no synonym injection)", andQ)
	}
	// OR query may include expansion tokens for broader recall — we only assert the AND is clean.
	_ = orQ

	// Multi-token: AND must not include synonym-only tokens.
	andQ2, _ := buildFTSQuery("OOMKilled pod")
	if strings.Contains(andQ2, "oom*") && strings.Contains(andQ2, "AND") {
		// "oom*" in an AND expression next to "oomkilled*" would break recall
		t.Errorf("AND query %q contains synonym token 'oom*' which breaks AND recall", andQ2)
	}
}

// --- Benchmarks ---

func BenchmarkIngest(b *testing.B) {
	dir := b.TempDir()
	md := `# Bench Doc
## Section Alpha
Alpha content about Kubernetes deployments and pod restarts.

## Section Beta
Beta content about ArgoCD sync and retry logic and backoff.

## Section Gamma
Gamma content about Cilium CNI eBPF networking and routing.
`
	for i := 0; i < 20; i++ {
		path := filepath.Join(dir, strings.Repeat("a", i+1)+".md")
		_ = os.WriteFile(path, []byte(md), 0o600)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, _ := Open(filepath.Join(b.TempDir(), "bench.db"))
		_ = Ingest(s, dir)
		_ = s.Close()
	}
}

func BenchmarkHybridCold(b *testing.B) {
	s, _ := Open(filepath.Join(b.TempDir(), "bench.db"))
	defer s.Close() //nolint:errcheck
	dir := b.TempDir()
	md := `# Doc
## Section
Kubernetes ArgoCD pod deployment sync failed OOM disk pressure Cilium eBPF networking.
`
	for i := 0; i < 20; i++ {
		_ = os.WriteFile(filepath.Join(dir, strings.Repeat("d", i+1)+".md"), []byte(md), 0o600)
	}
	_ = Ingest(s, dir)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.lru.Purge()
		_, _ = Hybrid(s, "kubernetes pod oom fix", 5, false)
	}
}

func BenchmarkHybridWarm(b *testing.B) {
	s, _ := Open(filepath.Join(b.TempDir(), "bench.db"))
	defer s.Close() //nolint:errcheck
	dir := b.TempDir()
	md := `# Doc
## Section
Kubernetes ArgoCD pod deployment sync failed OOM disk pressure Cilium eBPF networking.
`
	for i := 0; i < 20; i++ {
		_ = os.WriteFile(filepath.Join(dir, strings.Repeat("e", i+1)+".md"), []byte(md), 0o600)
	}
	_ = Ingest(s, dir)
	_, _ = Hybrid(s, "kubernetes pod oom fix", 5, false) // prime cache

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Hybrid(s, "kubernetes pod oom fix", 5, false)
	}
}
