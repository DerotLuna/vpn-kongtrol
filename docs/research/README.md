<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Research notes

Version 1.29.0 · 2026-12-27

Every investigation behind a Kongtrol decision is recorded here with its sources, so a decision
can be re-checked later. Decisions themselves are ADRs in [`docs/adr/`](../adr/README.md).
Rule (`AGENTS.md`, "Standards first, then improve"): cite sources and say when something is
reasoned but unverified.

## Index

| Note | Topic | Used by |
|---|---|---|
| [Provider ZIP import](2026-12-27-provider-zip-import.md) | Real provider archive sizes, bounded preview/selection, path traversal and decompression safety | [ADR-0150](../adr/0150-preview-and-select-provider-zip-archives.md) |
| [Tunnelblick `.tblk` import](2026-12-27-tunnelblick-tblk-import.md) | Flat/installed/nested package layouts, path-aware OpenVPN references and inert scripts/preferences | [ADR-0151](../adr/0151-import-tunnelblick-tblk-packages.md) |
| [Viscosity `.visc` import](2026-12-27-viscosity-visc-import.md) | `config.conf` bundle contract, local references, `.visz` distinction and unprivileged reading | [ADR-0152](../adr/0152-import-viscosity-visc-folders.md) |
| [WireGuard QR import](2026-12-27-wireguard-qr-import.md) | Local image/camera decoding, decoder choices, CSP, camera cleanup and secret handling | [ADR-0153](../adr/0153-local-wireguard-qr-image-and-camera-import.md) |
| [Petroleum/jade direction](2026-12-02-petroleum-jade-brand.md) | Approved primary face and palette evaluation | ADR-0134 |
| [Astro, formats and motion](2026-12-02-astro-brand-motion.md) | Static islands, accessible color roles, responsive pictures and progressive motion | ADR-0135/0136/0137 |
| [Raster fidelity and social cards](2026-12-02-raster-fidelity-and-social-cards.md) | Rejected vectorizations, honest formats and localized network-banner sharing | ADR-0138 |
| [Illustration glow](2026-12-02-illustration-glow.md) | Why thresholded tints flattened the aura; lightness-preserving OKLCH grading | ADR-0139 |
| [Color identity icons](2026-12-02-color-identity-icons.md) | Faithful color downsampling, native formats and badge/face separation | ADR-0140 |
| [Bounded illustration motion](2026-12-02-bounded-illustration-motion.md) | Short decorative motion and optimized image fallbacks | ADR-0141 |
| [Landing mark visibility](2026-12-02-landing-mark-visibility.md) | Favicon framing and responsive logo sizing | ADR-0142 |
| [Linux WireGuard confinement and firewall multicall](2026-11-26-linux-wireguard-apparmor-iptables.md) | wg-quick AppArmor paths and iptables argv[0] dispatch | ADR-0133 |
| [2026-11-17-adr-templates](2026-11-17-adr-templates.md) | ADR formats: Nygard vs MADR | ADR-0001 |
| [2026-11-17-kill-switch-mechanisms](2026-11-17-kill-switch-mechanisms.md) | VPN kill switch mechanisms and semantics | ADR-0005, ADR-0009 |
| [2026-11-17-provider-clis](2026-11-17-provider-clis.md) | NordVPN, Proton, Surfshark and Cloudflare WARP CLIs and manual configs | ADR-0006 |
| [2026-11-17-multilingual-seo](2026-11-17-multilingual-seo.md) | hreflang, localized URLs, no auto-redirect | ADR-0012 |
| [2026-11-17-go-embedded-spa](2026-11-17-go-embedded-spa.md) | SPAs embedded in Go binaries | ADR-0011 |
| [2026-11-17-openvpn-non-admin](2026-11-17-openvpn-non-admin.md) | OpenVPN interactive service, non-admin options | ADR-0005, ADR-0007 |
| [2026-11-17-windows-network-configuration-operators](2026-11-17-windows-network-configuration-operators.md) | What that Windows group can and cannot do | ADR-0005 |
| [2026-11-17-public-ip-services](2026-11-17-public-ip-services.md) | ipify and alternatives | ADR-0010 |
| [2026-11-17-cloudflare-pages](2026-11-17-cloudflare-pages.md) | Cloudflare Pages build config and headers | ADR-0012, ADR-0015 |
| [2026-11-17-cloudflare-workers-static-assets](2026-11-17-cloudflare-workers-static-assets.md) | Workers static assets, Workers Builds, redirects | ADR-0023 |
| [2026-11-17-security-txt](2026-11-17-security-txt.md) | RFC 9116 `security.txt` | ADR-0016 |
| [2026-11-17-agent-instructions](2026-11-17-agent-instructions.md) | `AGENTS.md` and Claude Code imports | ADR-0002 |
| [2026-11-17-vpn-failover](2026-11-17-vpn-failover.md) | How VPN clients define failover (OpenVPN, NetworkManager, WireGuard, Cisco) | ADR-0018 |
| [2026-11-17-forticlient-versions](2026-11-17-forticlient-versions.md) | FortiClient versions, command lines, version detection, test installers | ADR-0020 |
| [2026-11-17-go-release-support](2026-11-17-go-release-support.md) | Go release support policy and the go.mod `toolchain` line | ADR-0019 |
| [2026-11-17-provider-logo-guidelines](2026-11-17-provider-logo-guidelines.md) | Brand guidelines of the ten VPN brands for logos on the landing | ADR-0023 |
| [2026-11-17-landing-ux-a11y-perf](2026-11-17-landing-ux-a11y-perf.md) | Motion without CLS, WCAG 2.2 AA gaps, fonts, JSON-LD; Lighthouse before/after | ADR-0024 |
| [2026-11-18-desktop-release-channels](2026-11-18-desktop-release-channels.md) | Tray build per OS, GoReleaser OSS vs Pro, Inno Setup, SignPath, macOS quarantine, npm layout, package managers | ADR-0025 |
| [2026-11-18-react-hydration](2026-11-18-react-hydration.md) | hydrateRoot, useSyncExternalStore server snapshots, jsdom hydration check; Lighthouse before/after | ADR-0026 |
| [2026-11-18-landing-load-performance](2026-11-18-landing-load-performance.md) | Cloudflare `_headers` caching, render-blocking CSS options, forced reflow, compositor-only animations, React 18 selective hydration; Lighthouse before/after | ADR-0031 |
| [2026-11-18-tray-flyout](2026-11-18-tray-flyout.md) | Wails v3, webview_go, go-webview2, fyne.io/systray taps, Shell_NotifyIconGetRect, WebView2 Runtime availability, SNI click position | ADR-0036 |
| [2026-11-18-wireguard-liveness](2026-11-18-wireguard-liveness.md) | wg(8) dump, WireGuard timers, wireguard-windows access rights, Tailscale/NetBird handshake use; issue #33 root cause | ADR-0030 |
| [2026-11-18-native-tray-menu](2026-11-18-native-tray-menu.md) | fyne.io/systray per-OS features, Windows taskbar theme, macOS template icons, SVG mark rasterizing, CLI copies in PATH | ADR-0037 |
| [2026-11-18-landing-download-ctas](2026-11-18-landing-download-ctas.md) | HIG/Material 3 button hierarchy, phone/tablet detection, Web Share + clipboard, Apple Silicon vs Intel check | ADR-0027 |
| [2026-11-18-landing-hig-material3-review](2026-11-18-landing-hig-material3-review.md) | Apple HIG (buttons, typography, accessibility, feedback, motion, layout) and M3 tokens applied to the landing; Lighthouse before/after | ADR-0028 |
| [2026-11-18-cli-command-structure](2026-11-18-cli-command-structure.md) | clig.dev interactivity/deprecation/naming, cobra deprecation text, gh/tailscale/systemctl naming | ADR-0033 |
| [2026-11-18-install-script-delivery](2026-11-18-install-script-delivery.md) | GitHub latest-download alias, GoReleaser release/checksum extra_files, Cloudflare Workers `_redirects` | ADR-0035 |
| [2026-11-18-local-web-ui-auth](2026-11-18-local-web-ui-auth.md) | OWASP session/CSRF guidance, ASVS V3, Jupyter tokens, Syncthing Host check; token-on-page-load root cause | ADR-0039 |
| [2026-11-18-security-hardening-review](2026-11-18-security-hardening-review.md) | wg dump + X25519 key binding, TrustedInstaller SID, Program Files ACL, cmd.exe quoting, GitHub Actions hardening, Renovate digest pinning, OWASP Top 10 / Desktop Top 10 | ADR-0040 |
| [2026-11-18-dashboard-ui-patterns](2026-11-18-dashboard-ui-patterns.md) | Apple HIG, Material 3, Fluent 2, WCAG 2.2 AA, Nielsen, live-data patterns (SWR, optimistic, backoff+jitter), router / data library choice for `web/ui` | ADR-0038 |
| [2026-11-18-dashboard-api-gaps](2026-11-18-dashboard-api-gaps.md) | Size-based log rotation (logrotate, lumberjack), OpenVPN/WireGuard directives that run code, HTTP content coding (RFC 9110), stable sort | ADR-0042 |
| [2026-11-18-panel-at-root](2026-11-18-panel-at-root.md) | Fragments across redirects (RFC 9110), 308, CSP without `unsafe-inline` (MDN, CSP3 hash-source), backslash open redirect (WHATWG URL) | ADR-0043 |
| [2026-11-18-unsaved-changes-guard](2026-11-18-unsaved-changes-guard.md) | Leaving a form with unsaved edits: `beforeunload`, React Router `useBlocker` (data mode only), prompt wording | ADR-0041 |
| [2026-11-19-app-icon](2026-11-19-app-icon.md) | App icon per platform (Fluent 48 px grid and 3:1 on both themes, Windows icon sizes per scale, Apple HIG masking, Big Sur grid), Inno Setup 6.6+ wizard image sizes, `AdjustLabelHeight`, `rsrc` vs `go-winres` | ADR-0052 |
| [2026-11-19-explorer-double-click](2026-11-19-explorer-double-click.md) | Console program opened from Explorer: mousetrap `StartedByExplorer`, cobra v1.8.0 mousetrap hook (English-only wait line) | ADR-0045 |
| [2026-11-19-installer-upgrade-detection](2026-11-19-installer-upgrade-detection.md) | Detecting an existing install: Inno Setup uninstall key, `UsePrevious*`, `ShouldSkipPage`, SemVer precedence | ADR-0046 |
| [2026-11-19-installer-resume-and-postinstall](2026-11-19-installer-resume-and-postinstall.md) | Inno [Run] order and `postinstall` defaults, `ExtractTemporaryFile` before the copy; reconnect after update | ADR-0050 |
| [2026-11-19-add-flow-patterns](2026-11-19-add-flow-patterns.md) | Little Snitch alerts/connection list, Mullvad/NordVPN/Proton split tunneling, Tailscale app connectors, UniFi traffic routes (no verificado), Windows "Add VPN": one entry, few fields, rules from context | ADR-0055 |
| [2026-11-19-linux-dns-and-root-only-configs](2026-11-19-linux-dns-and-root-only-configs.md) | systemd-resolved routing domains and `resolvectl revert`, wg-quick `resolvconf -x` and policy routing, root-only `/etc/wireguard`, sudo/pkexec consent | ADR-0058 |
| [2026-11-19-product-name-and-logo-sizes](2026-11-19-product-name-and-logo-sizes.md) | Dropping "VPN" from the name (site name, alternateName, what must not be renamed), SVG favicon, logo sizes | ADR-0047 |
| [2026-11-19-recent-connections](2026-11-19-recent-connections.md) | Per-connection data without admin (GetExtendedTcpTable, /proc/net/tcp, ss), privacy precedent (Little Snitch, GlassWire) | ADR-0054 |
| [2026-11-19-tray-flyout-empty-window](2026-11-19-tray-flyout-empty-window.md) | Empty tray flyout (#40): WebView2 `IsVisible` on a window created hidden, fyne.io/systray click mapping and callback message, go-webview2 navigation callback | ADR-0056 |
| [2026-11-19-install-script-signature](2026-11-19-install-script-signature.md) | cosign `verify-blob` with a Sigstore bundle (flags, 2.4/3.0 bundle format), GoReleaser signs output, `gh attestation verify`; runs against v0.6.0-rc.5 | ADR-0057 |
| [2026-11-19-landing-single-theme-and-page-transitions](2026-11-19-landing-single-theme-and-page-transitions.md) | Cross-document View Transitions (`@view-transition`, Chrome 126, `rel=expect blocking=render`), keeping the section on a language switch, back-to-top pattern, WCAG AA of the Signal-amber band | ADR-0060 |
| [2026-11-19-landing-gold-contrast](2026-11-19-landing-gold-contrast.md) | WCAG AA of one gold accent on Bone, Ink and a gold band; fixed-height terminal log (`role=log`, focusable scroller) | ADR-0066 |
| [2026-11-19-landing-guide-accuracy](2026-11-19-landing-guide-accuracy.md) | Stale statements on the landing guide checked against the code (installers, wizard, labels, firewall names, `warp-cli registration new`) and the step-by-step instruction format (Microsoft Writing Style Guide) | ADR-0061 |
| [2026-11-19-loopback-cookies-and-listener-owner](2026-11-19-loopback-cookies-and-listener-owner.md) | Cookies are not port-isolated (RFC 6265 §8.5), sessionStorage per origin, Secure cookies on loopback per browser, CSP `'self'` and `ws:`, owner of a loopback listener without admin (Windows, Linux, macOS) | ADR-0062 |
| [2026-11-19-floating-layers-and-own-controls](2026-11-19-floating-layers-and-own-controls.md) | Floating UI vs. alternatives (license, size, maintenance), the Popover API top layer above a modal dialog, CSP `style-src` vs. CSSOM writes (measured in Chromium), WAI-ARIA APG patterns for tooltip, menu button, select-only and editable combobox, date grid; week start per language; the asynchronous connect in the daemon | ADR-0067 |
| [2026-11-19-react-aria-components](2026-11-19-react-aria-components.md) | React Aria Components vs. Radix, Ariakit, Headless UI (controls, license); CSP: CSSOM positions, the `<style>` React Aria injects and how it is avoided; portals inside a modal dialog; bundle before/after; locales plugin | ADR-0068 |
| [2026-11-20-landing-style-and-contour-edges](2026-11-20-landing-style-and-contour-edges.md) | Which known style the landing is (Terminal/CLI UI, Cassette Futurism, FUI; not neubrutalism); accent dose; section-edge techniques (gradients, clip-path, SVG masks), a11y, reduced motion, CSP | ADR-0070 |
| [2026-11-20-tray-flyout-open-latency](2026-11-20-tray-flyout-open-latency.md) | Where the flyout open time goes (lazy WebView2 creation, daemon probe on every click), WebView2 pre-warming and reuse guidance, measurements of one smoke run | ADR-0074 |
| [2026-11-20-antivirus-blocked-binary-in-installers](2026-11-20-antivirus-blocked-binary-in-installers.md) | Windows errors 225/226 when an antivirus blocks a start, the PowerShell exception shape (measured), Defender Protection history actions and false-positive submission, what `!ml` means (no official definition), shell exit codes 126/127/128+N | ADR-0073 |
| [2026-11-20-install-scripts-cli-and-tray](2026-11-20-install-scripts-cli-and-tray.md) | How rustup, Tailscale and Docker Desktop install everything by default with an opt-out; Inno Setup uninstall key and silent upgrade flags; Microsoft's Server Core check (ServerLevels); freedesktop desktop-session variables; what the Windows release assets contain; GUI-subsystem exe output to a pipe (measured) | ADR-0075 |
| [VPN coexistence](2026-11-21-vpn-coexistence.md) | Providers, default routes, diagnosis, two full tunnels and the kill switch | ADR-0086, ADR-0099 |
| [Proton file next to the Proton app](2026-11-23-proton-same-account.md) | Proton file format, shared 10.2.0.2 address, advanced kill switch, pending Windows test | ADR-0103 |
| [VPN routes and what wins](2026-11-24-vpn-routes-precedence.md) | OpenVPN file/pushed routes and `net_gateway`, WireGuard AllowedIPs replaced by rules, OS longest prefix then metric (Windows, Linux), wg-quick `suppress_prefixlength`, `priority` never reaches the OS | ADR-0107 |
| [Native file picker and .ovpn references](2026-11-24-native-file-picker.md) | OpenVPN --cd / inline files, zenity (no cgo), Windows foreground rules and probe, manual test | ADR-0105 |
| [Profile priority](2026-11-24-profile-priority.md) | `policy.New` rank = priority or position on one scale, defaults of 10, no range check before, Little Snitch ranks an explicit priority first | ADR-0108 |
| [Executable routing](2026-11-24-per-app-routing.md) | Routing executables by VPN profile | ADR-0109 |
| [Five provider apps](2026-11-24-five-provider-apps.md) | Mullvad, PIA, ExpressVPN, Windscribe and CyberGhost | ADR-0110 |
| [Executable precedence](2026-11-25-executable-egress-precedence.md) | Runtime activation and platform constraints | ADR-0111 |
| [Find an .ovpn's files](2026-11-24-find-ovpn-files-automatically.md) | Where OpenVPN clients keep configs, matching a dropped file to its original, PEM-only outside reads | ADR-0112 |
| [Direct diagnostics](2026-11-21-diagnostics-deep-links.md) | Authenticated dashboard entry points and tray colors | ADR-0083 |
| [Tunnel-down detection](2026-11-21-tunnel-down-detection.md) | TCP sampling and firewall events | ADR-0084 |
| [Domain input](2026-11-21-policy-domain-inputs.md) | DNS normalization and wildcard examples | ADR-0087 |
| [Panel session recovery](2026-11-21-panel-session-recovery.md) | Browser session invalidation after the first profile restart and local draft recovery | ADR-0082 |
| [Windows VPN egress](2026-11-21-windows-vpn-egress.md) | WireGuard default routes and TunnelBear device diagnostics on Windows | ADR-0090 |
| [First profile activation](2026-11-22-first-profile-live.md) | Apply the first profile and update the tray menu in place | ADR-0092 |
| [Windows uninstall](2026-11-22-uninstall-data-removal.md) | Distinguish data removal failures from leftover program files | ADR-0093 |
| [Windows installer shutdown](2026-11-22-windows-installer-shutdown.md) | Close the setup dashboard before updating installed files | ADR-0094 |
| [Rules and Windows VPN coexistence](2026-11-22-rule-activation-and-vpn-coexistence.md) | Separate saving and activation, limit retries, detect Proton's active tunnel and repair helper on upgrades | ADR-0095, ADR-0096 |
| [User disconnect and the kill switch](2026-11-23-user-disconnect-kill-switch.md) | Why a panel disconnect was reported as a drop (#46) | ADR-0097 |
| [Uninstall under sudo and deferred delete](2026-11-23-uninstall-sudo-and-deferred-delete.md) | `HOME` under sudo/doas/pkexec, Inno working directory, deleting the running `kongtrol.exe` | ADR-0100 |
| [Bounded reconnect and restore](2026-11-23-bounded-reconnect-and-restore.md) | Retry limits and re-arm signals, persisted intent, sign-in start per OS | ADR-0098 |
| [Linux WireGuard and tray](2026-11-21-linux-tray-and-wireguard.md) | Existing kernel links and desktop launch | ADR-0088 |
| [Landing and release refresh](2026-11-21-landing-release-refresh.md) | Compatibility summary, visuals and stable release refresh | ADR-0089 |

## Template

Name: `YYYY-MM-DD-topic-with-dashes.md` (date the research was done). Copy this:

```markdown
<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Research: <topic>

Version 1.0.0 · YYYY-MM-DD

## Question

What we needed to know, and for which decision.

## Sources

| # | Source | URL | Accessed |
|---|---|---|---|
| 1 | Publisher — page title | https://… | YYYY-MM-DD |

## Findings

- Finding, with a short quote where wording matters [1].
- Anything not confirmed by a primary source: **no verificado** (not verified), and why.

## Confidence

High / Medium / Low, and what it rests on (primary docs, code, third-party, reasoning).

## Open questions

- What is still unknown and how to find out.

## Used by

- ADR-NNNN
```

Rules: prefer primary sources (vendor docs, RFCs, standards, source code); record the access date;
quotes are short; a later re-check gets a new dated note or a version bump, never a silent edit.
