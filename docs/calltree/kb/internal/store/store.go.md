---
generated_by: calltree
---
# DaVinci · internal/store/store.go

## Store.bumpGeneration
DaVinci · `internal/store/store.go:72` · go
- Called by: `IngestOne`? (internal/store/ingest.go:96), `Ingest`? (internal/store/ingest.go:35), `Store.DeleteDocument` (internal/store/store.go:572), `Store.WriteChunk` (internal/store/store.go:628)

## Store.generation
DaVinci · `internal/store/store.go:84` · go
- Called by: `Open`? (internal/store/store.go:210), `Store.syncGeneration` (internal/store/store.go:92)

## Store.syncGeneration
DaVinci · `internal/store/store.go:92` · go
- Called by: `Search`? (internal/store/search.go:28)
- Calls: `Store.generation`, `Store.reloadIDF`
- Guessed: `LRU.Purge`? (internal/cache/cache.go:60)

## isDupColumnErr
DaVinci · `internal/store/store.go:166` · go
- Called by: `migrateToV2` (internal/store/store.go:173), `migrateToV3` (internal/store/store.go:187)
- Libraries: strings

## migrateToV2
DaVinci · `internal/store/store.go:173` · go
- Called by: `Open` (internal/store/store.go:210)
- Calls: `isDupColumnErr`
- Libraries: fmt

## migrateToV3
DaVinci · `internal/store/store.go:187` · go
- Called by: `Open` (internal/store/store.go:210)
- Calls: `isDupColumnErr`
- Libraries: fmt, strings

## Store.setMeta
DaVinci · `internal/store/store.go:201` · go
- Called by: `Store.SetProvider` (internal/store/store.go:262), `Store.rebuildVocabAndVectors` (internal/store/store.go:362)

## Open
DaVinci · `internal/store/store.go:210` · go
- Called by: `main` (cmd/knowledge-service/main.go:30), `main` (cmd/knowledge/main.go:14)
- Calls: `migrateToV2`, `migrateToV3`
- Guessed: `Store.generation`?, `Store.reloadIDF`?
- Tests: `BenchmarkHybridCold` (internal/store/store_test.go:606), `BenchmarkHybridWarm` (internal/store/store_test.go:626), `BenchmarkIngest` (internal/store/store_test.go:582), `TestSchemaMigrationFromV1` (internal/store/store_test.go:545), `TestToolCallWriteWithDocsPath` (mcp/server_test.go:386), `TestWriteCommitsAndPushesWithGitSync` (mcp/quality_test.go:107), `TestWriteInOneProcessInvalidatesTheOther` (internal/store/quality_test.go:84), `TestWriteWithoutDocsPathRejected` (mcp/server_test.go:658), `newTestServer` (mcp/server_test.go:18), `openTemp` (internal/store/store_test.go:41)
- Libraries: database, fmt

## Store.Close
DaVinci · `internal/store/store.go:256` · go

## Store.SetProvider
DaVinci · `internal/store/store.go:262` · go
- Called by: `applyEmbedConfig`? (cmd/knowledge/main.go:48), `main`? (cmd/knowledge-service/main.go:30)
- Calls: `Store.setMeta`
- Guessed: `OllamaProvider.Dims`? (internal/embed/ollama.go:44)
- Tests: `TestUnchangedChunksKeepVectorsAcrossIngest`? (internal/store/store_test.go:437), `TestVectorsSurviveProviderFallback`? (internal/store/store_test.go:403)
- Libraries: fmt, strconv

## Store.HasProvider
DaVinci · `internal/store/store.go:284` · go
- Called by: `Server.toolSearch`? (mcp/server.go:407)

## Store.SetTFIDFDims
DaVinci · `internal/store/store.go:292` · go
- Called by: `applyEmbedConfig`? (cmd/knowledge/main.go:48), `main`? (cmd/knowledge-service/main.go:30)

## Store.SetMaxConns
DaVinci · `internal/store/store.go:299` · go
- Called by: `main`? (cmd/knowledge-service/main.go:30)

## Store.vectorizeChunk
DaVinci · `internal/store/store.go:304` · go
- Called by: `Store.rebuildVocabAndVectors` (internal/store/store.go:362)
- Calls: `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Guessed: `OllamaProvider.Embed`? (internal/embed/ollama.go:47)

## Store.reloadIDF
DaVinci · `internal/store/store.go:332` · go
- Called by: `Open`? (internal/store/store.go:210), `Store.syncGeneration` (internal/store/store.go:92)

## Store.rebuildVocabAndVectors
DaVinci · `internal/store/store.go:362` · go
- Called by: `IngestOne`? (internal/store/ingest.go:96), `Ingest`? (internal/store/ingest.go:35), `Store.WriteChunk` (internal/store/store.go:628)
- Calls: `SmoothedIDF` (internal/embed/embed.go:109), `Store.setMeta`, `Store.vectorizeChunk`, `ToBytes` (internal/embed/embed.go:167), `Tokenize` (internal/embed/embed.go:72)
- Guessed: `OllamaProvider.Dims`? (internal/embed/ollama.go:44), `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Libraries: strconv

## Store.LoadVecs
DaVinci · `internal/store/store.go:488` · go
- Called by: `vectorSearch`? (internal/store/search.go:148)
- Calls: `FromBytes` (internal/embed/embed.go:181)

## Store.invalidateVecs
DaVinci · `internal/store/store.go:528` · go
- Called by: `Store.DeleteDocument` (internal/store/store.go:572)

## Store.ListDocuments
DaVinci · `internal/store/store.go:535` · go
- Called by: `Server.toolList`? (mcp/server.go:733)
- Tests: `TestDeleteDocument`? (internal/store/store_test.go:278), `TestHeadingOnlySectionsAreNotIndexed`? (internal/store/quality_test.go:53), `TestListDocumentsFilter`? (internal/store/store_test.go:262), `TestListDocuments`? (internal/store/store_test.go:241), `TestMountSurvivesReingestAndPersonalWrite`? (mcp/mount_test.go:89), `TestTagsIndexedAndListed`? (internal/store/store_test.go:495), `TestWriteDemotesAndUpdatesWholeSection`? (mcp/server_test.go:560)
- Libraries: strings

## Store.DeleteDocument
DaVinci · `internal/store/store.go:572` · go
- Called by: `Ingest`? (internal/store/ingest.go:35), `Server.toolDelete`? (mcp/server.go:780)
- Calls: `Store.bumpGeneration`, `Store.invalidateVecs`
- Guessed: `LRU.Purge`? (internal/cache/cache.go:60), `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Tests: `TestDeleteDocument`? (internal/store/store_test.go:278), `TestDeleteNotFound`? (internal/store/store_test.go:318)
- Libraries: fmt

## Store.WriteChunk
DaVinci · `internal/store/store.go:628` · go
- Calls: `Store.bumpGeneration`, `Store.rebuildVocabAndVectors`
- Guessed: `LRU.Purge`? (internal/cache/cache.go:60), `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Tests: `TestFTSStrictMarksAndMatchesOnly`? (internal/store/quality_test.go:117), `TestGetToolExactLookup`? (mcp/server_test.go:603), `TestGetToolFiltersToToolsPath`? (mcp/server_test.go:346), `TestListDocumentsFilter`? (internal/store/store_test.go:262), `TestWriteChunk`? (internal/store/store_test.go:185), `TestWriteInOneProcessInvalidatesTheOther`? (internal/store/quality_test.go:84)
