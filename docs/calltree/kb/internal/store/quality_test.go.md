---
generated_by: calltree
---
# DaVinci · internal/store/quality_test.go

## TestReIngestKeepsUpdatedAtOfUnchangedChunks
DaVinci · `internal/store/quality_test.go:12` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `openTemp` (internal/store/store_test.go:41)
- Libraries: os, path, strings, testing

## TestHeadingOnlySectionsAreNotIndexed
DaVinci · `internal/store/quality_test.go:53` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `openTemp` (internal/store/store_test.go:41)
- Guessed: `Store.ListDocuments`? (internal/store/store.go:535)
- Libraries: os, path, testing

## TestWriteInOneProcessInvalidatesTheOther
DaVinci · `internal/store/quality_test.go:84` · go
- Calls: `Open` (internal/store/store.go:210), `Search` (internal/store/search.go:28)
- Guessed: `Store.WriteChunk`? (internal/store/store.go:628)
- Libraries: path, testing

## TestFTSStrictMarksAndMatchesOnly
DaVinci · `internal/store/quality_test.go:117` · go
- Calls: `Search` (internal/store/search.go:28), `openTemp` (internal/store/store_test.go:41)
- Guessed: `Store.WriteChunk`? (internal/store/store.go:628)
- Libraries: testing
