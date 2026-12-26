# istio registry retired gateway imagepullbackoff

## istio-gateway ImagePullBackOff 403: Istio retired registry.istio.io/release and its GCS chart bucket

Seen 2026-12-26 after a k3s-worker-01 reboot. Fixed by Homelab PR #281.

### Symptom
- Every `https://*.lab.home` URL down (connection refused on 443); ArgoCD UI unreachable.
- `istio-system/istio-gateway-*` in `ImagePullBackOff`: `failed to resolve reference "registry.istio.io/release/proxyv2:1.30.3-distroless": failed to authorize: failed to fetch anonymous token ... 403 Forbidden`.
- The image IS cached on the node (`kubectl get node k3s-worker-01 -o json | grep proxyv2`), but the injected gateway uses `imagePullPolicy: Always`.
- `curl https://istio-release.storage.googleapis.com/charts/index.yaml` → 403 AccessDenied, so Argo CD cannot render the `istio` / `istio-gateway` apps either.
- Only shows up when a pod is re-created (node reboot, rollout); running pods keep working, so it can hide for weeks.

### Root cause
Istio moved its artifacts off GCP (late 2026): the `istio-release` GCS bucket and `registry.istio.io/release` return 403. The gateway's image is `auto`, filled in by istiod's injection template, whose default pull policy is `Always`.

### Fix (git, PR #281)
- `apps/istio/application.yaml`, `apps/istio-gateway/application.yaml`: `repoURL: https://blob.istio.io/istio-release/charts` (redirects to istio-release.r2.istio.io).
- `apps/istio/values.yaml`: `global.hub: docker.io/istio`, `global.imagePullPolicy: IfNotPresent` (docker.io/istio digests equal the old registry's for 1.30.3).
- `apps/istio-gateway/values.yaml`: bump `podAnnotations` so the gateway pod is re-created and re-injected (injection happens only at pod creation).
Verify a digest before switching: `curl -I` the manifest on registry-1.docker.io with a token from auth.docker.io and compare with the node's cached `@sha256`.

### After merge
istiod, istio-cni and ztunnel roll once. The new ztunnel on the worker crash-looped twice with `failed to create root cert watcher: Too many open files (os error 24)` (inotify limit while the old ztunnel still held watchers); it started once the old pod terminated. Pods in meshed namespaces (kube-state-metrics, VM operator) logged `dial tcp 10.43.0.1:443: connection refused` during the ztunnel swap and recovered on retry.

### Prevention
- `IfNotPresent` for Istio images: a registry outage can no longer block a restart from the cache.
- When a chart repo or registry returns 403, check the project's hosting announcements before assuming an outage.
- If ztunnel hits "Too many open files" again outside a rollout, raise `fs.inotify.max_user_instances` on the node.

Related: runbooks/k3s-worker-reboot-slow-recovery.md (the reboot that surfaced it).
