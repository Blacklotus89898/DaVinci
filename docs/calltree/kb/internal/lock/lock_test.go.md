---
generated_by: calltree
---
# DaVinci · internal/lock/lock_test.go

## TestAcquireRelease
DaVinci · `internal/lock/lock_test.go:10` · go
- Calls: `Acquire` (internal/lock/lock.go:24), `acquire` (internal/lock/lock.go:28)
- Libraries: os, path

## TestAcquireStealsStaleLock
DaVinci · `internal/lock/lock_test.go:45` · go
- Calls: `acquire` (internal/lock/lock.go:28)
- Libraries: os, path, time

## TestReleaseDoesNotRemoveForeignLock
DaVinci · `internal/lock/lock_test.go:64` · go
- Calls: `Acquire` (internal/lock/lock.go:24)
- Libraries: os, path
