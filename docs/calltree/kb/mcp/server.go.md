---
generated_by: calltree
---
# DaVinci · mcp/server.go

## Server.SetMounts
DaVinci · `mcp/server.go:39` · go
- Called by: `main`? (cmd/knowledge-service/main.go:30)
- Tests: `newMountServer`? (mcp/mount_test.go:15)

## Server.mountOf
DaVinci · `mcp/server.go:42` · go
- Called by: `Server.toolDelete` (mcp/server.go:780), `Server.toolRead` (mcp/server.go:456), `Server.toolWrite` (mcp/server.go:560)
- Libraries: strings

## readOnlyErr
DaVinci · `mcp/server.go:52` · go
- Called by: `Server.toolDelete` (mcp/server.go:780), `Server.toolWrite` (mcp/server.go:560)
- Libraries: fmt

## Server.EnableGitSync
DaVinci · `mcp/server.go:58` · go
- Called by: `main`? (cmd/knowledge-service/main.go:30)
- Tests: `TestWriteCommitsAndPushesWithGitSync`? (mcp/quality_test.go:107)

## Server.Wait
DaVinci · `mcp/server.go:62` · go
- Called by: `main`? (cmd/knowledge-service/main.go:30)
- Tests: `TestWriteCommitsAndPushesWithGitSync`? (mcp/quality_test.go:107)
- Libraries: log, sync, time

## Server.commitFile
DaVinci · `mcp/server.go:74` · go
- Called by: `Server.toolDelete` (mcp/server.go:780), `Server.toolWrite` (mcp/server.go:560)
- Calls: `Server.pushAsync`, `Syncer.Branch` (internal/gitsync/gitsync.go:57), `Syncer.Commit` (internal/gitsync/gitsync.go:61)
- Libraries: errors, log

## Server.pushAsync
DaVinci · `mcp/server.go:95` · go
- Called by: `Server.commitFile` (mcp/server.go:74)
- Calls: `Acquire` (internal/lock/lock.go:24), `Server.lockPath`, `Syncer.Push` (internal/gitsync/gitsync.go:88)
- Libraries: log, sync

## NewServer
DaVinci · `mcp/server.go:115` · go
- Called by: `main` (cmd/knowledge-service/main.go:30)
- Tests: `TestToolCallWriteWithDocsPath` (mcp/server_test.go:386), `TestWriteCommitsAndPushesWithGitSync` (mcp/quality_test.go:107), `TestWriteWithoutDocsPathRejected` (mcp/server_test.go:658), `newTestServer` (mcp/server_test.go:18)

## Server.lockPath
DaVinci · `mcp/server.go:120` · go
- Called by: `Server.pushAsync` (mcp/server.go:95), `Server.toolDelete` (mcp/server.go:780), `Server.toolWrite` (mcp/server.go:560)
- Libraries: path

## Server.Run
DaVinci · `mcp/server.go:126` · go
- Called by: `Syncer.git`? (internal/gitsync/gitsync.go:101), `main`? (cmd/knowledge-service/main.go:30)
- Calls: `Server.handle`
- Tests: `exchangeAll` (mcp/server_test.go:58), `exchange` (mcp/server_test.go:31)
- Libraries: bufio, encoding, log

## Server.HandleRequest
DaVinci · `mcp/server.go:148` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:151)
- Calls: `Server.handle`, `Server.replyErr`
- Libraries: encoding

## OpenAITools
DaVinci · `mcp/server.go:161` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:151)
- Calls: `toolsList`

## Server.reply
DaVinci · `mcp/server.go:197` · go
- Called by: `Server.handle` (mcp/server.go:207), `Server.toolDelete` (mcp/server.go:780), `Server.toolGetTool` (mcp/server.go:855), `Server.toolList` (mcp/server.go:733), `Server.toolRead` (mcp/server.go:456), `Server.toolSearch` (mcp/server.go:407), `Server.toolWrite` (mcp/server.go:560)
- Libraries: encoding

