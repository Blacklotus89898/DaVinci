package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckHTTPAuthRefusesAnOpenNetworkAddress(t *testing.T) {
	for _, tc := range []struct {
		addr, token string
		ok          bool
	}{
		{":3737", "", false}, // every interface, no token: write and delete open to the network
		{"0.0.0.0:3737", "", false},
		{"[::]:3737", "", false},
		{"192.168.0.10:3737", "", false},
		{"knowledge.example:3737", "", false}, // a name may resolve anywhere
		{"127.0.0.1:3737", "", true},          // only this machine can connect
		{"localhost:3737", "", true},
		{"[::1]:3737", "", true},
		{":3737", "s3cret", true},
		{"0.0.0.0:3737", "s3cret", true},
	} {
		err := checkHTTPAuth(tc.addr, tc.token)
		if (err == nil) != tc.ok {
			t.Errorf("checkHTTPAuth(%q, token set=%v) = %v, want ok=%v", tc.addr, tc.token != "", err, tc.ok)
		}
	}
}

func TestBearerAuth(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := bearerAuth("s3cret", next)
	for _, tc := range []struct {
		path, header string
		want         int
	}{
		{"/mcp", "Bearer s3cret", http.StatusTeapot},
		{"/mcp", "Bearer s3cre", http.StatusUnauthorized},
		{"/mcp", "Bearer s3cret2", http.StatusUnauthorized},
		{"/mcp", "s3cret", http.StatusUnauthorized},
		{"/mcp", "", http.StatusUnauthorized},
		{"/schema.json", "", http.StatusUnauthorized},
		{"/health", "", http.StatusTeapot}, // probes need no token
	} {
		r := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.header != "" {
			r.Header.Set("Authorization", tc.header)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s with %q: %d, want %d", tc.path, tc.header, w.Code, tc.want)
		}
	}
}
