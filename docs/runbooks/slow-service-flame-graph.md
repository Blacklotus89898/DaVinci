# slow-service-flame-graph

## Slow service, lag or freeze: find where the time goes (flame graphs)

Use when a service is slow, lags, freezes for seconds, or p95 latency is high, and CPU and memory look fine. On this homelab the usual cause is waiting on the shared SMR disk (`hard_drive`), which holds both k3s VM disks and every `local-path` volume. Example: Luanti froze up to 12 s on 2026-12-16; saves took 370 ms with sync writes and 4 ms without.

Two kinds of flame graph:
- **On-CPU**: what burns CPU. From Pyroscope in Grafana, once it is deployed (Homelab, `monitoring` namespace).
- **Off-CPU**: where threads wait (disk, locks, network). Captured by hand on the worker. This is the one for disk delays.

### 1. Is it the disk? (2 minutes, no install)

In Grafana (`http://192.168.0.108:30300`) → Explore → VictoriaMetrics:
```
# share of time the disk was busy, per node (1.0 = always busy)
max by (nodename) (rate(node_disk_io_time_seconds_total[5m]) * on (instance) group_left (nodename) node_uname_info)

# average wait per I/O, seconds (await)
rate(node_disk_write_time_seconds_total[5m]) / rate(node_disk_writes_completed_total[5m])

# who writes, bytes/s per namespace
sum by (namespace) (rate(container_fs_writes_bytes_total{container!=""}[5m]))
```
Busy near 1.0 or await above about 0.1 s while the service is slow means the disk. Warden shows the same: the node turns amber on `/map`, and `/services` has a Disk writes column.

### 2. Off-CPU flame graph on the worker (during the slow moment)

On `k3s-worker-01`, as root. Install once:
```
# Debian/Ubuntu
apt install bpfcc-tools linux-headers-$(uname -r)
# Fedora/RHEL: dnf install bcc-tools kernel-devel   (tools are in /usr/share/bcc/tools/, no -bpfcc suffix)
git clone https://github.com/brendangregg/FlameGraph /opt/FlameGraph
```
Capture 30 s while it is slow:
```
offcputime-bpfcc -df 30 > /tmp/offcpu.stacks
/opt/FlameGraph/flamegraph.pl --color=io --countname=us --title="off-CPU 30s" < /tmp/offcpu.stacks > /tmp/offcpu.svg
```
Only one process (find its PID with `pgrep -f luanti`, for example):
```
offcputime-bpfcc -df -p <PID> 30 > /tmp/offcpu.stacks
```
Copy the `.svg` to a laptop and open it in a browser. Wide boxes are where time goes. Stacks ending in `io_schedule`, `blk_mq`, `fsync`, `jbd2` = waiting on the disk.

### 3. Which process waits on the disk, and how long

```
biolatency-bpfcc -D 10 1      # latency histogram per disk, one 10 s run
biosnoop-bpfcc | head -50     # each I/O: process, disk, bytes, latency in ms
```

### 4. On-CPU flame graph (Pyroscope)

Grafana → Explore → Pyroscope → `service_name` = `<namespace>/<container>` → pick the slow window. If the graph is flat and narrow, the service was not using CPU: go back to step 2.

### What to do with the result

Record the numbers and the graph in the incident notes. Known fixes, in order: move the volume or the VM disk to NVMe (`local-lvm`); turn off sync writes for data you can lose (Luanti `sqlite_synchronous = 0`, Homelab #164); cut write volume (log level, scrape interval, CronJob frequency). Each is a change for the owner to approve.

Related: `k8s-disk-pressure-eviction.md`, `openobserve-retention-floor.md`, Homelab report "Homelab optimization assessment and profiling design" (2026-12-25).
