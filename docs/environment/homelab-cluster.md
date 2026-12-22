# homelab cluster

## k3s Homelab Cluster Topology and NodePort Allocations

### Cluster

Single k3s cluster (v1.34.5+k3s1): control-plane `debian` = 192.168.0.112
(SchedulingDisabled), worker `k3s-worker-01` = 192.168.0.108 (all workloads).
GitOps is app-of-apps ArgoCD from `github.com/Blacklotus89898/Homelab`
(`bootstrap/root-app.yaml` is the entry point). Default StorageClass is
`local-path`; PVCs are RWO, so SQLite-backed services use `strategy: Recreate`.

Homelab repo docs: `docs/overview.md` (goals/constraints),
`docs/bootstrap.md` (ordered rebuild-from-git procedure + out-of-git ledger),
`docs/adr/0001`–`0013` (codified decisions: VM single-binary, Kyverno-in-CI,
git-as-DR, push-heartbeat dead-man, canary-gate=SLO, staging digest-knob,
Backstage-portal+Petal-orchestrator, NodePort-until-gateway, Istio front door,
Jenkins/ARC retired, Warden, isolated security lab, Glance + mtl). Rebuild-parity
runbook still lives here: `runbooks/cluster-rebuild-from-git.md`.

Monitoring since 2026-09-29: VictoriaMetrics single-binary + vmagent + Grafana
(ns `monitoring`, fullname `vmstack`) — see solutions/victoria-metrics-stack.md.

### Front door and NodePort allocations (verified against the cluster 2026-12-15)

The front door is the Istio gateway: `https://<name>.lab.home` on 80/443, routes
in Homelab `platform/gateways/routes.yaml` (ADR 0009). New web services get a
route, not a NodePort. Grove, mtl, Paste, RomM (`games.lab.home`), Sprout and
Warden have no NodePort at all. The older NodePorts below still work. Check this
list before assigning a new one.

| Port | Service | Notes |
|---|---|---|
| 30000 (UDP) | luanti | game server, `luanti.lab.home:30000`; UDP can't use the HTTP gateway |
| 30010 | burrow | for friends on WireGuard; also https://burrow.lab.home |
| 30020 | chat | Matrix, https://chat.blacklotus89898.ca:30020 only, real certificate; home network and WireGuard. A firewall rule can open this port alone |
| 30030 | audiobookshelf | |
| 30050 | kavita | |
| 30070 | paperless | scaled to zero by decision (see paperless-disabled.md) |
| 30080 | authentik | adopted into GitOps 2026-10-01 (services/authentik/) |
| 30090 | linkding | |
| 30131 / 30233 / 30328 | istio-gateway | the front door's LoadBalancer ports (clients use 80/443) |
| 30300 | grafana | VictoriaMetrics stack (VM stack chart) |
| 30310 | ntfy | topic `homelab-alerts`: vmalertmanager + ArgoCD notifications + uptime-kuma; topic `security`: opencanary + lan-watch. Reading needs a login since 2026-12-17 |
| 30320 | uptime-kuma | external prober (solutions/uptime-kuma.md) |
| 30330 / 31189 / 31744 | opencost | 30330 UI; 31189/31744 auto-assigned (API/MCP) |
| 30443 | argocd (https) | |
| 30500 / 32365 | openobserve | logs (OTel), 30500 UI; 3-day retention since 2026-10-15 |
| 30900 | backstage | |
| 30990 | petal | |
| 30995 | tulip | |
| 31991 | argocd (http) | also https://argocd.lab.home |

Host ports on the worker (2026-12-17): 21, 23, 2222, 3306, 3389, 5900, 6379 and 8080 belong to the
decoy `opencanary`. Connecting to one sends an alert, so don't probe or reuse them.

juice-shop (30001) and the Portainer agent (32524) were deleted on 2026-12-17; Portainer itself is gone too.

### Public websites (not in the cluster)

https://blacklotus89898.ca (startup) and https://portfolio.blacklotus89898.ca are static pages on Cloudflare
(repo `lotus-sites`, Workers `lotus-home` and `lotus-portfolio`, free plan). Publish by hand with Wrangler,
see that repo's README. Homelab checks both every 30 seconds (VMProbe `public-sites`). Cloudflare emails the
account owner about traffic floods and abuse reports. If the home internet is down, both checks fail although
the sites are fine.

If a new name under the domain says "not found" at home only, Pi-hole may still remember the old answer:
it goes away by itself within about 30 minutes.

### k3s 1.34 port-forward bug

`kubectl port-forward` was broken on this k3s version. It worked for ntfy and vmalertmanager on 2026-12-17. Use the NodePort directly
instead — this is why the ArgoCD CLI logs in at the NodePort
`192.168.0.108:31991` rather than a port-forward (the UI is at `https://argocd.lab.home`). (Port-forwarding the
VictoriaMetrics query API `svc/vmsingle-vmstack` also 404s `/proxy/stats`; query
via NodePort-adjacent port-forward with explicit svc port works for VM.)

### Exposure caution

Petal (30990, https://petal.lab.home) fronts a privileged DinD pod. Its mutating
routes (start or cancel a run, create, delete or toggle a schedule) need the
`PETAL_API_TOKEN` bearer token; reads are open on the LAN. Treat that token as
equivalent to node-level access.
