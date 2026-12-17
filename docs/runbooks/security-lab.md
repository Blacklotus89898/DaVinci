# Security Lab: Build and Verify (Homelab ADR 0012)

## Goal
An isolated lab on Proxmox node `my`: bridge `vmbr4` (no port, no host IP) behind an OPNsense VM,
with Kali and vulnerable targets inside. Lab traffic cannot reach the home LAN, Proxmox or the cluster.

## Status (2026-12-17)
Not built yet. Kali (VM 106) is shut down with start at boot off. Keep it off until step 3, because it still has
a direct connection to the home LAN. For Hack The Box alone, steps 1 to 6 are enough; add targets later.

## Before you start
- **Free RAM first (manual, in the Proxmox UI).** The host has about 62 GiB with ~64 GiB assigned and
  swap nearly full. VM 101 (`ubuntu22`, dev VM) was using ~1.1 GiB of 24 GiB on 2026-12-06: set its
  memory to 8 GiB (Hardware, Memory), then stop and start it. Check `ollama list` on it first.
  **Never stop VM 100 or VM 104 (`vm-instance`, k3s-worker-01, runs all workloads).**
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

## SSH to Kali from your laptop (and tether)
Kali sits behind OPNsense, so give it an address on the home LAN that forwards to it:
1. Reserve a DHCP lease for the OPNsense WAN MAC (for example `192.168.0.117`, Kali's old address,
   after removing Kali's LAN NIC).
2. OPNsense, Interfaces, WAN: turn off "Block private networks" (the WAN is your home LAN).
3. Firewall, Aliases: `admin_hosts` = your laptop's LAN address and your WireGuard subnet.
4. Firewall, NAT, Port Forward: WAN, TCP, source `admin_hosts`, destination WAN address, port 22,
   redirect to `192.168.66.10:22`. Allow the matching rule. Keep OPNsense's own admin closed on WAN.
5. Kali: key-only SSH, no password login.
6. tether: add `hosts: {kali: 192.168.0.117}` to its config so the pin matches. Then `tether` and
   `ssh kali` work as for other guests; away from home, connect the VPN first.

## Verify
From Kali:
```bash
curl -I https://kali.org                          # works
nmap -Pn -p 22,8006 192.168.0.115                  # Proxmox host: filtered
nmap -Pn -p 80,443 192.168.0.1                     # home router: filtered
nmap -Pn -p 22 192.168.0.112 192.168.0.108         # k3s nodes: filtered
```
From a target: `curl https://kali.org` must fail.

## Internet for Kali
Rule 4 plus OPNsense's automatic outbound NAT give Kali internet. Test with `curl -I https://kali.org`.
Turn rule 4 off while vulnerable targets run (they could use Kali's address).

## Hack The Box
Connect with `sudo openvpn <file>.ovpn` from Kali. Keep other lab VMs off while connected, use a
snapshot of a clean Kali, and don't store keys or personal files on it. Traffic inside the VPN is
not visible to OPNsense.

## Rollback
Shut down the OPNsense VM and the lab guests, restore Kali's NICs from the saved config
(`qm config 106` backup), and delete `vmbr4`. Existing guests are unaffected.

## Prevention
Re-run the Verify block after any change to OPNsense rules, Proxmox bridges or Kali's NICs.
