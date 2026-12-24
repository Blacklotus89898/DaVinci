---
generated_by: calltree
---
# DaVinci · cmd/knowledge-service/main.go

## main
DaVinci · `cmd/knowledge-service/main.go:32` · go
- Calls: `Acquire` (internal/lock/lock.go:24), `ApplyForExecutable` (internal/config/config.go:82), `Ingest` (internal/store/ingest.go:35), `Mounts` (internal/config/config.go:141), `NewOllamaProvider` (internal/embed/ollama.go:28), `NewServer` (mcp/server.go:115), `New` (internal/gitsync/gitsync.go:35), `Open` (internal/store/store.go:210), `env`, `logLevel`, `runHTTP`
- Guessed: `OllamaProvider.Dims`? (internal/embed/ollama.go:44), `Server.EnableGitSync`? (mcp/server.go:58), `Server.Run`? (mcp/server.go:126), `Server.SetMounts`? (mcp/server.go:39), `Server.Wait`? (mcp/server.go:62), `Store.SetMaxConns`? (internal/store/store.go:299), `Store.SetProvider`? (internal/store/store.go:262), `Store.SetTFIDFDims`? (internal/store/store.go:292), `Syncer.Branch`? (internal/gitsync/gitsync.go:57)
- Libraries: flag, log, os, path, strconv, strings

## runHTTP
DaVinci · `cmd/knowledge-service/main.go:153` · go
- Called by: `main` (cmd/knowledge-service/main.go:32)
- Calls: `OpenAITools` (mcp/server.go:161), `Server.HandleRequest` (mcp/server.go:148), `bearerAuth`, `checkHTTPAuth`, `env`, `withTimeout`
- Libraries: context, database, encoding, fmt, io, log, net, os

## withTimeout
DaVinci · `cmd/knowledge-service/main.go:224` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:153)
- Libraries: context, net

## bearerAuth
DaVinci · `cmd/knowledge-service/main.go:234` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:153)
- Tests: `TestBearerAuth` (cmd/knowledge-service/auth_test.go:32)
- Libraries: crypto, net

## env
DaVinci · `cmd/knowledge-service/main.go:250` · go
- Called by: `main` (cmd/knowledge-service/main.go:32), `runHTTP` (cmd/knowledge-service/main.go:153)
- Libraries: os

## logLevel
DaVinci · `cmd/knowledge-service/main.go:257` · go
- Called by: `main` (cmd/knowledge-service/main.go:32)

## checkHTTPAuth
DaVinci · `cmd/knowledge-service/main.go:273` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:153)
- Tests: `TestCheckHTTPAuthRefusesAnOpenNetworkAddress` (cmd/knowledge-service/auth_test.go:9)
- Libraries: fmt, net
