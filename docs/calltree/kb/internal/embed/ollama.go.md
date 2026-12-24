---
generated_by: calltree
---
# DaVinci · internal/embed/ollama.go

## NewOllamaProvider
DaVinci · `internal/embed/ollama.go:28` · go
- Called by: `applyEmbedConfig` (cmd/knowledge/main.go:48), `main` (cmd/knowledge-service/main.go:30)
- Guessed: `OllamaProvider.embedWith`?
- Libraries: fmt, strings

## OllamaProvider.Dims
DaVinci · `internal/embed/ollama.go:44` · go
- Called by: `Store.SetProvider`? (internal/store/store.go:262), `Store.rebuildVocabAndVectors`? (internal/store/store.go:362), `applyEmbedConfig`? (cmd/knowledge/main.go:48), `main`? (cmd/knowledge-service/main.go:30)

## OllamaProvider.Embed
DaVinci · `internal/embed/ollama.go:47` · go
- Called by: `Store.vectorizeChunk`? (internal/store/store.go:304), `vectorSearch`? (internal/store/search.go:148)
- Calls: `OllamaProvider.embedWith`

## OllamaProvider.embedWith
DaVinci · `internal/embed/ollama.go:51` · go
- Called by: `NewOllamaProvider`? (internal/embed/ollama.go:28), `OllamaProvider.Embed` (internal/embed/ollama.go:47)
- Calls: `Normalize` (internal/embed/embed.go:151)
- Guessed: `LRU.Set`? (internal/cache/cache.go:41)
- Libraries: bytes, context, encoding, fmt, io, net
