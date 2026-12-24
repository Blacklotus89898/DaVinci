---
generated_by: calltree
---
# DaVinci · mcp/quality_test.go

## call
DaVinci · `mcp/quality_test.go:21` · go
- Calls: `exchange` (mcp/server_test.go:31)
- Tests: `TestMountReadAndReadOnly` (registers) (mcp/mount_test.go:63), `TestReadKnowledge` (mcp/quality_test.go:31), `TestWriteCommitsAndPushesWithGitSync` (mcp/quality_test.go:107)
- Libraries: encoding, testing

## TestReadKnowledge
DaVinci · `mcp/quality_test.go:31` · go
- Calls: `call`, `newTestServer` (mcp/server_test.go:18)
- Libraries: strings, testing

## TestScoreLabelORFallbackIsNotStrong
DaVinci · `mcp/quality_test.go:75` · go
- Calls: `formatResults` (mcp/server.go:1048), `scoreLabel` (mcp/server.go:1021)
- Libraries: strings, testing

## TestPreviewTruncationKeepsValidUTF8
DaVinci · `mcp/quality_test.go:94` · go
- Calls: `formatResults` (mcp/server.go:1048)
- Libraries: strings, testing, unicode

## TestWriteCommitsAndPushesWithGitSync
DaVinci · `mcp/quality_test.go:107` · go
- Calls: `NewServer` (mcp/server.go:115), `New` (internal/gitsync/gitsync.go:35), `Open` (internal/store/store.go:210), `call`
- Guessed: `Server.EnableGitSync`? (mcp/server.go:58), `Server.Wait`? (mcp/server.go:62)
- Libraries: log, os, path, strings, testing

## TestMatchSectionsSkipsSiblingWithSamePrefix
DaVinci · `mcp/quality_test.go:166` · go
- Calls: `matchSections` (mcp/server.go:523)
- Libraries: testing
