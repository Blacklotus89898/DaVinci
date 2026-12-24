---
generated_by: calltree
---
# DaVinci · internal/cache/cache.go

## New
DaVinci · `internal/cache/cache.go:21` · go
- Libraries: container

## LRU.Get
DaVinci · `internal/cache/cache.go:29` · go
- Called by: `Search` (internal/store/search.go:28)
- Tests: `TestLRUBasic`? (internal/cache/cache_test.go:9), `TestLRUConcurrent`? (internal/cache/cache_test.go:45), `TestLRUPurge`? (internal/cache/cache_test.go:30)
- Libraries: container, sync

## LRU.Set
DaVinci · `internal/cache/cache.go:41` · go
- Called by: `OllamaProvider.embedWith`? (internal/embed/ollama.go:51), `Search` (internal/store/search.go:28)
- Tests: `TestBearerAuth`? (cmd/knowledge-service/auth_test.go:32), `TestLRUBasic`? (internal/cache/cache_test.go:9), `TestLRUConcurrent`? (internal/cache/cache_test.go:45), `TestLRUPurge`? (internal/cache/cache_test.go:30)
- Libraries: container, sync

## LRU.Purge
DaVinci · `internal/cache/cache.go:60` · go
- Called by: `Hybrid` (internal/store/search.go:54), `IngestOne` (internal/store/ingest.go:96), `Ingest` (internal/store/ingest.go:35), `InvalidateCache` (internal/store/search.go:62), `Store.DeleteDocument` (internal/store/store.go:572), `Store.WriteChunk` (internal/store/store.go:628), `Store.syncGeneration` (internal/store/store.go:92)
- Tests: `BenchmarkHybridCold`? (internal/store/store_test.go:606), `TestLRUConcurrent`? (internal/cache/cache_test.go:45), `TestLRUPurge`? (internal/cache/cache_test.go:30)
- Libraries: container, sync
