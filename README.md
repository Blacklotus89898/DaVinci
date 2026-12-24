# DaVinci (knowledge-service)

[![CI](https://github.com/Blacklotus89898/DaVinci/actions/workflows/ci.yml/badge.svg)](https://github.com/Blacklotus89898/DaVinci/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/Blacklotus89898/DaVinci)](https://github.com/Blacklotus89898/DaVinci/releases)
[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

A lightweight MCP server that gives AI assistants a persistent, searchable knowledge base backed by **plain markdown files**.

Write runbooks, solutions, and one-liners into it from conversations — they land as `.md` files in `docs/` that you can read, edit, and `git diff`. The SQLite DB is a derived search index rebuilt automatically on every startup.

## What it does

- **Markdown-first**: every `write_knowledge` call writes a `.md` file to `docs/` and re-indexes it. Edit files by hand; they're picked up on the next restart
- **Startup sync**: on launch the server scans `docs/` and rebuilds the DB — the index is always consistent with what's on disk
- **Hybrid search**: BM25 FTS5 (keyword) + Ollama semantic vectors merged via Reciprocal Rank Fusion
- **6 MCP tools** over stdio (Claude Code, OpenCode) or HTTP (curl, any OpenAI-compatible client)
- **Self-improving**: after every session the agent writes what it learned back into `docs/`, so future sessions search it before answering

## New device (recommended)

```bash
git clone https://github.com/Blacklotus89898/DaVinci.git && cd DaVinci
sh scripts/setup.sh          # Linux / macOS / Git Bash
pwsh scripts/setup.ps1       # Windows PowerShell
```

The setup script builds both binaries (Go 1.27+ only, no `make` needed), pulls
`nomic-embed-text` if Ollama is running (TF-IDF fallback otherwise), indexes `docs/`,
runs a smoke search, writes `knowledge.env` (per-device settings, gitignored) and registers
the `knowledge` MCP server with Claude Code at user scope — **the executable path only, no
`-e` flags**. Re-run it any time; it's idempotent.

**Settings are self-located.** Both binaries resolve each setting from the process
environment, then `<repo>/knowledge.env` (found from the executable's own path,
`<repo>/bin/..`), then the defaults `<repo>/docs` and `<repo>/knowledge.db` — never from the
caller's working directory. To change a setting, edit `knowledge.env` and restart the session
instead of re-registering (`-e` flags still override, but a partial set can no longer drop the
rest). See `knowledge.env.example`.

**The knowledge travels with git, not the DB.** `knowledge.db` is a derived index
(gitignored, rebuilt on startup); the markdown in `docs/` is the source of truth. Sync
between devices with:

```bash
sh scripts/kb-sync.sh        # or: pwsh scripts/kb-sync.ps1
```

It pulls other devices' entries, then commits and pushes this device's new ones
(`docs(kb): sync N file(s) from <host>`). Run it at the end of a session that wrote to
the KB; restart the MCP client after a pull so the server re-indexes.

## Quick Start

**Prerequisites**: Go 1.27+, Make

For semantic search (recommended): [Ollama](https://ollama.com) with `nomic-embed-text`. Without it the server falls back to TF-IDF keyword search silently — everything works, just with weaker paraphrase matching.

```bash
# Build both binaries
make build

# Install to ~/.local/bin
make install

# (Optional but recommended) pull the embedding model
ollama pull nomic-embed-text

# Wire into your MCP client (see below)
# On first start the server auto-ingests docs/ — no manual step needed
```

## Wiring into Claude Code

```bash
cp knowledge.env.example knowledge.env   # per-device settings (EMBED_PROVIDER, KB_GIT_SYNC, …)
claude mcp add knowledge /path/to/DaVinci/bin/knowledge-service --scope user
```

No `-e` flags: the server finds `knowledge.env`, `docs/` and `knowledge.db` from its own
location. Its startup log names where each setting came from.

The `search_knowledge`, `read_knowledge`, `list_knowledge`, `write_knowledge`, `delete_knowledge`, and `get_tool` tools are then available in every Claude Code session.

Optional: set `KB_GIT_SYNC=1` (and `KB_GIT_BRANCH=main`, the default) in `knowledge.env` so every `write_knowledge` / `delete_knowledge` commits the one file it touched and pushes it in the background. It only commits while the repo is on that branch, so KB writes never land on a feature branch you are developing on; a failed push is logged and `scripts/kb-sync` retries it. Know before enabling: the push is a normal `git push` of the whole branch (unpushed code commits on it go too), and the pull before it uses `--autostash`, so uncommitted edits elsewhere in the tree are stashed and re-applied. Your `core.sshCommand` is kept; BatchMode is added so a missing key fails fast.

## Team corpora (read-only mounts) and freshness

Mount another knowledge repo — e.g. a team's [Martlet](https://github.com/CSUS-McGill/martlet)-style
`knowledge/` — next to your own `docs/`:

```bash
# knowledge.env  (';'-separated name=dir; relative dirs resolve against the repo root)
KB_MOUNTS=csus=../martlet-csus/knowledge
```

- Its docs are indexed and searched under `csus/…` alongside yours; `read_knowledge` serves them.
- **Read-only**: `write_knowledge` / `delete_knowledge` refuse `csus/` paths. That repo keeps its
  own review flow (edit there, open a PR); `git pull` it and restart the session to pick up changes.
- **Freshness labels**: a doc whose frontmatter has `covers:` (code globs) is *code-tied*. When the
  nearest `_meta.yaml` says the code moved (`verified_at`) after the doc's `last_verified`, search
  results say `⚠ possibly stale: code moved …, last verified …` (or `⚠ never verified …`), so the
  agent checks the code before trusting it. Verified docs show `verified <date>`. Works for your own
  `docs/` too.
- **Gaps**: searches that return nothing or only weak matches are logged; `bin/knowledge gaps`
  lists the most-asked ones — the next things worth writing.

## Code maps (who calls what, in your repos)

[CallTree](https://github.com/Blacklotus89898/CallTree)'s Action, with `kb: "true"`, commits one page per source file to `docs/calltree/kb/` on every push to `main`. Each function's section says where it is, who calls it, and what it calls. DaVinci mounts those pages read-only, one mount per repo, so `search_knowledge "who calls SnapshotFile"` answers from `main` as of the last sync.

```bash
cp code-maps.txt.example code-maps.txt   # one name=owner/repo per line
sh scripts/code-maps.sh                  # or pwsh scripts/code-maps.ps1
```

- Each repo gets a small sparse clone of `main` in `code-maps/<name>/` (gitignored), holding only `docs/calltree/kb`. It is mounted as `code-<name>/`.
- The script rewrites only the `code-*` entries of `KB_MOUNTS` in `knowledge.env`. Other mounts (`csus=…`) and the `map-repo` skill's `code-local-*` maps are kept.
- A repo with no pages on `main` yet is skipped with a message.
- `kb-sync` runs it after its own pull when `code-maps.txt` exists. Restart the session to re-index, as with any pull.
- Private repos clone with your normal git credentials, and the pages stay on this machine.
- For any other repo, the `map-repo` skill (installed by `setup` into `~/.claude/skills/`) maps it locally with CallTree into `code-maps/local-<name>/` and mounts it as `code-local-<name>/`. Nothing is committed.

## Wiring into OpenCode

Copy `opencode.json` to your workspace root (it's already in this repo — adjust the `command` path if needed) and restart OpenCode.

## Tools

| Tool | When to call | Notes |
|---|---|---|
| `search_knowledge` | Before answering any question where prior knowledge might exist | Optional `path_prefix` scopes results (e.g. `runbooks/`) |
| `read_knowledge` | When a search preview is truncated, or before acting on a whole runbook | Full document or one section (`heading`, incl. its `###` subsections), read from the markdown source |
| `list_knowledge` | Before writing (check for duplicates) or deleting (find exact path) | Supports path-prefix filter; shows tags |
| `write_knowledge` | After solving a non-trivial problem or discovering something non-obvious | Use `tools/<name>.md` for scripts; other paths for docs |
| `delete_knowledge` | When a runbook is dangerously wrong or fully superseded | **Permanent** — prefer updating with `write_knowledge` |
| `get_tool` | To retrieve a stored script or one-liner by name | Exact match on `tools/<name>.md` first (`"drain node"` → `tools/drain-node.md`), fuzzy search over `tools/` as fallback |

## Architecture

```mermaid
flowchart TD
    subgraph Clients["MCP clients"]
        CC["Claude Code / OpenCode<br/>(stdio JSON-RPC)"]
        HTTP["Any HTTP client<br/>POST /mcp · GET /schema.json"]
    end

    subgraph Server["knowledge-service"]
        TOOLS["Tools<br/>search · read · list · write · delete · get_tool"]
        LOCK[".knowledge.lock<br/>cross-process write lock"]
        RRF["Reciprocal Rank Fusion<br/>FTS 2× · vector 1× · k=60"]
        LRU["LRU cache<br/>256 slots"]
    end

    subgraph Storage["Storage"]
        DOCS[("docs/*.md<br/>source of truth")]
        DB[("knowledge.db<br/>SQLite WAL<br/>chunks · FTS5 · vectors<br/>tags · vocab · meta")]
    end

    CC --> TOOLS
    HTTP --> TOOLS
    TOOLS -->|"write_knowledge / delete_knowledge"| LOCK
    LOCK --> DOCS
    DOCS -->|"IngestOne (per write) ·<br/>full Ingest (startup)"| DB

    TOOLS -->|"search_knowledge<br/>(optional path_prefix)"| RRF
    DB -->|"FTS5 BM25"| RRF
    DB -->|"Ollama vectors<br/>(TF-IDF fallback)"| RRF
    RRF --> LRU
    LRU --> TOOLS
```

**Storage**: Plain markdown files in `docs/` (source of truth) + SQLite WAL mode as a derived search index. Single portable `.db` file, rebuilt from `docs/` whenever needed.

**Embedding (active)**: Ollama `nomic-embed-text` — 768-dim dense semantic vectors. Catches paraphrases and intent that keyword search misses. Requires `ollama pull nomic-embed-text` and `EMBED_PROVIDER=ollama`.

**Embedding (fallback)**: TF-IDF with feature hashing — 1024-dim, offline, zero deps. Heading-boost (3×) and SRE synonym expansion (`OOMKilled ↔ oom`, `CrashLoopBackOff ↔ crashloop`, etc.).

See [service-docs/architecture.md](service-docs/architecture.md) for diagrams, embedding details, and known limitations.

## Document Format

Markdown files in `docs/` are split at `#`, `##`, and `###` headings (subsections are indexed as "Parent / Child"). Headings inside fenced code blocks are never treated as headings. Each heading + its body becomes one searchable chunk. Mermaid diagrams, code blocks, and tables inside sections are included as-is and indexed as text content.

Optional YAML frontmatter is stripped before indexing; a `tags: a, b, c` entry is stored as document metadata (shown by `list_knowledge`, appended to the search index so tag terms are searchable). Chunks record an `updated_at` timestamp shown in search results.

### Path conventions

| Path prefix | Content type | Retrieved via |
|---|---|---|
| `runbooks/<service>-<symptom>.md` | Incident runbooks | `search_knowledge` |
| `solutions/<topic>.md` | One-time fixes with context | `search_knowledge` |
| `tools/<name>.md` | Executable scripts, one-liners | `get_tool("<name>")` |
| `guides/<topic>.md` | How-to guides | `search_knowledge` |
| `architecture/<component>.md` | Architecture notes | `search_knowledge` |
| `decisions/<topic>.md` | Settled rationale — why a thing is built the way it is | `search_knowledge` |
| `environment/<component>.md` | Facts true only of this environment (hosts, ports, quirks) | `search_knowledge` |

`tools/` entries must contain a fenced code block. `get_tool` extracts and returns the first one as raw executable code.

`decisions/` holds rationale that is **settled** — a choice already made and the reasoning behind it. Open questions and speculative ideas do not belong: they match on keywords, rank against real answers, and return nothing actionable. Todos belong in a `todo.md` outside the corpus for the same reason.

The test for any entry, in any prefix: **would a competent model already know this?** If yes, it costs retrieval precision without adding information. The corpus earns its value from what is true about *this* environment, not what is true in general.

### Write-back template (for agents)

The `heading` argument becomes the `##` section; everything inside `content` should use `###` subsections (any `##` you pass is demoted automatically, and re-writing a heading replaces its whole section including old subsections):

```markdown
heading: "OOMKilled on argocd-server"
content:
### Symptom
[What the alert or user saw]

### Root Cause
[Why it happened]

### Fix
```bash
# Exact commands
```

### Prevention
[How to stop it from happening again]
```

## Environment Variables

Set them in `<repo>/knowledge.env` (preferred) or the environment; the environment wins.

| Variable | Default | Description |
|---|---|---|
| `DB_PATH` | `<install>/knowledge.db` | Path to the SQLite search index |
| `DOCS_PATH` | `<install>/docs` | Markdown source-of-truth directory. `<install>` is the executable's directory, or its parent when that is `bin/` — resolved from the executable's path, never the caller's cwd (a cwd-relative default would follow whatever directory each session starts in). Required only if that `docs/` doesn't exist. |
| `KB_MOUNTS` | _(unset)_ | Read-only extra corpora, `name=dir;name2=dir2` — served under `name/` (see Team corpora) |
| `KB_GIT_SYNC` | _(unset = off)_ | `1` commits and pushes each file that `write_knowledge` / `delete_knowledge` touches |
| `KB_GIT_BRANCH` | `main` | Branch `KB_GIT_SYNC` works on |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `EMBED_PROVIDER` | _(unset = TF-IDF)_ | Set to `ollama` for semantic embeddings. If Ollama is unreachable at startup the server falls back to TF-IDF **without overwriting** stored provider vectors — search degrades, the index never does. |
| `EMBED_URL` | `http://localhost:11434` | Ollama base URL |
| `EMBED_MODEL` | `nomic-embed-text` | Ollama model name |
| `EMBED_DIMS` | `1024` | TF-IDF vector dimension (only when provider is TF-IDF) |
| `AUTH_TOKEN` | _(unset)_ | Bearer token for HTTP mode. Required unless `--http` binds only loopback (`127.0.0.1:3737`): the server refuses to start otherwise |

## Smoke Test (stdio mode)

Verify the server is healthy without an MCP client:

```bash
echo '{"jsonrpc":"2.0","method":"ping","id":1}' | knowledge-service
# → {"jsonrpc":"2.0","id":1,"result":{}}
```

## HTTP Mode (non-MCP clients)

```bash
AUTH_TOKEN=$(openssl rand -hex 32) knowledge-service --http :3737   # or --http 127.0.0.1:3737 without a token
```

Exposes:
- `POST /mcp` — JSON-RPC 2.0, same as stdio
- `GET /schema.json` — OpenAI function-calling schema (for GPT-4o, Gemini, Ollama)
- `GET /health` — readiness probe (includes DB ping; returns 503 if DB is unavailable)

> **Note**: with `AUTH_TOKEN` set, every request needs `Authorization: Bearer <token>` (`/health` is always exempt). Without it, the server starts only on a loopback address such as `127.0.0.1:3737`: `/mcp` can write and delete docs, so an open port without a token is refused.

## Docker

```bash
mkdir -p data
docker compose up -d
```

`docker-compose.yml` starts knowledge-service (port 3737) + Ollama. `./docs` and `./data` are mounted read-write so `write_knowledge` can persist new entries to disk. The image is distroless and runs as nonroot (no shell), so the service runs as uid/gid `DOCS_UID`/`DOCS_GID` (default 1000), which must own both folders. Images are tagged by release (`0.3.2`, `0.3`), never `latest`. On first run, pull the embedding model:

```bash
docker compose exec ollama ollama pull nomic-embed-text
```

## Building

```bash
make build      # builds bin/knowledge-service and bin/knowledge
make ingest     # force full re-ingest of docs/ (normally done automatically on startup)
make tidy       # go mod tidy
make clean      # removes bin/ and knowledge.db
```

> **`make ingest` and live servers**: If you change `EMBED_PROVIDER` or `EMBED_MODEL`, stop the server first, then run `make ingest` to re-vectorize the corpus with the new provider, then restart. Running `make ingest` against a live server targeting the same `DB_PATH` may hit SQLite write conflicts.

The binary is ~14 MB, statically linked, no CGo required.

## Testing

```bash
go test -race ./...
```

The tests cover the chunker, config, embed, gitsync, lock, store, cache and mcp packages.

## Known Limitations

- **Linear vector scan**: all chunk vectors are loaded into RAM and scanned per query. Fine under ~5,000 chunks; an ANN index would be needed beyond that.
- **Tag search, not tag filter**: tags are indexed as searchable text and shown in listings, but `search_knowledge` cannot filter *by* tag — use `path_prefix` for scoping.
- **Paraphrases in TF-IDF mode**: `"disk full"` and `"no space left on device"` won't match each other without Ollama. Use `EMBED_PROVIDER=ollama` (recommended) or write runbooks with both forms.
- **Mermaid in write_knowledge content**: Mermaid diagram source is stored and indexed as text. The chunker does not render it — it's useful for visual review in the `.md` files but the search indexes raw mermaid syntax.
- **Multi-process writes**: concurrent knowledge-service processes (several Claude Code sessions) serialise via a lock file in `DOCS_PATH` (`.knowledge.lock`); a write waits up to 10s for the lock, and stale locks from crashed processes are stolen after 30s.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup, dev workflow, and how to add a new embedding provider.

## License

[LICENSE](LICENSE)
