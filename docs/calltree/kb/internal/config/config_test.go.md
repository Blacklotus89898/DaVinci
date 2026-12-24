---
generated_by: calltree
---
# DaVinci · internal/config/config_test.go

## clearEnv
DaVinci · `internal/config/config_test.go:10` · go
- Tests: `TestBadLineIsAnError` (internal/config/config_test.go:92), `TestDefaultsFromInstallRoot` (internal/config/config_test.go:30), `TestEnvFileFillsOnlyWhatTheEnvironmentLacks` (internal/config/config_test.go:47), `TestUnrecognisedDirInventsNothing` (internal/config/config_test.go:80)
- Libraries: os, testing

## TestRoot
DaVinci · `internal/config/config_test.go:20` · go
- Calls: `Root` (internal/config/config.go:31)
- Libraries: path, testing

## TestDefaultsFromInstallRoot
DaVinci · `internal/config/config_test.go:30` · go
- Calls: `Apply` (internal/config/config.go:45), `clearEnv`
- Libraries: os, path, testing

## TestEnvFileFillsOnlyWhatTheEnvironmentLacks
DaVinci · `internal/config/config_test.go:47` · go
- Calls: `Apply` (internal/config/config.go:45), `clearEnv`
- Libraries: os, path, testing

## TestUnrecognisedDirInventsNothing
DaVinci · `internal/config/config_test.go:80` · go
- Calls: `Apply` (internal/config/config.go:45), `clearEnv`
- Libraries: os, testing

## TestBadLineIsAnError
DaVinci · `internal/config/config_test.go:92` · go
- Calls: `Apply` (internal/config/config.go:45), `clearEnv`
- Libraries: os, path, testing
