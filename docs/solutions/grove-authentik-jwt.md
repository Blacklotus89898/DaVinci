# grove authentik jwt

## Grove in-app JWT check: setup, checks and traps (2026-12-13)

### Context
Grove (`https://grove.lab.home`, ns `grove`) verifies authentik's `X-Authentik-Jwt` itself since Homelab #121 (image 8a5a525). Same pattern as Warden: see solutions/authentik-warden-console-setup.md.

### Why
On first deploy (Homelab #119) the grove HTTPRoute synced ~2 min before the `grove-login` AuthorizationPolicy (separate Argo apps; gateways app still on the old revision). A forged `X-Authentik-Username` header then got 200 through the gateway. Short-term fix: `kubectl -n argocd annotate app gateways argocd.argoproj.io/refresh=normal`. Real fix: the app verifies the JWT and fails closed.

### Setup
- `grove` proxy provider signing key = CertificateKeyPair `grove-signing` (RSA). Without one, authentik signs HS256 and every request gets 401.
- Deployment env: `GROVE_AUTH_JWKS_URL=http://authentik.default.svc:9000/application/o/grove/jwks/`, `GROVE_AUTH_AUDIENCE=<grove provider client_id>`, `GROVE_GLANCE_TOKEN` from SealedSecret `grove-glance-token` (key `token`).

### Checks
```bash
curl -sk https://auth.lab.home/application/o/grove/jwks/ | jq -c '[.keys[]|{kty,alg}]'   # one RS256
kubectl -n default exec deploy/authentik-worker -- ak shell -c "from authentik.providers.proxy.models import ProxyProvider as P; print(P.objects.get(name='grove').signing_key)"
curl -sk -o /dev/null -w '%{http_code}\n' -H 'X-Authentik-Username: x' https://grove.lab.home/api/today   # 302
kubectl port-forward -n grove deploy/grove 18080:8080 &   # then: forged header / junk JWT -> 401; /api/glance/today with Bearer -> 200
```

### Traps
- An outpost session from before the key change keeps its HS256 token: sign out at `https://grove.lab.home/outpost.goauthentik.io/sign_out` and in again.
- Saving the provider in the authentik UI may clear `signing_key` (seen on warden-console 2026-12-09). Re-run the check above after any UI edit.
- Grove logs a rejected token as `debug: auth rejected: authjwt: ...`.

### 2026-12-22: signing key gone again, on almost every provider
- Symptom: every Grove login rejected; log `authjwt: jwks: no usable signing keys`, then `jwks unavailable`. `/application/o/grove/jwks/` returned `{}`.
- Found: `signing_key` was `None` on the grove, warden-console, paste, romm and koillection providers; only budget had one. The `grove-signing` keypair still existed.
- Cause unknown. The authentik event log shows no `model_updated` for the grove provider, so the UI-save theory above is not confirmed. The old pod kept its cached keys; the failure showed only when the pod restarted (Homelab #189 deploy on 2026-12-21), and that deploy was then reverted although the image was not at fault.
- Fix: the `ak shell` command in solutions/authentik-warden-console-setup.md, with `grove` / `grove-signing`. Grove fetches the keys again within a minute; no restart needed.
- After any authentik change (new app, outpost edit), re-run the signing-key check for grove and warden-console.
