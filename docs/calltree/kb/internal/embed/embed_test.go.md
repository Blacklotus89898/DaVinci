---
generated_by: calltree
---
# DaVinci · internal/embed/embed_test.go

## TestTokenize
DaVinci · `internal/embed/embed_test.go:8` · go
- Calls: `Tokenize` (internal/embed/embed.go:72)
- Libraries: testing

## TestTokenizeSynonymExpansion
DaVinci · `internal/embed/embed_test.go:34` · go
- Calls: `Tokenize` (internal/embed/embed.go:72)

## TestTermFreq
DaVinci · `internal/embed/embed_test.go:58` · go
- Calls: `TermFreq` (internal/embed/embed.go:92)
- Libraries: math, testing

## TestTermFreqEmpty
DaVinci · `internal/embed/embed_test.go:72` · go
- Calls: `TermFreq` (internal/embed/embed.go:92)
- Libraries: testing

## TestVectorizeIsUnitLength
DaVinci · `internal/embed/embed_test.go:78` · go
- Calls: `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: math, testing

## TestCosineSimIdentical
DaVinci · `internal/embed/embed_test.go:94` · go
- Calls: `CosineSim` (internal/embed/embed.go:139), `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: math, testing

## TestCosineSimZeroVector
DaVinci · `internal/embed/embed_test.go:104` · go
- Calls: `CosineSim` (internal/embed/embed.go:139)
- Libraries: testing

## TestCosineSimDifferentLengths
DaVinci · `internal/embed/embed_test.go:115` · go
- Calls: `CosineSim` (internal/embed/embed.go:139)
- Libraries: testing

## TestBytesRoundtrip
DaVinci · `internal/embed/embed_test.go:123` · go
- Calls: `FromBytes` (internal/embed/embed.go:181), `TermFreq` (internal/embed/embed.go:92), `ToBytes` (internal/embed/embed.go:167), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: testing

## TestFromBytesWrongLen
DaVinci · `internal/embed/embed_test.go:143` · go
- Calls: `FromBytes` (internal/embed/embed.go:181)
- Libraries: testing

## TestFromBytesEmpty
DaVinci · `internal/embed/embed_test.go:149` · go
- Calls: `FromBytes` (internal/embed/embed.go:181)
- Libraries: testing

## TestTokenizeRaw
DaVinci · `internal/embed/embed_test.go:155` · go
- Calls: `TokenizeRaw` (internal/embed/embed.go:56)
- Libraries: testing

## TestVectorizeDimsGuard
DaVinci · `internal/embed/embed_test.go:170` · go
- Calls: `Vectorize` (internal/embed/embed.go:115)
- Libraries: testing

## TestSmoothedIDF
DaVinci · `internal/embed/embed_test.go:181` · go
- Calls: `SmoothedIDF` (internal/embed/embed.go:109)
- Libraries: testing

## BenchmarkVectorize
DaVinci · `internal/embed/embed_test.go:195` · go
- Calls: `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: testing

## BenchmarkCosineSim
DaVinci · `internal/embed/embed_test.go:209` · go
- Calls: `CosineSim` (internal/embed/embed.go:139), `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: testing
