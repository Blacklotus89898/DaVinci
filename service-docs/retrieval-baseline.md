# Offline retrieval baseline

Run from the repository root with the Go toolchain specified by go.mod.

```sh
go test ./internal/store -run '^TestRetrievalBaseline$' -count=1 -v
go test ./internal/store -run '^$' -bench '^BenchmarkRetrieval$' -benchtime=100x -benchmem
```

Both commands create temporary SQLite databases. No customer data or model service is used. Each query has one relevant heading. The 100-chunk quality test requires three literal queries to find their targets in the first five. It also reports a no-overlap paraphrase without requiring a particular rank. A missing result contributes zero to recall and reciprocal rank.

The performance run cycles through those four queries 25 times at each corpus size. FTS uses the internal BM25 search. Hybrid combines BM25 and hashed TF-IDF with the result cache cleared for each query. The database and OS caches can stay warm. Setup and ingestion are excluded. p95 uses nearest rank. Bytes per operation measure allocations, not peak memory.

## Example run

Windows amd64, Ryzen 9 7940HS, Go 1.27.5. Both modes ranked all three literal queries first and missed the paraphrase, giving recall@5 and MRR@5 of 0.75. This small synthetic sample verifies the harness. It cannot establish production relevance.

| Chunks | FTS p95 ms | Hybrid p95 ms | Hybrid bytes/op |
|---:|---:|---:|---:|
| 1,000 | 1.00 | 1.51 | 132,882 |
| 5,000 | 1.05 | 6.03 | 551,393 |
| 25,000 | 3.54 | 30.29 | 2,639,619 |

Repeat on representative corpora before setting a latency budget. Next measure ingestion, peak memory, scoped searches, unrelated queries and neural retrieval separately.
