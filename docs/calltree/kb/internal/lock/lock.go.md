---
generated_by: calltree
---
# DaVinci · internal/lock/lock.go

## Acquire
DaVinci · `internal/lock/lock.go:24` · go
- Called by: `Server.pushAsync` (mcp/server.go:95), `Server.toolDelete` (mcp/server.go:780), `Server.toolWrite` (mcp/server.go:560), `main` (cmd/knowledge-service/main.go:32)
- Calls: `acquire`
- Tests: `TestAcquireRelease` (internal/lock/lock_test.go:10), `TestReleaseDoesNotRemoveForeignLock` (internal/lock/lock_test.go:64)

## acquire
DaVinci · `internal/lock/lock.go:28` · go
- Called by: `Acquire` (internal/lock/lock.go:24)
- Tests: `TestAcquireRelease` (internal/lock/lock_test.go:10), `TestAcquireStealsStaleLock` (internal/lock/lock_test.go:45)
- Libraries: fmt, os, strings, time
