---
generated_by: calltree
---
# DaVinci · mcp/server_test.go

## newTestServer
DaVinci · `mcp/server_test.go:18` · go
- Calls: `NewServer` (mcp/server.go:115), `Open` (internal/store/store.go:210)
- Tests: `TestGetToolEmptyKB` (mcp/server_test.go:373), `TestGetToolExactLookup` (mcp/server_test.go:603), `TestGetToolFiltersToToolsPath` (mcp/server_test.go:346), `TestInitializeFallback` (mcp/server_test.go:104), `TestInitialize` (mcp/server_test.go:83), `TestNotificationNoResponse` (mcp/server_test.go:213), `TestPromptsList` (mcp/server_test.go:325), `TestReadKnowledge` (mcp/quality_test.go:31), `TestResourcesList` (mcp/server_test.go:313), `TestSearchNoResultsTip` (mcp/server_test.go:304), `TestSearchPathPrefix` (mcp/server_test.go:636), `TestToolCallDeleteNotFound` (mcp/server_test.go:296), `TestToolCallDelete` (mcp/server_test.go:268), `TestToolCallListAfterIngest` (mcp/server_test.go:252), `TestToolCallListEmpty` (mcp/server_test.go:242), `TestToolCallMissingQuery` (mcp/server_test.go:197), `TestToolCallSearchEmpty` (mcp/server_test.go:138), `TestToolCallSearchHit` (mcp/server_test.go:156), `TestToolCallWriteEmptyHeading` (mcp/server_test.go:337), `TestToolCallWrite` (mcp/server_test.go:182), `TestToolsList_FourTools` (mcp/server_test.go:226), `TestToolsList` (mcp/server_test.go:114), `TestUnknownMethod` (mcp/server_test.go:205), `TestWriteDemotesAndUpdatesWholeSection` (mcp/server_test.go:560), `newMountServer` (mcp/mount_test.go:15)
- Libraries: log, path

## exchange
DaVinci · `mcp/server_test.go:31` · go
- Guessed: `Server.Run`? (mcp/server.go:126)
- Tests: `TestGetToolEmptyKB` (mcp/server_test.go:373), `TestGetToolExactLookup` (mcp/server_test.go:603), `TestGetToolFiltersToToolsPath` (mcp/server_test.go:346), `TestInitializeFallback` (mcp/server_test.go:104), `TestInitialize` (mcp/server_test.go:83), `TestMountReadAndReadOnly` (mcp/mount_test.go:63), `TestMountSearchShowsFreshness` (mcp/mount_test.go:48), `TestMountSurvivesReingestAndPersonalWrite` (mcp/mount_test.go:89), `TestPromptsList` (mcp/server_test.go:325), `TestResourcesList` (mcp/server_test.go:313), `TestSearchLogsGaps` (mcp/mount_test.go:105), `TestSearchNoResultsTip` (mcp/server_test.go:304), `TestSearchPathPrefix` (mcp/server_test.go:636), `TestToolCallDeleteNotFound` (mcp/server_test.go:296), `TestToolCallDelete` (mcp/server_test.go:268), `TestToolCallListAfterIngest` (mcp/server_test.go:252), `TestToolCallListEmpty` (mcp/server_test.go:242), `TestToolCallMissingQuery` (mcp/server_test.go:197), `TestToolCallSearchEmpty` (mcp/server_test.go:138), `TestToolCallSearchHit` (mcp/server_test.go:156), `TestToolCallWriteEmptyHeading` (mcp/server_test.go:337), `TestToolCallWriteWithDocsPath` (mcp/server_test.go:386), `TestToolCallWrite` (mcp/server_test.go:182), `TestToolsList_FourTools` (mcp/server_test.go:226), `TestToolsList` (mcp/server_test.go:114), `TestUnknownMethod` (mcp/server_test.go:205), `TestWriteDemotesAndUpdatesWholeSection` (mcp/server_test.go:560), `TestWriteWithoutDocsPathRejected` (mcp/server_test.go:658), `call` (mcp/quality_test.go:21)
- Libraries: bufio, encoding, strings

## exchangeAll
DaVinci · `mcp/server_test.go:58` · go
- Guessed: `Server.Run`? (mcp/server.go:126)
- Tests: `TestNotificationNoResponse` (mcp/server_test.go:213)
- Libraries: bufio, encoding, strings

## TestInitialize
DaVinci · `mcp/server_test.go:83` · go
- Calls: `exchange`, `newTestServer`

## TestInitializeFallback
DaVinci · `mcp/server_test.go:104` · go
- Calls: `exchange`, `newTestServer`

## TestToolsList
DaVinci · `mcp/server_test.go:114` · go
- Calls: `exchange`, `newTestServer`

