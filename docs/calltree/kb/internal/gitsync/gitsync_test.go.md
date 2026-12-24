---
generated_by: calltree
---
# DaVinci · internal/gitsync/gitsync_test.go

## run
DaVinci · `internal/gitsync/gitsync_test.go:13` · go
- Tests: `TestCommitAndPushOneFile` (internal/gitsync/gitsync_test.go:52), `TestCommitRefusesOtherBranch` (internal/gitsync/gitsync_test.go:107), `newClone` (internal/gitsync/gitsync_test.go:26)
- Libraries: os, strings, testing

## newClone
DaVinci · `internal/gitsync/gitsync_test.go:26` · go
- Calls: `run`
- Tests: `TestCommitAndPushOneFile` (internal/gitsync/gitsync_test.go:52), `TestCommitDeletion` (internal/gitsync/gitsync_test.go:89), `TestCommitRefusesOtherBranch` (internal/gitsync/gitsync_test.go:107)
- Libraries: os, path, testing

## TestCommitAndPushOneFile
DaVinci · `internal/gitsync/gitsync_test.go:52` · go
- Calls: `New` (internal/gitsync/gitsync.go:35), `newClone`, `run`
- Guessed: `Syncer.Commit`? (internal/gitsync/gitsync.go:61), `Syncer.Push`? (internal/gitsync/gitsync.go:88)
- Libraries: os, path, testing

## TestCommitDeletion
DaVinci · `internal/gitsync/gitsync_test.go:89` · go
- Calls: `New` (internal/gitsync/gitsync.go:35), `newClone`
- Guessed: `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Libraries: os, path, testing

## TestCommitRefusesOtherBranch
DaVinci · `internal/gitsync/gitsync_test.go:107` · go
- Calls: `New` (internal/gitsync/gitsync.go:35), `newClone`, `run`
- Guessed: `Syncer.Commit`? (internal/gitsync/gitsync.go:61)
- Libraries: errors, os, path, strings, testing

## TestNewRejectsNonRepo
DaVinci · `internal/gitsync/gitsync_test.go:125` · go
- Calls: `New` (internal/gitsync/gitsync.go:35)
- Libraries: os, testing
