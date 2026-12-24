---
generated_by: calltree
---
# DaVinci · internal/store/search.go

## Search
DaVinci · `internal/store/search.go:28` · go
- Called by: `Hybrid` (internal/store/search.go:54), `Server.toolGetTool` (mcp/server.go:855), `Server.toolSearch` (mcp/server.go:407), `doSearch` (cmd/knowledge/main.go:103)
- Calls: `ftsSearch`, `rrfMerge`, `vectorSearch`
- Guessed: `LRU.Get`? (internal/cache/cache.go:29), `LRU.Set`? (internal/cache/cache.go:41), `Store.syncGeneration`? (internal/store/store.go:92)
- Tests: `TestFTSStrictMarksAndMatchesOnly` (internal/store/quality_test.go:117), `TestIngestOneIndexesSingleFile` (internal/store/store_test.go:369), `TestSearchPathPrefix` (internal/store/store_test.go:460), `TestTagsIndexedAndListed` (internal/store/store_test.go:495), `TestUpdatedAtRecorded` (internal/store/store_test.go:525), `TestVectorsSurviveProviderFallback` (internal/store/store_test.go:403), `TestWriteDemotesAndUpdatesWholeSection` (mcp/server_test.go:560), `TestWriteInOneProcessInvalidatesTheOther` (internal/store/quality_test.go:84)
- Libraries: fmt

## Hybrid
DaVinci · `internal/store/search.go:54` · go
- Calls: `Search`
- Guessed: `LRU.Purge`? (internal/cache/cache.go:60)
- Tests: `BenchmarkHybridCold` (internal/store/store_test.go:606), `BenchmarkHybridWarm` (internal/store/store_test.go:626), `TestCacheIsolation` (internal/store/store_test.go:173), `TestDeleteDocument` (internal/store/store_test.go:278), `TestFTSPrefixMatch` (internal/store/store_test.go:326), `TestIngestAndFTSSearch` (internal/store/store_test.go:90), `TestLRUCacheHit` (internal/store/store_test.go:154), `TestReIngestPreservesOtherDocs` (internal/store/store_test.go:201), `TestResultLimit` (internal/store/store_test.go:229), `TestSearchEmptyDB` (internal/store/store_test.go:132), `TestSearchEmptyQuery` (internal/store/store_test.go:143), `TestVectorSearchReturnsRelevant` (internal/store/store_test.go:108), `TestWriteChunk` (internal/store/store_test.go:185)

## InvalidateCache
DaVinci · `internal/store/search.go:62` · go
- Guessed: `LRU.Purge`? (internal/cache/cache.go:60)

## ftsSearch
DaVinci · `internal/store/search.go:65` · go
- Called by: `Search` (internal/store/search.go:28)
- Calls: `TokenizeRaw` (internal/embed/embed.go:56), `buildFTSQuery`, `runFTSQuery`, `termCoverage`

## termCoverage
DaVinci · `internal/store/search.go:98` · go
- Called by: `ftsSearch` (internal/store/search.go:65)
- Calls: `TokenizeRaw` (internal/embed/embed.go:56)
- Libraries: strings

## runFTSQuery
DaVinci · `internal/store/search.go:115` · go
- Called by: `ftsSearch` (internal/store/search.go:65)

## vectorSearch
DaVinci · `internal/store/search.go:148` · go
- Called by: `Search` (internal/store/search.go:28)
- Calls: `CosineSim` (internal/embed/embed.go:139), `SmoothedIDF` (internal/embed/embed.go:109), `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Guessed: `OllamaProvider.Embed`? (internal/embed/ollama.go:47), `Store.LoadVecs`? (internal/store/store.go:488)
- Libraries: sort, strings

## rrfMerge
DaVinci · `internal/store/search.go:214` · go
- Called by: `Search` (internal/store/search.go:28)
- Libraries: sort

## buildFTSQuery
DaVinci · `internal/store/search.go:260` · go
- Called by: `ftsSearch` (internal/store/search.go:65)
- Calls: `TokenizeRaw` (internal/embed/embed.go:56), `Tokenize` (internal/embed/embed.go:72)
- Tests: `TestBuildFTSQuerySynonymSafety` (internal/store/store_test.go:347)
- Libraries: strings