## TestToolCallSearchEmpty
DaVinci · `mcp/server_test.go:138` · go
- Calls: `exchange`, `newTestServer`
- Libraries: strings

## TestToolCallSearchHit
DaVinci · `mcp/server_test.go:156` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `exchange`, `newTestServer`
- Libraries: os, path, strings

## TestToolCallWrite
DaVinci · `mcp/server_test.go:182` · go
- Calls: `exchange`, `newTestServer`
- Libraries: strings

## TestToolCallMissingQuery
DaVinci · `mcp/server_test.go:197` · go
- Calls: `exchange`, `newTestServer`

## TestUnknownMethod
DaVinci · `mcp/server_test.go:205` · go
- Calls: `exchange`, `newTestServer`

## TestNotificationNoResponse
DaVinci · `mcp/server_test.go:213` · go
- Calls: `exchangeAll`, `newTestServer`

## TestToolsList_FourTools
DaVinci · `mcp/server_test.go:226` · go
- Calls: `exchange`, `newTestServer`

## TestToolCallListEmpty
DaVinci · `mcp/server_test.go:242` · go
- Calls: `exchange`, `newTestServer`
- Libraries: strings

## TestToolCallListAfterIngest
DaVinci · `mcp/server_test.go:252` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `exchange`, `newTestServer`
- Libraries: os, path, strings

## TestToolCallDelete
DaVinci · `mcp/server_test.go:268` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `exchange`, `newTestServer`
- Libraries: os, path, strings

## TestToolCallDeleteNotFound
DaVinci · `mcp/server_test.go:296` · go
- Calls: `exchange`, `newTestServer`

## TestSearchNoResultsTip
DaVinci · `mcp/server_test.go:304` · go
- Calls: `exchange`, `newTestServer`
- Libraries: strings

## TestResourcesList
DaVinci · `mcp/server_test.go:313` · go
- Calls: `exchange`, `newTestServer`

## TestPromptsList
DaVinci · `mcp/server_test.go:325` · go
- Calls: `exchange`, `newTestServer`

## TestToolCallWriteEmptyHeading
DaVinci · `mcp/server_test.go:337` · go
- Calls: `exchange`, `newTestServer`

## TestGetToolFiltersToToolsPath
DaVinci · `mcp/server_test.go:346` · go
- Calls: `exchange`, `newTestServer`
- Guessed: `Store.WriteChunk`? (internal/store/store.go:628)
- Libraries: strings

## TestGetToolEmptyKB
DaVinci · `mcp/server_test.go:373` · go
- Calls: `exchange`, `newTestServer`
- Libraries: strings

## TestToolCallWriteWithDocsPath
DaVinci · `mcp/server_test.go:386` · go
- Calls: `NewServer` (mcp/server.go:115), `Open` (internal/store/store.go:210), `exchange`
- Libraries: log, os, path, strings

## TestUpdateSection
DaVinci · `mcp/server_test.go:443` · go
- Calls: `updateSection` (mcp/server.go:644)
- Libraries: strings

## TestNegotiateVersion
DaVinci · `mcp/server_test.go:472` · go
- Calls: `negotiateVersion` (mcp/server.go:1001)

## TestUpdateSectionReplacesWholeSection
DaVinci · `mcp/server_test.go:490` · go
- Calls: `updateSection` (mcp/server.go:644)
- Libraries: strings

## TestUpdateSectionIgnoresFencedHeading
DaVinci · `mcp/server_test.go:507` · go
- Calls: `updateSection` (mcp/server.go:644)
- Libraries: strings

## TestDemoteHeadings
DaVinci · `mcp/server_test.go:524` · go
- Calls: `demoteHeadings` (mcp/server.go:692)
- Libraries: strings

## TestSlugify
DaVinci · `mcp/server_test.go:545` · go
- Calls: `slugify` (mcp/server.go:940)

## TestWriteDemotesAndUpdatesWholeSection
DaVinci · `mcp/server_test.go:560` · go
- Calls: `Search` (internal/store/search.go:28), `exchange`, `newTestServer`
- Guessed: `Store.ListDocuments`? (internal/store/store.go:535)
- Libraries: strings

## TestGetToolExactLookup
DaVinci · `mcp/server_test.go:603` · go
- Calls: `exchange`, `newTestServer`
- Guessed: `Store.WriteChunk`? (internal/store/store.go:628)
- Libraries: strings

## TestSearchPathPrefix
DaVinci · `mcp/server_test.go:636` · go
- Calls: `Ingest` (internal/store/ingest.go:35), `exchange`, `newTestServer`
- Libraries: os, path, strings

## TestWriteWithoutDocsPathRejected
DaVinci · `mcp/server_test.go:658` · go
- Calls: `NewServer` (mcp/server.go:115), `Open` (internal/store/store.go:210), `exchange`
- Libraries: log, path
