# Linux WireGuard confinement and firewall multicall

Sources checked 2026-11-26; supports [ADR-0133](../adr/0133-linux-wireguard-apparmor-and-iptables.md).

- [AppArmor's wg-quick profile](https://gitlab.com/apparmor/apparmor/-/raw/master/profiles/apparmor.d/wg-quick)
  permits configuration reads under `@{etc_rw}/wireguard/{,**}`. It does not
  grant reads from Kongtrol's `/run/kongtrol-helper/wg` state directory.
- [Ubuntu's wg-quick manual](https://manpages.ubuntu.com/manpages/resolute/man8/wg-quick.8.html)
  requires the config filename to match the interface name. Ubuntu 26.04's
  AppArmor denial for other locations is also reported
  [here](https://blog.flozz.fr/2026/10/12/wg-quick-sous-ubuntu-2604-permission-refusee-lors-de-lactivation-dun-tunnel-wireguard-apparmor/).
- [iptables multicall dispatcher](https://raw.githubusercontent.com/Distrotech/iptables/master/iptables/xshared.c)
  chooses its command by `basename(argv[0])`, then by the first argument.
  [Its command table](https://raw.githubusercontent.com/Distrotech/iptables/master/iptables/xtables-multi.c)
  includes `iptables` and `ip6tables`. Resolving their symlinks before execution
  without preserving the requested name can select neither.

The reported `wg-quick` denial is consistent with AppArmor, but the reporter's
audit log was not available. The included Linux tests exercise staging and argv[0];
a real Ubuntu 26.04 connection and its firewall were not tested in this environment.
