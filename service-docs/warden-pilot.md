# DaVinci work for the Warden pilot

Proposed work from [Warden PR #34](https://github.com/Blacklotus89898/Warden/pull/34). Use the [pinned backlog](https://github.com/Blacklotus89898/Warden/blob/d31ad6e5ce08554f02017c0c63575a49ca2fdcca/docs/product/BACKLOG.md) for dependencies outside this repository. Check current main and the shared tracker before claiming a ticket.

Start with a synthetic benchmark around `internal/store/search.go`. Keep the baseline reproducible without Ollama and measure hybrid mode separately. Require review before incorporating incident outcomes. Warden owns D04 and retains read-only access.

| ID | Needs | Work | Acceptance |
|---|---|---|---|
| D01 | — | Build a retrieval benchmark around internal/store/search.go. Include exact errors, paraphrases, obsolete runbooks, duplicate symbols, conflicting instructions and irrelevant queries. Separate code and runbook results. | Publish recall at five, reciprocal rank, p95 latency, peak memory and rebuild time at 1k, 5k and 25k chunks for keyword and hybrid modes. Record hardware and provider. |
| D02 | D01 | Add principal and corpus permissions before ranking, including MCP tools, HTTP, vector candidates, caches, listing, write and delete. Keep personal stdio simple. | A denied high-scoring document never appears in snippets, counts, citations or cached answers. Test permission revocation and read-only mounts. |
| D03 | D02,W05 | Create a reviewed incident import format in DaVinci. Include sanitized evidence references, outcome, scope, owner, source ID, last verification, expiry and supersession. Import through an authorized reviewer outside Warden. | Reimport is idempotent. Failed, unknown and unreviewed outcomes never rank as verified. Conflicts require review. Warden keeps zero KB write access. |
| D05 | D01 | DaVinci, add incremental sync, deletes, tag filters and index freshness diagnostics. Benchmark indexed vector options only after measuring a bottleneck. | Compare incremental index with clean rebuild after rename, deletion and interrupted sync. Preserve local SQLite mode and verify ranking against D01. |
| D06 | D02,D05 | DaVinci, add one demanded connector and administration view for sync lag, permissions, retries, duplicates and review queue. | Source deletion and revoked rights propagate within the documented window. Fail closed on stale authorization. Show last successful sync and retry safely. |

## Handoff

Follow the repository's current contributor instructions and [handoff guide](https://github.com/Blacklotus89898/Warden/blob/d31ad6e5ce08554f02017c0c63575a49ca2fdcca/docs/product/README.md). Claim one ticket, record the base revision and attach a failing fixture before implementing. Include test results, remaining risks and rollback instructions in the implementation PR. Keep real customer data out of version control.

See the [code map contract](https://github.com/Blacklotus89898/Warden/blob/d31ad6e5ce08554f02017c0c63575a49ca2fdcca/docs/product/CALLTREE.md) and [pilot gates](https://github.com/Blacklotus89898/Warden/blob/d31ad6e5ce08554f02017c0c63575a49ca2fdcca/docs/product/RELEASE.md). This document does not authorize a deployment.

## Additional work

Keep D01 first. Include recurring incidents that share the same error text but have different causes. Warden W16 consumes the evaluated matches.

| ID | Needs | Work | Acceptance |
|---|---|---|---|
| D07 | D01,D02 | DaVinci, benchmark incident similarity against labeled positive and hard-negative pairs. Partition evaluation by service and time. | Report precision at three, false matches and abstentions against keyword baseline. No future resolutions or unauthorized documents in results. |
| D08 | D03 | DaVinci, validate runbook freshness, ownership, referenced paths and last successful replay. Queue conflicts for human review. | Stale, contradictory and failed instructions lose verified status. Never execute commands extracted from Markdown. |

See the [updated backlog](https://github.com/Blacklotus89898/Warden/blob/d31ad6e5ce08554f02017c0c63575a49ca2fdcca/docs/product/BACKLOG.md) for cross-repository dependencies and pilot gates.