## Server.replyErr
DaVinci · `mcp/server.go:201` · go
- Called by: `Server.HandleRequest` (mcp/server.go:148), `Server.handleToolCall` (mcp/server.go:376), `Server.handle` (mcp/server.go:207), `Server.toolDelete` (mcp/server.go:780), `Server.toolGetTool` (mcp/server.go:855), `Server.toolList` (mcp/server.go:733), `Server.toolRead` (mcp/server.go:456), `Server.toolSearch` (mcp/server.go:407), `Server.toolWrite` (mcp/server.go:560)
- Libraries: encoding

## Server.handle
DaVinci · `mcp/server.go:207` · go
- Called by: `Server.HandleRequest` (mcp/server.go:148), `Server.Run` (mcp/server.go:126)
- Calls: `Server.handleToolCall`, `Server.replyErr`, `Server.reply`, `negotiateVersion`, `toolsList`
- Libraries: encoding, fmt, log

## toolsList
DaVinci · `mcp/server.go:250` · go
- Called by: `OpenAITools` (mcp/server.go:161), `Server.handle` (mcp/server.go:207)

## Server.handleToolCall
DaVinci · `mcp/server.go:376` · go
- Called by: `Server.handle` (mcp/server.go:207)
- Calls: `Server.replyErr`, `Server.toolDelete`, `Server.toolGetTool`, `Server.toolList`, `Server.toolRead`, `Server.toolSearch`, `Server.toolWrite`
- Libraries: encoding, fmt

## Server.toolSearch
DaVinci · `mcp/server.go:407` · go
- Called by: `Server.handleToolCall` (mcp/server.go:376)
- Calls: `Search` (internal/store/search.go:28), `Server.replyErr`, `Server.reply`, `Store.HasProvider` (internal/store/store.go:284), `Store.LogGap` (internal/store/freshness.go:56), `allWeak`, `formatResults`
- Registers: `Store.DocStatusOf` (internal/store/freshness.go:44)
- Libraries: encoding, log, strings

## Server.toolRead
DaVinci · `mcp/server.go:456` · go
- Called by: `Server.handleToolCall` (mcp/server.go:376)
- Calls: `Server.mountOf`, `Server.replyErr`, `Server.reply`, `Split` (internal/chunker/chunker.go:31), `matchSections`, `safeFilePath`
- Libraries: encoding, fmt, os, strings, unicode

## matchSections
DaVinci · `mcp/server.go:523` · go
- Called by: `Server.toolRead` (mcp/server.go:456)
- Calls: `isPartOf`
- Tests: `TestMatchSectionsSkipsSiblingWithSamePrefix` (mcp/quality_test.go:166)
- Libraries: strings

## isPartOf
DaVinci · `mcp/server.go:537` · go
- Called by: `matchSections` (mcp/server.go:523)
- Libraries: strings

## Server.toolWrite
DaVinci · `mcp/server.go:560` · go
- Called by: `Server.handleToolCall` (mcp/server.go:376)
- Calls: `Acquire` (internal/lock/lock.go:24), `IngestOne` (internal/store/ingest.go:96), `Server.commitFile`, `Server.lockPath`, `Server.mountOf`, `Server.replyErr`, `Server.reply`, `demoteHeadings`, `readOnlyErr`, `safeFilePath`, `upsertMarkdownSection`
- Libraries: encoding, fmt, log, os, path, strings

## upsertMarkdownSection
DaVinci · `mcp/server.go:626` · go
- Called by: `Server.toolWrite` (mcp/server.go:560)
- Calls: `updateSection`
- Libraries: os, path, strings

## updateSection
DaVinci · `mcp/server.go:644` · go
- Called by: `upsertMarkdownSection` (mcp/server.go:626)
- Calls: `headingLevel`, `isFenceLine`
- Tests: `TestUpdateSectionIgnoresFencedHeading` (mcp/server_test.go:507), `TestUpdateSectionReplacesWholeSection` (mcp/server_test.go:490), `TestUpdateSection` (mcp/server_test.go:443)
- Libraries: strings

