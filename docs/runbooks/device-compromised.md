# device compromised

## A device or the homelab may be taken over: contain, then recover

Also known as: hacked, infected, malware, ransomware, intruder, suspicious device, emergency shutdown, quarantine.

Disconnecting beats shutting down: it stops the attacker and keeps the traces. The exception is
files being encrypted: then cut the power.

### Contain, in this order
1. **You know which device:** pull its cable or turn off its Wi-Fi. Leave it on. Files are being
   encrypted? Hold the power button.
2. **You don't know which one:** unplug the router's **internet** cable. Remote control and the VPN
   stop. Infected devices can still reach each other at home.
3. **It spreads, or the server is affected:** unplug the server's network cable too. Files being
   encrypted on it: cut its power. Otherwise shut it down in Proxmox (node `my`, Shutdown).
   Everything is on that one host, so `.home` names, `*.lab.home` and all apps stop.

### Quarantine one device, without pulling a cable
| What | How |
|---|---|
| Phone, laptop, TV | Router `http://192.168.0.1:8080`: block the device |
| Proxmox guest | VM or CT, Hardware or Network, edit the network device: tick *Disconnect*. For a VM: `qm set <id> --net0 <current value>,link_down=1` |
| App in the cluster | Scale to 0 in git (Homelab). In an emergency turn off auto-sync in ArgoCD first, otherwise it comes back |
| VPN friend | Remove their peer on `wg.home` (192.168.0.201) |

### Find out what happened
- ntfy topic `security`: decoy touched, new device, dangerous site.
- Pi-hole Query Log, filtered on the device's address.
- Router device list. Logs in OpenObserve are kept for 3 days only, so look the same day.

### Recover
1. From a **clean device on mobile data**, change passwords: email, password manager, GitHub, router,
   Proxmox. Sign out all other sessions and check 2FA devices.
2. Wipe and reinstall the device. Don't trust a cleaned one.
3. If the cluster was affected: rotate its credentials (Homelab `tools/rotate` and the Warden
   credentials calendar), then rebuild with `runbooks/cluster-rebuild-from-git.md`.
4. Restore files only from a backup made before the problem and kept offline.

### Why nothing shuts down by itself
One false alarm would take everything down, and an attacker could trigger it on purpose.
