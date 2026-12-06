# Security Lab: Build and Verify (Homelab ADR 0012)

## Goal
An isolated lab on Proxmox node `my`: bridge `vmbr4` (no port, no host IP) behind an OPNsense VM,
with Kali and vulnerable targets inside. Lab traffic cannot reach the home LAN, Proxmox or the cluster.

## Before you start
- **Free RAM first.** The host has about 62 GiB with ~64 GiB assigned and swap nearly full. Shrink or
  stop a guest that is not the k3s worker. **Never stop VM 104 (`vm-instance`, k3s-worker-01).**
  Check what VM 101 (`ubuntu22`) runs before touching it.
- Back up VM configs (`/etc/pve/qemu-server/`) and `/etc/network/interfaces`.
- Have console access to the node (a bridge mistake can cut off network access).
- Do not reuse `vmbr1` (VLAN bridge with host IPs and forwarding) or `vmbr3`.

## Steps (one at a time)
1. **Create `vmbr4`:** Proxmox UI, Network, Create, Linux Bridge. No ports, no IP. Apply.
2. **Create the OPNsense VM:** 2 vCPU, 2 GB RAM, 16 GB disk, two virtio NICs: `vmbr0` (WAN) and
   `vmbr4` (LAN). Install from the console. Set LAN `192.168.66.1/24` and a strong admin password.
   Do not enable the Proxmox firewall rule that opens its admin to the whole LAN.
3. **Re-home Kali (VM 106):** remove `net1` (vmbr0) and `net2` (vmbr3), set `net0` to `vmbr4`
   with no VLAN tag. Inside Kali use `192.168.66.10/24`, gateway `192.168.66.1`, DNS `192.168.66.1`.
4. **Firewall rules** on the OPNsense LAN interface, top to bottom:
   1. allow: LAN net to firewall, port 53
   2. block: LAN net to `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`  (exception for your own lab range is not needed; same-bridge traffic never reaches the firewall)
   3. block: LAN net to this firewall
   4. allow: `192.168.66.10` to any (the Kali internet rule; disable while targets run)
   5. block and log: everything else
5. **Verify** (see below).
6. **Snapshot** Kali and OPNsense once clean.
7. **Add targets** one at a time (one NIC on `vmbr4`, no internet). Re-verify after each rule change.

## Verify
From Kali:
```bash
curl -I https://kali.org                          # works
nmap -Pn -p 22,8006 192.168.0.115                  # Proxmox host: filtered
nmap -Pn -p 80,443 192.168.0.1                     # home router: filtered
nmap -Pn -p 22 192.168.0.112 192.168.0.108         # k3s nodes: filtered
```
From a target: `curl https://kali.org` must fail.

## Hack The Box
Connect with `sudo openvpn <file>.ovpn` from Kali. Keep other lab VMs off while connected, use a
snapshot of a clean Kali, and don't store keys or personal files on it. Traffic inside the VPN is
not visible to OPNsense.

## Rollback
Shut down the OPNsense VM and the lab guests, restore Kali's NICs from the saved config
(`qm config 106` backup), and delete `vmbr4`. Existing guests are unaffected.

## Prevention
Re-run the Verify block after any change to OPNsense rules, Proxmox bridges or Kali's NICs.
