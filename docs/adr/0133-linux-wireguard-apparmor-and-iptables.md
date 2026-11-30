# ADR-0133: Linux WireGuard AppArmor and iptables multicall

Status: Accepted · Date: 2026-11-26

## Context

On Ubuntu 26.04, `wg-quick` can be confined to `/etc/wireguard` even when
running as root. The helper's managed config is under `/run`, so connection
fails. Separately, resolving an `iptables` symlink to its multicall executable
loses the command name and firewall operations fail.

## Decision

Keep the validated authoritative WireGuard config in the helper's existing state
directory. For each Linux `wg-quick up` or `down`, stage a 0600 copy with the
same interface filename inside a new 0700 directory under `/etc/wireguard`,
after checking that directory is root-owned, real, and not group/world writable.
Remove the staging file and directory after the command. Do not change AppArmor,
overwrite existing profiles or require elevated clients.

Execute the verified resolved firewall binary with `iptables` or `ip6tables`
as argv[0], for both the kill switch and destination blocks.

## Consequences

An abruptly terminated helper can leave a root-only staging copy on disk. This
is a tradeoff against changing system security policy or bypassing AppArmor.
Real Ubuntu 26.04 end-to-end behavior remains unverified here; see
[research](../research/2026-11-26-linux-wireguard-apparmor-iptables.md).
