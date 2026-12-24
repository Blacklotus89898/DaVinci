package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/blacklotus88888/knowledge-service/internal/config"
	"github.com/blacklotus88888/knowledge-service/internal/embed"
	"github.com/blacklotus88888/knowledge-service/internal/gitsync"
	"github.com/blacklotus88888/knowledge-service/internal/lock"
	"github.com/blacklotus88888/knowledge-service/internal/store"
	"github.com/blacklotus88888/knowledge-service/mcp"
)

// version is set at build time via -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	httpAddr := flag.String("http", "", "Start HTTP server on this address (e.g. :3737). Default: stdio MCP mode.")
	flag.Parse()

	// Settings: process env (e.g. MCP registration -e flags) > <install>/knowledge.env
	// > install-relative defaults (<install>/docs, <install>/knowledge.db). Never
	// the caller's cwd, so the registration can be just the executable path.
	root, applied, cfgErr := config.ApplyForExecutable()

	dbPath := env("DB_PATH", "knowledge.db")
	docsPath := os.Getenv("DOCS_PATH")
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel(env("LOG_LEVEL", "info")),
	}))
	if cfgErr != nil {
		logger.Error("bad settings file", "err", cfgErr)
		os.Exit(1)
	}
	for _, a := range applied {
		logger.Info("setting", "key", a.Key, "value", a.Value, "from", a.From)
	}
	if docsPath == "" {
		logger.Error("DOCS_PATH is unset and no docs/ directory next to the install — set it in the environment or in "+
			filepath.Join(root, config.FileName), "install_root", root)
		os.Exit(1)
	}
	if abs, err := filepath.Abs(docsPath); err == nil {
		docsPath = abs
	}
	if _, err := os.Stat(docsPath); os.IsNotExist(err) { //nolint:gosec // docsPath is operator-configured via DOCS_PATH, not user input
		if err := os.MkdirAll(docsPath, 0o750); err != nil { //nolint:gosec // see above
			logger.Error("cannot create DOCS_PATH", "path", docsPath, "err", err)
			os.Exit(1)
		}
	}

	mounts, skipped, err := config.Mounts(os.Getenv("KB_MOUNTS"), root, docsPath)
	if err != nil {
		logger.Error("bad KB_MOUNTS", "err", err)
		os.Exit(1)
	}
	for _, m := range mounts {
		logger.Info("read-only mount", "prefix", m.Name+"/", "root", m.Root)
	}
	for _, name := range skipped {
		logger.Warn("code map mount skipped: its folder is gone (re-run scripts/code-maps)", "prefix", name+"/")
	}

	db, err := store.Open(dbPath)
	if err != nil {
		logger.Error("failed to open database", "path", dbPath, "err", err)
		os.Exit(1)
	}
	defer db.Close() //nolint:errcheck

	// Optional: override TF-IDF dimension (only matters when EMBED_PROVIDER != ollama).
	if dimsStr := env("EMBED_DIMS", ""); dimsStr != "" {
		if n, err := strconv.Atoi(dimsStr); err == nil && n > 0 {
			db.SetTFIDFDims(n)
		}
	}

	// Optional: use Ollama for dense semantic embeddings.
	// Set EMBED_PROVIDER=ollama to enable; EMBED_URL and EMBED_MODEL to configure.
	if strings.ToLower(env("EMBED_PROVIDER", "")) == "ollama" {
		ollamaURL := env("EMBED_URL", "http://localhost:11434")
		ollamaModel := env("EMBED_MODEL", "nomic-embed-text")
		p, err := embed.NewOllamaProvider(ollamaURL, ollamaModel)
		if err != nil {
			logger.Warn("Ollama unavailable, falling back to TF-IDF", "err", err)
		} else {
			db.SetProvider(p)
			logger.Info("embedding provider", "type", "ollama", "model", ollamaModel, "dims", p.Dims())
		}
	}

	// Sync DB from markdown files on every startup so the index always reflects what's on disk.
	// Any manual edits to .md files are picked up here without needing to run `make ingest`.
	// The write lock serialises this against other knowledge-service processes
	// (e.g. a second Claude Code session) writing to the same docs tree.
	logger.Info("syncing knowledge base from docs", "path", docsPath)
	if release, err := lock.Acquire(filepath.Join(docsPath, ".knowledge.lock")); err != nil {
		logger.Warn("startup ingest skipped — could not acquire write lock", "err", err)
	} else {
		if err := store.Ingest(db, docsPath, mounts...); err != nil {
			logger.Warn("startup ingest failed", "path", docsPath, "err", err)
		} else {
			logger.Info("docs synced", "path", docsPath)
		}
		release()
	}

	srv := mcp.NewServer(db, logger, docsPath, version)
	srv.SetMounts(mounts)

	// Optional: commit + push every KB write so the git remote (other devices,
	// Warden) never lags. Only commits while the repo is on KB_GIT_BRANCH.
	if env("KB_GIT_SYNC", "") == "1" {
		if g, err := gitsync.New(docsPath, env("KB_GIT_BRANCH", "main")); err != nil {
			logger.Warn("KB_GIT_SYNC set but git sync unavailable", "err", err)
		} else {
			srv.EnableGitSync(g)
			logger.Info("kb git sync enabled", "branch", g.Branch())
		}
	}

	if *httpAddr != "" {
		// HTTP mode benefits from concurrent readers; WAL supports multiple connections.
		db.SetMaxConns(4)
		runHTTP(srv, db, logger, *httpAddr)
		return
	}

	logger.Info("knowledge-service ready (stdio)", "db", dbPath)
	if err := srv.Run(os.Stdin, os.Stdout); err != nil {
		logger.Error("server error", "err", err)
		os.Exit(1)
	}
	srv.Wait(30 * time.Second) // let a push started by the last write finish
}

