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
- Calls: `NewOllamaProvider` (internal/embed/ollama.go:28), `getenv`
- Guessed: `OllamaProvider.Dims`? (internal/embed/ollama.go:44), `Store.SetProvider`? (internal/store/store.go:262), `Store.SetTFIDFDims`? (internal/store/store.go:292)
- Libraries: fmt, strconv, strings

## doIngest
DaVinci · `cmd/knowledge/main.go:67` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `Ingest` (internal/store/ingest.go:35), `Mounts` (internal/config/config.go:137), `fatalf`, `getenv`
- Libraries: fmt, os

## doGaps
DaVinci · `cmd/knowledge/main.go:88` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `fatalf`
- Guessed: `Store.Gaps`? (internal/store/freshness.go:67)
- Libraries: fmt

## doSearch
DaVinci · `cmd/knowledge/main.go:103` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Calls: `Search` (internal/store/search.go:28), `fatalf`
- Libraries: fmt, strconv, strings

## usage
DaVinci · `cmd/knowledge/main.go:133` · go
- Called by: `main` (cmd/knowledge/main.go:14)
- Libraries: fmt, os

## getenv
DaVinci · `cmd/knowledge/main.go:141` · go
- Called by: `applyEmbedConfig` (cmd/knowledge/main.go:48), `doIngest` (cmd/knowledge/main.go:67), `main` (cmd/knowledge/main.go:14)
- Libraries: os

## fatalf
DaVinci · `cmd/knowledge/main.go:148` · go
- Called by: `doGaps` (cmd/knowledge/main.go:88), `doIngest` (cmd/knowledge/main.go:67), `doSearch` (cmd/knowledge/main.go:103), `main` (cmd/knowledge/main.go:14)
- Libraries: fmt, os
