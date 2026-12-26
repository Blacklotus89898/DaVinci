package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// One relevant heading per query. The last query intentionally has no lexical overlap.
var replayQueries = []struct{ query, want string }{
	{"OOMKilled cart", "Cart memory"},
	{"checkout rollout failed", "Checkout revert"},
	{"SaveOrder payment", "Payment callers"},
	{"storage capacity exhausted", "Disk full"},
}

func replayStore(t testing.TB, size int) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "replay.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	dir := t.TempDir()
	var md strings.Builder
	md.WriteString(`# Incident notes
## Cart memory
Cart OOMKilled after hitting the container memory limit.
## Checkout revert
Checkout rollout failed after an image update. Inspect the previous revision.
## Payment callers
Payment invokes SaveOrder from Authorize.
## Disk full
No space left on device. Inspect filesystem usage.
## Legacy rollout
Obsolete deployment rollout guide for inventory.
## Test callers
Test fixtures invoke SaveOrder in isolation.
`)
	for i := 6; i < size; i++ {
		fmt.Fprintf(&md, "## Worker %d\nQueue worker %d retries a failed inventory export after timeout.\n", i, i)
	}
	if err := os.WriteFile(filepath.Join(dir, "cases.md"), []byte(md.String()), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Ingest(s, dir); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.DB.QueryRow("SELECT COUNT(*) FROM chunks").Scan(&n); err != nil || n != size {
		t.Fatalf("indexed %d chunks, want %d, err=%v", n, size, err)
	}
	return s
}

func replaySearch(s *Store, mode, query string) ([]Result, error) {
	if mode == "fts" {
		return ftsSearch(s, query, "", 5)
	}
	return Hybrid(s, query, 5, true)
}

func TestRetrievalBaseline(t *testing.T) {
	s := replayStore(t, 100)
	for _, mode := range []string{"fts", "hybrid"} {
		var hits int
		var reciprocal float64
		for i, q := range replayQueries {
			rows, err := replaySearch(s, mode, q.query)
			if err != nil {
				t.Fatal(err)
			}
			rank := 0
			for j, r := range rows {
				if r.Heading == q.want {
					rank = j + 1
					hits++
					reciprocal += 1 / float64(rank)
					break
				}
			}
			t.Logf("%s %q rank=%d (0 means missing)", mode, q.query, rank)
			if i < 3 && rank == 0 {
				t.Errorf("%s missed %q in top five", mode, q.want)
			}
		}
		t.Logf("%s recall@5=%.3f MRR@5=%.3f", mode, float64(hits)/float64(len(replayQueries)), reciprocal/float64(len(replayQueries)))
	}
}

// Run with -benchtime=100x for comparable sample counts. Excludes ingestion.
func BenchmarkRetrieval(b *testing.B) {
	for _, size := range []int{1000, 5000, 25000} {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			s := replayStore(b, size)
			for _, mode := range []string{"fts", "hybrid"} {
				b.Run(mode, func(b *testing.B) {
					b.ReportAllocs()
					samples := make([]time.Duration, b.N)
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						q := replayQueries[i%len(replayQueries)]
						start := time.Now()
						if _, err := replaySearch(s, mode, q.query); err != nil {
							b.Fatal(err)
						}
						samples[i] = time.Since(start)
					}
					b.StopTimer()
					sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
					b.ReportMetric(float64(samples[(len(samples)*95-1)/100].Nanoseconds())/1e6, "p95-ms")
				})
			}
		})
	}
}
