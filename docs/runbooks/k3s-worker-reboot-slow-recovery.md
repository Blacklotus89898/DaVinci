# k3s worker reboot slow recovery

## Worker reboot: pods stuck in CreateContainerError "failed to reserve container name"

Seen 2026-12-26 after a planned reboot of k3s-worker-01 (Proxmox Reboot to apply a RAM increase, 24 -> 30 GiB).

### Symptom
- Node comes back Ready in ~5 min (new bootID), then ~80 pods sit in `CreateContainerError` / `Init:CreateContainerError` for 20-30+ min.
- Events: `Error: failed to reserve container name "<ctr>_<pod>_<ns>_<uid>_N": name ... is reserved for "<container id>"`, and `Error: context deadline exceeded`.
- Followed by `Error` / `CrashLoopBackOff` in pods whose dependencies (istiod, ztunnel, authentik, postgres) are not up yet.
- ArgoCD still shows apps Healthy/Synced for a while (its controller is itself down).
- kubectl is slow; node-exporter on the worker may be down, so disk metrics are missing.

### Root cause
Not a fault: a thundering herd on the slow disk. Every pod on the worker starts at once (debian is cordoned, so all ~73 workload pods live on the worker), and both VM disks sit on the same SMR HDD on Proxmox. containerd CreateContainer then takes longer than the kubelet's `runtimeRequestTimeout` (default **2m**, check: `kubectl get --raw /api/v1/nodes/k3s-worker-01/proxy/configz`). The kubelet abandons the call, containerd keeps working, the retry hits "name is reserved", and the kubelet backs off (up to 5 min) even after the container is ready. Measured: 487 of 549 create_container calls errored in the first ~15 min; sandbox creation averaged 85 s.

### What to do during recovery
Nothing destructive. Do not delete pods or restart k3s-agent: that restarts the herd. Watch progress:
```bash
kubectl get pods -A --no-headers | awk '{print $4}' | sort | uniq -c
kubectl get --raw /api/v1/nodes/k3s-worker-01/proxy/metrics | grep -E '^kubelet_runtime_operations_(duration_seconds_count|errors_total)\{operation_type="create_container"'
```
Recovery is under way when creates grow faster than errors (e.g. +26 creates / +8 errors per minute). Istio core (istio-cni, ztunnel, istiod) must be up before meshed apps pass probes.

### Prevention
1. Real fix: move the VM disks off the SMR HDD to SSD/NVMe (Proxmox, needs the operator on site).
2. More slack on the worker, in `/etc/rancher/k3s/config.yaml`, then `sudo systemctl restart k3s-agent` (running containers keep running):
```yaml
kubelet-arg:
  - "runtime-request-timeout=10m"
  - "max-parallel-image-pulls=2"
```
   The kubelet then waits for slow creates instead of failing into backoff.
3. Plan reboots for a quiet time (weekend: markets closed for Tulip) and expect 20-40 min of downtime for all apps. Check the VPN path does not depend on the worker when rebooting remotely.
4. Proxmox RAM/CPU changes apply only on a Proxmox Reboot or Stop+Start, not on `sudo reboot` inside the guest.

Related: runbooks/istio-cni-crashloop-bursts.md (same "failed to reserve container name" event seen there).
