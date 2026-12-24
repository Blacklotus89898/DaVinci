---
generated_by: calltree
---
# DaVinci · mcp/mount_test.go

## newMountServer
DaVinci · `mcp/mount_test.go:15` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `newTestServer` (mcp/server_test.go:18)
- Guessed: `Server.SetMounts`? (mcp/server.go:39)
- Tests: `TestMountReadAndReadOnly` (mcp/mount_test.go:63), `TestMountSearchShowsFreshness` (mcp/mount_test.go:48), `TestMountSurvivesReingestAndPersonalWrite` (mcp/mount_test.go:89), `TestSearchLogsGaps` (mcp/mount_test.go:105)
- Libraries: os, path, testing

## toolText
DaVinci · `mcp/mount_test.go:40` · go
- Tests: `TestMountReadAndReadOnly` (mcp/mount_test.go:63), `TestMountSearchShowsFreshness` (mcp/mount_test.go:48)
- Libraries: testing

## TestMountSearchShowsFreshness
DaVinci · `mcp/mount_test.go:48` · go
- Calls: `exchange` (mcp/server_test.go:31), `newMountServer`, `toolText`
- Libraries: strings, testing

## TestMountReadAndReadOnly
DaVinci · `mcp/mount_test.go:63` · go
- Calls: `exchange` (mcp/server_test.go:31), `newMountServer`, `toolText`
- Registers: `call` (mcp/quality_test.go:21)
- Libraries: os, path, strings, testing

## TestMountSurvivesReingestAndPersonalWrite
DaVinci · `mcp/mount_test.go:89` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `exchange` (mcp/server_test.go:31), `newMountServer`
- Guessed: `Store.ListDocuments`? (internal/store/store.go:535)
- Libraries: testing

## TestSearchLogsGaps
DaVinci · `mcp/mount_test.go:105` · go
- Calls: `exchange` (mcp/server_test.go:31), `newMountServer`
- Guessed: `Store.Gaps`? (internal/store/freshness.go:67)
- Libraries: testing
