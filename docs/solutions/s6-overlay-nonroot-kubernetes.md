# s6 overlay nonroot kubernetes

## s6-overlay image exits 100 on Kubernetes with emptyDir on /run (RomM)

### Symptom
A non-root pod with a read-only root (RomM 5.5.2, s6-overlay 3.2.3.2) exits 100 at once. The same image works in Docker with a tmpfs on `/run`.

### Root cause
A Kubernetes `emptyDir` with `fsGroup` is root-owned, mode 2777, with no sticky bit. s6 refuses a world-writable `/run` like that. Docker's tmpfs is 1777, which hides the problem.

### Fix
Set this in the container env:
```yaml
- name: S6_YES_I_WANT_A_WORLD_WRITABLE_RUN_BECAUSE_KUBERNETES
  value: "1"
```

### Related: slow first start on k3s-worker-01
MariaDB 11.8 took over 5 minutes to create its data files, and RomM's migrations were killed after 7 minutes by the startup probe. Use generous startup probes there (MariaDB 30 min, RomM 60 min; Homelab #155).

### Prevention
Test non-root images locally with `/run` at mode 2777, not Docker's default tmpfs mode.
