package store

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sync/atomic"
)

// fakeProvider is a deterministic, offline embed.Provider double.
//
// It counts Embed calls so tests can assert on how much embedding work a code
// path actually does — the whole point of the content-hash skip is that an
// unchanged corpus performs zero embed calls on re-ingest.
//
// By default it produces a pseudo-random unit vector seeded from the text, so
// distinct texts are near-orthogonal. Set vec to control similarity explicitly.
type fakeProvider struct {
	dims  int
	calls atomic.Int64
	vec   func(text string) []float32 // optional; nil → hashed pseudo-random vector
}

func newFakeProvider(dims int) *fakeProvider { return &fakeProvider{dims: dims} }

func (p *fakeProvider) Dims() int { return p.dims }

func (p *fakeProvider) Embed(text string) ([]float32, error) {
	p.calls.Add(1)
	if p.vec != nil {
		return normalize(p.vec(text)), nil
	}
	return normalize(hashVector(text, p.dims)), nil
}

// Calls returns the number of Embed calls so far.
func (p *fakeProvider) Calls() int64 { return p.calls.Load() }

// Reset zeroes the call counter.
func (p *fakeProvider) Reset() { p.calls.Store(0) }

// hashVector expands a SHA-256 digest of text into a dims-length vector.
func hashVector(text string, dims int) []float32 {
	out := make([]float32, dims)
	seed := sha256.Sum256([]byte(text))
	for i := range out {
		block := sha256.Sum256(append(seed[:], byte(i), byte(i>>8)))
		out[i] = float32(int32(binary.LittleEndian.Uint32(block[:4]))) / float32(math.MaxInt32) //nolint:gosec // deterministic test fixture
	}
	return out
}

func normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	norm := float32(math.Sqrt(sum))
	for i := range v {
		v[i] /= norm
	}
	return v
}
