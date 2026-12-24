---
generated_by: calltree
---
# DaVinci · internal/store/store_test.go

## fakeProvider.Dims
DaVinci · `internal/store/store_test.go:16` · go

## fakeProvider.Embed
DaVinci · `internal/store/store_test.go:18` · go
- Calls: `Normalize` (internal/embed/embed.go:151)

## vecBlobLen
DaVinci · `internal/store/store_test.go:31` · go
- Tests: `TestVectorsSurviveProviderFallback` (internal/store/store_test.go:403)
- Libraries: database, testing

## openTemp
DaVinci · `internal/store/store_test.go:41` · go
- Calls: `Open` (internal/store/store.go:210)
- Tests: `TestCacheIsolation` (internal/store/store_test.go:173), `TestDeleteDocument` (internal/store/store_test.go:278), `TestDeleteNotFound` (internal/store/store_test.go:318), `TestFTSPrefixMatch` (internal/store/store_test.go:326), `TestFTSStrictMarksAndMatchesOnly` (internal/store/quality_test.go:117), `TestHeadingOnlySectionsAreNotIndexed` (internal/store/quality_test.go:53), `TestIngestAndFTSSearch` (internal/store/store_test.go:90), `TestIngestOneIndexesSingleFile` (internal/store/store_test.go:369), `TestLRUCacheHit` (internal/store/store_test.go:154), `TestListDocumentsFilter` (internal/store/store_test.go:262), `TestListDocuments` (internal/store/store_test.go:241), `TestReIngestKeepsUpdatedAtOfUnchangedChunks` (internal/store/quality_test.go:12), `TestReIngestPreservesOtherDocs` (internal/store/store_test.go:201), `TestResultLimit` (internal/store/store_test.go:229), `TestSearchEmptyDB` (internal/store/store_test.go:132), `TestSearchEmptyQuery` (internal/store/store_test.go:143), `TestSearchPathPrefix` (internal/store/store_test.go:460), `TestTagsIndexedAndListed` (internal/store/store_test.go:495), `TestUnchangedChunksKeepVectorsAcrossIngest` (internal/store/store_test.go:437), `TestUpdatedAtRecorded` (internal/store/store_test.go:525), `TestVectorSearchReturnsRelevant` (internal/store/store_test.go:108), `TestVectorsSurviveProviderFallback` (internal/store/store_test.go:403), `TestWriteChunk` (internal/store/store_test.go:185)
- Libraries: path, testing

## seedDocs
DaVinci · `internal/store/store_test.go:53` · go
- Calls: `Ingest` (internal/store/ingest.go:35)
- Tests: `TestCacheIsolation` (internal/store/store_test.go:173), `TestDeleteDocument` (internal/store/store_test.go:278), `TestFTSPrefixMatch` (internal/store/store_test.go:326), `TestIngestAndFTSSearch` (internal/store/store_test.go:90), `TestIngestOneIndexesSingleFile` (internal/store/store_test.go:369), `TestLRUCacheHit` (internal/store/store_test.go:154), `TestListDocuments` (internal/store/store_test.go:241), `TestReIngestPreservesOtherDocs` (internal/store/store_test.go:201), `TestResultLimit` (internal/store/store_test.go:229), `TestSearchEmptyQuery` (internal/store/store_test.go:143), `TestUnchangedChunksKeepVectorsAcrossIngest` (internal/store/store_test.go:437), `TestUpdatedAtRecorded` (internal/store/store_test.go:525), `TestVectorSearchReturnsRelevant` (internal/store/store_test.go:108), `TestVectorsSurviveProviderFallback` (internal/store/store_test.go:403)
- Libraries: os, path, testing

## TestIngestAndFTSSearch
DaVinci · `internal/store/store_test.go:90` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: strings, testing

## TestVectorSearchReturnsRelevant
DaVinci · `internal/store/store_test.go:108` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: strings, testing

## TestSearchEmptyDB
DaVinci · `internal/store/store_test.go:132` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`
- Libraries: testing

## TestSearchEmptyQuery
DaVinci · `internal/store/store_test.go:143` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: testing

## TestLRUCacheHit
DaVinci · `internal/store/store_test.go:154` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: testing

## TestCacheIsolation
DaVinci · `internal/store/store_test.go:173` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: testing

## TestWriteChunk
DaVinci · `internal/store/store_test.go:185` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`
- Guessed: `Store.WriteChunk`? (internal/store/store.go:628)
- Libraries: testing

