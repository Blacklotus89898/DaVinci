---
generated_by: calltree
---
# DaVinci · cmd/knowledge-service/main.go

## main
DaVinci · `cmd/knowledge-service/main.go:30` · go
- Calls: `Acquire` (internal/lock/lock.go:24), `ApplyForExecutable` (internal/config/config.go:82), `Ingest` (internal/store/ingest.go:35), `Mounts` (internal/config/config.go:137), `NewOllamaProvider` (internal/embed/ollama.go:28), `NewServer` (mcp/server.go:115), `New` (internal/gitsync/gitsync.go:35), `Open` (internal/store/store.go:210), `env`, `logLevel`, `runHTTP`
- Guessed: `OllamaProvider.Dims`? (internal/embed/ollama.go:44), `Server.EnableGitSync`? (mcp/server.go:58), `Server.Run`? (mcp/server.go:126), `Server.SetMounts`? (mcp/server.go:39), `Server.Wait`? (mcp/server.go:62), `Store.SetMaxConns`? (internal/store/store.go:299), `Store.SetProvider`? (internal/store/store.go:262), `Store.SetTFIDFDims`? (internal/store/store.go:292), `Syncer.Branch`? (internal/gitsync/gitsync.go:57)
- Libraries: flag, log, os, path, strconv, strings

## runHTTP
DaVinci · `cmd/knowledge-service/main.go:148` · go
- Called by: `main` (cmd/knowledge-service/main.go:30)
- Calls: `OpenAITools` (mcp/server.go:161), `bearerAuth`, `env`, `withTimeout`
- Guessed: `Server.HandleRequest`? (mcp/server.go:148)
- Libraries: context, encoding, fmt, io, net, os

## withTimeout
DaVinci · `cmd/knowledge-service/main.go:215` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:148)
- Libraries: context, net

## bearerAuth
DaVinci · `cmd/knowledge-service/main.go:225` · go
- Called by: `runHTTP` (cmd/knowledge-service/main.go:148)
- Guessed: `LRU.Get`? (internal/cache/cache.go:29)
- Libraries: net

## env
DaVinci · `cmd/knowledge-service/main.go:240` · go
- Called by: `main` (cmd/knowledge-service/main.go:30), `runHTTP` (cmd/knowledge-service/main.go:148)
- Libraries: os

## logLevel
DaVinci · `cmd/knowledge-service/main.go:247` · go
- Called by: `main` (cmd/knowledge-service/main.go:30)
