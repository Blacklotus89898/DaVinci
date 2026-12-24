---
generated_by: calltree
---
# DaVinci · internal/store/ingest.go

## Ingest
DaVinci · `internal/store/ingest.go:35` · go
- Called by: `doIngest` (cmd/knowledge/main.go:67), `main` (cmd/knowledge-service/main.go:30)
- Calls: `LRU.Purge` (internal/cache/cache.go:60), `Store.DeleteDocument` (internal/store/store.go:572), `Store.bumpGeneration` (internal/store/store.go:72), `Store.rebuildVocabAndVectors` (internal/store/store.go:362), `ingestDoc`, `loadDocs`
- Guessed: `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Tests: `BenchmarkHybridCold` (internal/store/store_test.go:606), `BenchmarkHybridWarm` (internal/store/store_test.go:626), `BenchmarkIngest` (internal/store/store_test.go:582), `TestHeadingOnlySectionsAreNotIndexed` (internal/store/quality_test.go:53), `TestMountSurvivesReingestAndPersonalWrite` (mcp/mount_test.go:89), `TestReIngestKeepsUpdatedAtOfUnchangedChunks` (internal/store/quality_test.go:12), `TestReIngestPreservesOtherDocs` (internal/store/store_test.go:201), `TestSearchPathPrefix` (internal/store/store_test.go:460), `TestSearchPathPrefix` (mcp/server_test.go:636), `TestTagsIndexedAndListed` (internal/store/store_test.go:495), `TestToolCallDelete` (mcp/server_test.go:268), `TestToolCallListAfterIngest` (mcp/server_test.go:252), `TestToolCallSearchHit` (mcp/server_test.go:156), `TestUnchangedChunksKeepVectorsAcrossIngest` (internal/store/store_test.go:437), `TestVectorsSurviveProviderFallback` (internal/store/store_test.go:403), `newMountServer` (mcp/mount_test.go:15), `seedDocs` (internal/store/store_test.go:53)
- Libraries: database, fmt

## IngestOne
DaVinci · `internal/store/ingest.go:96` · go
- Called by: `Server.toolWrite` (mcp/server.go:560)
- Calls: `LRU.Purge` (internal/cache/cache.go:60), `Store.bumpGeneration` (internal/store/store.go:72), `Store.rebuildVocabAndVectors` (internal/store/store.go:362), `buildDoc`, `ingestDoc`
- Guessed: `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Tests: `TestIngestOneIndexesSingleFile` (internal/store/store_test.go:369)
- Libraries: database, fmt, os, path

## ingestDoc
DaVinci · `internal/store/ingest.go:129` · go
- Called by: `IngestOne` (internal/store/ingest.go:96), `Ingest` (internal/store/ingest.go:35)
- Libraries: database, fmt

## buildDoc
DaVinci · `internal/store/ingest.go:202` · go
- Called by: `IngestOne` (internal/store/ingest.go:96), `loadDocs` (internal/store/ingest.go:238)
- Calls: `FreshnessOf` (internal/chunker/chunker.go:136), `Split` (internal/chunker/chunker.go:31), `Tags` (internal/chunker/chunker.go:172), `pinDate` (internal/store/freshness.go:88)
- Libraries: fmt, path, strings

## loadDocs
DaVinci · `internal/store/ingest.go:238` · go
- Called by: `Ingest` (internal/store/ingest.go:35)
- Calls: `buildDoc`
- Libraries: fmt, io, os, path, strings