func runHTTP(srv *mcp.Server, db *store.Store, logger *slog.Logger, addr string) {
	authToken := env("AUTH_TOKEN", "")
	if err := checkHTTPAuth(addr, authToken); err != nil {
		logger.Error("refusing to start", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()

	// MCP-compatible: accepts any JSON-RPC message, returns JSON-RPC response.
	mux.HandleFunc("POST /mcp", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			http.Error(w, "read error", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		srv.HandleRequest(body, w)
	})

	// OpenAI function-calling schema — paste into GPT-4o / Gemini / Ollama prompts.
	mux.HandleFunc("GET /schema.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tools":      mcp.OpenAITools(),
			"mcp_server": fmt.Sprintf("http://%s/mcp", addr),
		})
	})

	// Health/readiness: includes a lightweight DB ping so load-balancer probes catch DB issues.
	// Excluded from auth so probes don't need a token.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.DB.QueryRowContext(r.Context(), `SELECT 1`).Scan(new(int)); err != nil {
			http.Error(w, "db: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})

	var handler http.Handler = mux
	handler = withTimeout(30*time.Second, handler)
	if authToken != "" {
		handler = bearerAuth(authToken, handler)
		logger.Info("HTTP auth enabled")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		logger.Info("shutting down HTTP server")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	logger.Info("knowledge-service ready (HTTP)", "addr", addr, "schema", addr+"/schema.json")
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("http error", "err", err)
		os.Exit(1)
	}
}

// withTimeout wraps a handler with a per-request context deadline.
func withTimeout(d time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), d)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// bearerAuth wraps a handler requiring "Authorization: Bearer <token>" on all
// non-health paths. The token is read from the AUTH_TOKEN environment variable.
func bearerAuth(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}
		// Constant time, so response timing doesn't leak how much of the token matched.
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func logLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// checkHTTPAuth refuses HTTP mode without AUTH_TOKEN unless addr binds only
// the loopback interface: /mcp includes write_knowledge and delete_knowledge,
// so an open port would let anyone on the network change the corpus.
func checkHTTPAuth(addr, token string) error {
	if token != "" {
		return nil
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("bad -http address %q: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("-http %s serves the network without AUTH_TOKEN, and /mcp can write and delete docs: set AUTH_TOKEN, or bind 127.0.0.1", addr)
}
