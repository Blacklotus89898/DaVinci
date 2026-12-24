---
generated_by: calltree
---
# DaVinci · internal/config/config.go

## Root
DaVinci · `internal/config/config.go:31` · go
- Called by: `ApplyForExecutable` (internal/config/config.go:82)
- Tests: `TestRoot` (internal/config/config_test.go:20)
- Libraries: path, strings

## Apply
DaVinci · `internal/config/config.go:45` · go
- Called by: `ApplyForExecutable` (internal/config/config.go:82)
- Calls: `isDir`, `readEnvFile`
- Tests: `TestBadLineIsAnError` (internal/config/config_test.go:92), `TestDefaultsFromInstallRoot` (internal/config/config_test.go:30), `TestEnvFileFillsOnlyWhatTheEnvironmentLacks` (internal/config/config_test.go:47), `TestUnrecognisedDirInventsNothing` (internal/config/config_test.go:80)
- Libraries: errors, os, path

## ApplyForExecutable
DaVinci · `internal/config/config.go:82` · go
- Called by: `main` (cmd/knowledge-service/main.go:32), `main` (cmd/knowledge/main.go:14)
- Calls: `Apply`, `Root`
- Libraries: os, path

## readEnvFile
DaVinci · `internal/config/config.go:97` · go
- Called by: `Apply` (internal/config/config.go:45)
- Libraries: bufio, fmt, os, strings

## isDir
DaVinci · `internal/config/config.go:125` · go
- Called by: `Apply` (internal/config/config.go:45), `Mounts` (internal/config/config.go:141)
- Libraries: os

## Mounts
DaVinci · `internal/config/config.go:141` · go
- Called by: `doIngest` (cmd/knowledge/main.go:67), `main` (cmd/knowledge-service/main.go:32)
- Calls: `isDir`, `validMountName`
- Tests: `TestMountsSkipsMissingCodeMaps` (internal/config/mounts_test.go:42), `TestMounts` (internal/config/mounts_test.go:9)
- Libraries: fmt, path, strings

## validMountName
DaVinci · `internal/config/config.go:175` · go
- Called by: `Mounts` (internal/config/config.go:141)
