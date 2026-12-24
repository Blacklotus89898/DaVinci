---
generated_by: calltree
---
# DaVinci · internal/embed/embed.go

## makeStops
DaVinci · `internal/embed/embed.go:38` · go
- Called by: `(module)` (internal/embed/embed.go:1)
- Libraries: strings

## TokenizeRaw
DaVinci · `internal/embed/embed.go:56` · go
- Called by: `buildFTSQuery` (internal/store/search.go:260), `ftsSearch` (internal/store/search.go:65), `termCoverage` (internal/store/search.go:98)
- Tests: `TestTokenizeRaw` (internal/embed/embed_test.go:155)
- Libraries: strings

## Tokenize
DaVinci · `internal/embed/embed.go:72` · go
- Called by: `Store.rebuildVocabAndVectors` (internal/store/store.go:362), `Store.vectorizeChunk` (internal/store/store.go:304), `buildFTSQuery` (internal/store/search.go:260), `vectorSearch` (internal/store/search.go:148)
- Tests: `BenchmarkCosineSim` (internal/embed/embed_test.go:209), `BenchmarkVectorize` (internal/embed/embed_test.go:195), `TestBytesRoundtrip` (internal/embed/embed_test.go:123), `TestCosineSimIdentical` (internal/embed/embed_test.go:94), `TestTokenizeSynonymExpansion` (internal/embed/embed_test.go:34), `TestTokenize` (internal/embed/embed_test.go:8), `TestVectorizeIsUnitLength` (internal/embed/embed_test.go:78)
- Libraries: strings

## TermFreq
DaVinci · `internal/embed/embed.go:92` · go
- Called by: `Store.vectorizeChunk` (internal/store/store.go:304), `vectorSearch` (internal/store/search.go:148)
- Tests: `BenchmarkCosineSim` (internal/embed/embed_test.go:209), `BenchmarkVectorize` (internal/embed/embed_test.go:195), `TestBytesRoundtrip` (internal/embed/embed_test.go:123), `TestCosineSimIdentical` (internal/embed/embed_test.go:94), `TestTermFreqEmpty` (internal/embed/embed_test.go:72), `TestTermFreq` (internal/embed/embed_test.go:58), `TestVectorizeIsUnitLength` (internal/embed/embed_test.go:78)

## SmoothedIDF
DaVinci · `internal/embed/embed.go:109` · go
- Called by: `Store.rebuildVocabAndVectors` (internal/store/store.go:362), `vectorSearch` (internal/store/search.go:148)
- Tests: `TestSmoothedIDF` (internal/embed/embed_test.go:181)
- Libraries: math

## Vectorize
DaVinci · `internal/embed/embed.go:115` · go
- Called by: `Store.vectorizeChunk` (internal/store/store.go:304), `vectorSearch` (internal/store/search.go:148)
- Calls: `Normalize`, `hashTerm`
- Tests: `BenchmarkCosineSim` (internal/embed/embed_test.go:209), `BenchmarkVectorize` (internal/embed/embed_test.go:195), `TestBytesRoundtrip` (internal/embed/embed_test.go:123), `TestCosineSimIdentical` (internal/embed/embed_test.go:94), `TestVectorizeDimsGuard` (internal/embed/embed_test.go:170), `TestVectorizeIsUnitLength` (internal/embed/embed_test.go:78)

## CosineSim
DaVinci · `internal/embed/embed.go:139` · go
- Called by: `vectorSearch` (internal/store/search.go:148)
- Tests: `BenchmarkCosineSim` (internal/embed/embed_test.go:209), `TestCosineSimDifferentLengths` (internal/embed/embed_test.go:115), `TestCosineSimIdentical` (internal/embed/embed_test.go:94), `TestCosineSimZeroVector` (internal/embed/embed_test.go:104)

## Normalize
DaVinci · `internal/embed/embed.go:151` · go
- Called by: `OllamaProvider.embedWith` (internal/embed/ollama.go:51), `Vectorize` (internal/embed/embed.go:115)
- Tests: `fakeProvider.Embed` (internal/store/store_test.go:18)
- Libraries: math

## ToBytes
DaVinci · `internal/embed/embed.go:167` · go
- Called by: `Store.rebuildVocabAndVectors` (internal/store/store.go:362)
- Tests: `TestBytesRoundtrip` (internal/embed/embed_test.go:123)
- Libraries: math

## FromBytes
DaVinci · `internal/embed/embed.go:181` · go
- Called by: `Store.LoadVecs` (internal/store/store.go:488)
- Tests: `TestBytesRoundtrip` (internal/embed/embed_test.go:123), `TestFromBytesEmpty` (internal/embed/embed_test.go:149), `TestFromBytesWrongLen` (internal/embed/embed_test.go:143)
- Libraries: math

## hashTerm
DaVinci · `internal/embed/embed.go:193` · go
- Called by: `Vectorize` (internal/embed/embed.go:115)
- Libraries: hash
