---
generated_by: calltree
---
# DaVinci · cmd/knowledge/main.go

## main
DaVinci · `cmd/knowledge/main.go:14` · go
- Calls: `ApplyForExecutable` (internal/config/config.go:82), `Open` (internal/store/store.go:210), `applyEmbedConfig`, `doGaps`, `doIngest`, `doSearch`, `fatalf`, `getenv`, `usage`
- Libraries: fmt

## applyEmbedConfig
DaVinci · `cmd/knowledge/main.go:48` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `NewOllamaProvider` (internal/embed/ollama.go:28), `Store.SetProvider` (internal/store/store.go:262), `Store.SetTFIDFDims` (internal/store/store.go:292), `getenv`
- Guessed: `OllamaProvider.Dims`? (internal/embed/ollama.go:44)
- Libraries: fmt, strconv, strings

## doIngest
DaVinci · `cmd/knowledge/main.go:67` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `Ingest` (internal/store/ingest.go:35), `Mounts` (internal/config/config.go:141), `fatalf`, `getenv`
- Libraries: fmt, os

## doGaps
DaVinci · `cmd/knowledge/main.go:91` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `Store.Gaps` (internal/store/freshness.go:67), `fatalf`
- Libraries: fmt

## doSearch
DaVinci · `cmd/knowledge/main.go:106` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `Search` (internal/store/search.go:28), `fatalf`
- Libraries: fmt, strconv, strings

## usage
DaVinci · `cmd/knowledge/main.go:136` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Libraries: fmt, os

## getenv
DaVinci · `cmd/knowledge/main.go:144` · go
- Called by: `applyEmbedConfig` (cmd/knowledge/main.go:48), `doIngest` (cmd/knowledge/main.go:67), `main` (cmd/knowledge/main.go:14)
- Libraries: os

## fatalf
DaVinci · `cmd/knowledge/main.go:151` · go
- Called by: `doGaps` (cmd/knowledge/main.go:91), `doIngest` (cmd/knowledge/main.go:67), `doSearch` (cmd/knowledge/main.go:106), `main` (cmd/knowledge/main.go:14)
- Libraries: fmt, os
