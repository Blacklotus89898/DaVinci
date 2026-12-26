# argocd root app values manifest

## ArgoCD root app ComparisonError — values.yaml read as a manifest

### Symptom
- `kubectl -n argocd get app root` shows `Sync: Unknown`.
- A newly added Helm app (e.g. `pyroscope`) never appears as an Application.
- Root condition: `ComparisonError: ... Failed to unmarshal "values.yaml": ... Object 'Kind' is missing in '{...}'`.
- Running apps keep syncing, because each tracks HEAD itself. But no new or changed Application under `apps/` gets applied.

### Root cause
- `bootstrap/root-app.yaml` is a directory source on `apps/` with `recurse: true`.
- ArgoCD treats any YAML file there that contains both the words `apiVersion` and `kind` as a Kubernetes manifest. It's a text match, so it fires even when the words sit inside nested values.
- Seen 2026-12-26: Homelab #261 put a NetworkPolicy in `apps/pyroscope/values.yaml` → `extraObjects`.

### Fix
- Move the embedded objects out of the values file. Put them in `infrastructure/<app>/` or `services/<name>/`, with an explicit `namespace:`. For `monitoring`, `infrastructure/victoria-metrics/` is synced by `victoria-metrics-infra`.
- Merge, then refresh and check:
```bash
kubectl -n argocd annotate app root argocd.argoproj.io/refresh=hard --overwrite
kubectl -n argocd get app root -o jsonpath='{.status.sync.status} {.status.sync.revision}'
```
- Homelab #270 did this: `infrastructure/victoria-metrics/pyroscope-networkpolicy.yaml`.

### Prevention
- `Validate PR` → YAML lint job, step "No manifest-looking values files under apps/". It fails if any `apps/**/values*.yaml` contains both words.
- Don't write both words in a values-file comment either.
