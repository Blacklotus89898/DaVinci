---
generated_by: calltree
---
# DaVinci · internal/embed/embed_test.go

## TestTokenize
DaVinci · `internal/embed/embed_test.go:8` · go
- Calls: `Tokenize` (internal/embed/embed.go:72)

## TestTokenizeSynonymExpansion
DaVinci · `internal/embed/embed_test.go:34` · go
- Calls: `Tokenize` (internal/embed/embed.go:72)

## TestTermFreq
DaVinci · `internal/embed/embed_test.go:58` · go
- Calls: `TermFreq` (internal/embed/embed.go:92)
- Libraries: math

## TestTermFreqEmpty
DaVinci · `internal/embed/embed_test.go:72` · go
- Calls: `TermFreq` (internal/embed/embed.go:92)

## TestVectorizeIsUnitLength
DaVinci · `internal/embed/embed_test.go:78` · go
- Calls: `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: math

## TestCosineSimIdentical
DaVinci · `internal/embed/embed_test.go:94` · go
- Calls: `CosineSim` (internal/embed/embed.go:139), `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
- Libraries: math

## TestCosineSimZeroVector
DaVinci · `internal/embed/embed_test.go:104` · go
- Calls: `CosineSim` (internal/embed/embed.go:139)

## TestCosineSimDifferentLengths
DaVinci · `internal/embed/embed_test.go:115` · go
- Calls: `CosineSim` (internal/embed/embed.go:139)

## TestBytesRoundtrip
DaVinci · `internal/embed/embed_test.go:123` · go
- Calls: `FromBytes` (internal/embed/embed.go:181), `TermFreq` (internal/embed/embed.go:92), `ToBytes` (internal/embed/embed.go:167), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)

## TestFromBytesWrongLen
DaVinci · `internal/embed/embed_test.go:143` · go
- Calls: `FromBytes` (internal/embed/embed.go:181)

## TestFromBytesEmpty
DaVinci · `internal/embed/embed_test.go:149` · go
- Calls: `FromBytes` (internal/embed/embed.go:181)

## TestTokenizeRaw
DaVinci · `internal/embed/embed_test.go:155` · go
- Calls: `TokenizeRaw` (internal/embed/embed.go:56)

## TestVectorizeDimsGuard
DaVinci · `internal/embed/embed_test.go:170` · go
- Calls: `Vectorize` (internal/embed/embed.go:115)

## TestSmoothedIDF
DaVinci · `internal/embed/embed_test.go:181` · go
- Calls: `SmoothedIDF` (internal/embed/embed.go:109)

## BenchmarkVectorize
DaVinci · `internal/embed/embed_test.go:195` · go
- Calls: `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)

## BenchmarkCosineSim
DaVinci · `internal/embed/embed_test.go:209` · go
- Calls: `CosineSim` (internal/embed/embed.go:139), `TermFreq` (internal/embed/embed.go:92), `Tokenize` (internal/embed/embed.go:72), `Vectorize` (internal/embed/embed.go:115)
