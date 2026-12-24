---
generated_by: calltree
---
# DaVinci · internal/gitsync/gitsync.go

## New
DaVinci · `internal/gitsync/gitsync.go:35` · go
- Called by: `main` (cmd/knowledge-service/main.go:30)
- Guessed: `Syncer.git`?
- Tests: `TestCommitAndPushOneFile` (internal/gitsync/gitsync_test.go:52), `TestCommitDeletion` (internal/gitsync/gitsync_test.go:89), `TestCommitRefusesOtherBranch` (internal/gitsync/gitsync_test.go:107), `TestNewRejectsNonRepo` (internal/gitsync/gitsync_test.go:125), `TestWriteCommitsAndPushesWithGitSync` (mcp/quality_test.go:107)
- Libraries: context, fmt, os, strings

## Syncer.Branch
DaVinci · `internal/gitsync/gitsync.go:57` · go
- Called by: `Server.commitFile`? (mcp/server.go:74), `main`? (cmd/knowledge-service/main.go:30)

## Syncer.Commit
DaVinci · `internal/gitsync/gitsync.go:61` · go
- Called by: `IngestOne`? (internal/store/ingest.go:96), `Ingest`? (internal/store/ingest.go:35), `Server.commitFile`? (mcp/server.go:74), `Store.DeleteDocument`? (internal/store/store.go:572), `Store.WriteChunk`? (internal/store/store.go:628), `Store.rebuildVocabAndVectors`? (internal/store/store.go:362)
- Calls: `Syncer.git`
- Tests: `TestCommitAndPushOneFile`? (internal/gitsync/gitsync_test.go:52), `TestCommitDeletion`? (internal/gitsync/gitsync_test.go:89), `TestCommitRefusesOtherBranch`? (internal/gitsync/gitsync_test.go:107)
- Libraries: context, fmt, os, path

## Syncer.Push
DaVinci · `internal/gitsync/gitsync.go:88` · go
- Called by: `Server.pushAsync`? (mcp/server.go:95)
- Calls: `Syncer.git`
- Tests: `TestCommitAndPushOneFile`? (internal/gitsync/gitsync_test.go:52)
- Libraries: context, fmt

## Syncer.git
DaVinci · `internal/gitsync/gitsync.go:101` · go
- Called by: `New`? (internal/gitsync/gitsync.go:35), `Syncer.Commit` (internal/gitsync/gitsync.go:61), `Syncer.Push` (internal/gitsync/gitsync.go:88)
- Guessed: `Server.Run`? (mcp/server.go:126)
- Libraries: fmt, os, strings