## demoteHeadings
DaVinci · `mcp/server.go:692` · go
- Called by: `Server.toolWrite` (mcp/server.go:560)
- Calls: `headingLevel`, `isFenceLine`
- Tests: `TestDemoteHeadings` (mcp/server_test.go:524)
- Libraries: strings

## isFenceLine
DaVinci · `mcp/server.go:711` · go
- Called by: `demoteHeadings` (mcp/server.go:692), `updateSection` (mcp/server.go:644)
- Libraries: strings

## headingLevel
DaVinci · `mcp/server.go:718` · go
- Called by: `demoteHeadings` (mcp/server.go:692), `updateSection` (mcp/server.go:644)

## Server.toolList
DaVinci · `mcp/server.go:733` · go
- Called by: `Server.handleToolCall` (mcp/server.go:376)
- Calls: `Server.replyErr`, `Server.reply`, `Store.ListDocuments` (internal/store/store.go:535)
- Libraries: encoding, fmt, log, strings

## Server.toolDelete
DaVinci · `mcp/server.go:780` · go
- Called by: `Server.handleToolCall` (mcp/server.go:376)
- Calls: `Acquire` (internal/lock/lock.go:24), `Server.commitFile`, `Server.lockPath`, `Server.mountOf`, `Server.replyErr`, `Server.reply`, `Store.DeleteDocument` (internal/store/store.go:572), `readOnlyErr`, `safeFilePath`
- Libraries: encoding, fmt, log, os, strings

## Server.toolGetTool
DaVinci · `mcp/server.go:855` · go
- Called by: `Server.handleToolCall` (mcp/server.go:376)
- Calls: `Search` (internal/store/search.go:28), `Server.replyErr`, `Server.reply`, `Split` (internal/chunker/chunker.go:31), `extractCodeBlock`, `formatToolFile`, `safeFilePath`, `slugify`
- Libraries: encoding, fmt, os, strings

## formatToolFile
DaVinci · `mcp/server.go:921` · go
- Called by: `Server.toolGetTool` (mcp/server.go:855)
- Calls: `extractCodeBlock`
- Libraries: fmt, strings

## slugify
DaVinci · `mcp/server.go:940` · go
- Called by: `Server.toolGetTool` (mcp/server.go:855)
- Tests: `TestSlugify` (mcp/server_test.go:545)
- Libraries: strings

## extractCodeBlock
DaVinci · `mcp/server.go:960` · go
- Called by: `Server.toolGetTool` (mcp/server.go:855), `formatToolFile` (mcp/server.go:921)
- Libraries: strings

## safeFilePath
DaVinci · `mcp/server.go:984` · go
- Called by: `Server.toolDelete` (mcp/server.go:780), `Server.toolGetTool` (mcp/server.go:855), `Server.toolRead` (mcp/server.go:456), `Server.toolWrite` (mcp/server.go:560)
- Libraries: fmt, path, strings

## negotiateVersion
DaVinci · `mcp/server.go:1001` · go
- Called by: `Server.handle` (mcp/server.go:207)
- Tests: `TestNegotiateVersion` (mcp/server_test.go:472)

## scoreLabel
DaVinci · `mcp/server.go:1021` · go
- Called by: `allWeak` (mcp/server.go:1037), `formatResults` (mcp/server.go:1048)
- Tests: `TestScoreLabelORFallbackIsNotStrong` (mcp/quality_test.go:75)

## allWeak
DaVinci · `mcp/server.go:1037` · go
- Called by: `Server.toolSearch` (mcp/server.go:407), `formatResults` (mcp/server.go:1048)
- Calls: `scoreLabel`

## formatResults
DaVinci · `mcp/server.go:1048` · go
- Called by: `Server.toolSearch` (mcp/server.go:407)
- Calls: `allWeak`, `formatDate`, `scoreLabel`
- Tests: `TestPreviewTruncationKeepsValidUTF8` (mcp/quality_test.go:94), `TestScoreLabelORFallbackIsNotStrong` (mcp/quality_test.go:75)
- Libraries: fmt, strings, unicode

## formatDate
DaVinci · `mcp/server.go:1094` · go
- Called by: `formatResults` (mcp/server.go:1048)
