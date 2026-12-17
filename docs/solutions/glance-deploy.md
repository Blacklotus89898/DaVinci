# glance deploy

## Deploying Glance config from Windows (deploy.sh traps, 2026-12-13)

### How
`hosts/glance/deploy.sh` (Homelab) writes `GROVE_GLANCE_TOKEN` to `/root/glance/.env`, copies `glance.yml` + `docker-compose.yml` (keeps `.bak`), validates and restarts. Run from PowerShell with Git Bash:
```powershell
& 'A:\Git\bin\bash.exe' -lc '~/dev/Homelab/Homelab/hosts/glance/deploy.sh'
```
SSH to `root@glance.home` uses `~/.ssh/id_rsa` with a passphrase (agents can't use it in BatchMode).

### Traps
- In PowerShell, `bash` is WSL (`C:\WINDOWS\system32\bash.exe`): different HOME, no token file, script fails. Use Git Bash explicitly.
- `tar: Cannot change ownership to uid 197609 ... Invalid argument` on the LXC: tar as root keeps Windows uids that the unprivileged CT can't map. Fix: `tar --owner=0 --group=0 -cf -` locally and `tar --no-same-owner -xf -` remotely.
- Page slugs come from names: `Montréal` → `/montr%c3%a9al`. Check widgets via `curl http://glance.home:8080/api/pages/<slug>/content/`.
- The Blacklotus monitor watches https://blacklotus89898.ca, live since 2026-12-17. Before that, it showed "Server Error" because nothing was published there.