## TestReIngestPreservesOtherDocs
DaVinci · `internal/store/store_test.go:201` · go
- Calls: `Hybrid` (internal/store/search.go:54), `Ingest` (internal/store/ingest.go:35), `openTemp`, `seedDocs`
- Libraries: os, path, strings, testing

## TestResultLimit
DaVinci · `internal/store/store_test.go:229` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: testing

## TestListDocuments
DaVinci · `internal/store/store_test.go:241` · go
- Calls: `openTemp`, `seedDocs`
- Guessed: `Store.ListDocuments`? (internal/store/store.go:535)
- Libraries: testing

## TestListDocumentsFilter
DaVinci · `internal/store/store_test.go:262` · go
- Calls: `openTemp`
- Guessed: `Store.ListDocuments`? (internal/store/store.go:535), `Store.WriteChunk`? (internal/store/store.go:628)
- Libraries: strings, testing

## TestDeleteDocument
DaVinci · `internal/store/store_test.go:278` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Guessed: `Store.DeleteDocument`? (internal/store/store.go:572), `Store.ListDocuments`? (internal/store/store.go:535)
- Libraries: strings, testing

## TestDeleteNotFound
DaVinci · `internal/store/store_test.go:318` · go
- Calls: `openTemp`
- Guessed: `Store.DeleteDocument`? (internal/store/store.go:572)
- Libraries: testing

## TestFTSPrefixMatch
DaVinci · `internal/store/store_test.go:326` · go
- Calls: `Hybrid` (internal/store/search.go:54), `openTemp`, `seedDocs`
- Libraries: strings, testing

## TestBuildFTSQuerySynonymSafety
DaVinci · `internal/store/store_test.go:347` · go
- Calls: `buildFTSQuery` (internal/store/search.go:260)
- Libraries: strings, testing

## TestIngestOneIndexesSingleFile
DaVinci · `internal/store/store_test.go:369` · go
- Calls: `IngestOne` (internal/store/ingest.go:96), `Search` (internal/store/search.go:28), `openTemp`, `seedDocs`
- Libraries: os, path, strings, testing

## TestVectorsSurviveProviderFallback
DaVinci · `internal/store/store_test.go:403` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `Search` (internal/store/search.go:28), `openTemp`, `seedDocs`, `vecBlobLen`
- Guessed: `Store.SetProvider`? (internal/store/store.go:262)
- Libraries: testing

## TestUnchangedChunksKeepVectorsAcrossIngest
DaVinci · `internal/store/store_test.go:437` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `openTemp`, `seedDocs`
- Guessed: `Store.SetProvider`? (internal/store/store.go:262)
- Libraries: testing

## TestSearchPathPrefix
DaVinci · `internal/store/store_test.go:460` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `Search` (internal/store/search.go:28), `openTemp`
- Libraries: os, path, strings, testing

## TestTagsIndexedAndListed
DaVinci · `internal/store/store_test.go:495` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `Search` (internal/store/search.go:28), `openTemp`
- Guessed: `Store.ListDocuments`? (internal/store/store.go:535)
- Libraries: os, path, strings, testing

## TestUpdatedAtRecorded
DaVinci · `internal/store/store_test.go:525` · go
- Calls: `Search` (internal/store/search.go:28), `openTemp`, `seedDocs`
- Libraries: testing

## TestSchemaMigrationFromV1
DaVinci · `internal/store/store_test.go:545` · go
- Calls: `Open` (internal/store/store.go:210)
- Libraries: database, path, testing

## BenchmarkIngest
DaVinci · `internal/store/store_test.go:582` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `Open` (internal/store/store.go:210)
- Libraries: os, path, strings, testing

## BenchmarkHybridCold
DaVinci · `internal/store/store_test.go:606` · go
- Calls: `Hybrid` (internal/store/search.go:54), `Ingest` (internal/store/ingest.go:35), `Open` (internal/store/store.go:210)
- Guessed: `LRU.Purge`? (internal/cache/cache.go:60)
- Libraries: os, path, strings, testing

## BenchmarkHybridWarm
DaVinci · `internal/store/store_test.go:626` · go
- Calls: `Hybrid` (internal/store/search.go:54), `Ingest` (internal/store/ingest.go:35), `Open` (internal/store/store.go:210)
- Libraries: os, path, strings, testing
