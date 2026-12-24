---
generated_by: calltree
---
# DaVinci · internal/store/freshness.go

## DocStatus.Stale
DaVinci · `internal/store/freshness.go:22` · go
- Called by: `DocStatus.Label` (internal/store/freshness.go:31)

## DocStatus.Label
DaVinci · `internal/store/freshness.go:31` · go
- Calls: `DocStatus.Stale`

## Store.DocStatusOf
DaVinci · `internal/store/freshness.go:44` · go
- Called by: `Server.toolSearch` (registers) (mcp/server.go:407)
- Libraries: database

## Store.LogGap
DaVinci · `internal/store/freshness.go:56` · go
- Called by: `Server.toolSearch` (mcp/server.go:407)
- Libraries: database

## Store.Gaps
DaVinci · `internal/store/freshness.go:67` · go
- Called by: `doGaps` (cmd/knowledge/main.go:91)
- Tests: `TestSearchLogsGaps`? (mcp/mount_test.go:105)
- Libraries: database

## pinDate
DaVinci · `internal/store/freshness.go:88` · go
- Called by: `buildDoc` (internal/store/ingest.go:202)
- Calls: `readVerifiedAt`
- Libraries: path, strings

## readVerifiedAt
DaVinci · `internal/store/freshness.go:100` · go
- Called by: `pinDate` (internal/store/freshness.go:88)
- Libraries: bufio, os, strings
