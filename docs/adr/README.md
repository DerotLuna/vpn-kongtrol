<img src="../../assets/brand/logo-kong-64.png" alt="VPN Kongtrol" width="48" align="left" />

# Architecture Decision Records

Version 1.40.0 · 2026-12-27

Every product or architecture decision in Kongtrol is recorded here as an ADR, using the
[MADR 4.0.0](https://adr.github.io/madr/) template (why MADR: [ADR-0001](0001-record-decisions-with-madr.md),
research: [ADR templates](../research/2026-11-17-adr-templates.md)). Investigations that back a
decision live in [`docs/research/`](../research/README.md).

## Index

| ADR | Title | Status | Date |
|---|---|---|---|
| [0150](0150-preview-and-select-provider-zip-archives.md) | Preview and select profiles from provider ZIP archives | Proposed | 2026-12-27 |
| [0151](0151-import-tunnelblick-tblk-packages.md) | Import Tunnelblick `.tblk` packages as inert OpenVPN candidates | Proposed | 2026-12-27 |
| [0152](0152-import-viscosity-visc-folders.md) | Import one OpenVPN profile from a Viscosity `.visc` folder | Proposed | 2026-12-27 |
| [0153](0153-local-wireguard-qr-image-and-camera-import.md) | Decode WireGuard QR images locally and use the browser for camera capture | Proposed | 2026-12-27 |
| [0134](0134-petroleum-jade-brand-direction.md) | Petroleum/jade direction and one primary Kong | Accepted direction; implemented by 0135 | 2026-12-02 |
| [0135](0135-petroleum-jade-brand-implementation.md) | Same-face variants and shared accessible petroleum/jade roles | Partially superseded by 0138 (full-color formats/social cards) and 0140 (compact icons) | 2026-12-02 |
| [0136](0136-astro-static-landing-and-seo.md) | Astro static landing, islands and SEO/browser checks | Accepted | 2026-12-02 |
| [0137](0137-progressive-brand-motion.md) | Progressive guardian/download motion | Superseded by 0141 | 2026-12-02 |
| [0138](0138-raster-fidelity-and-banner-social-cards.md) | Preserve current raster art and use localized banner-based social cards | Accepted direction | 2026-12-02 |
| [0139](0139-preserve-illustration-lightness.md) | Preserve smooth illustration glow and use the single-sentence Kongtrol promise | Accepted implementation direction | 2026-12-02 |
| [0140](0140-color-favicon-and-tray.md) | Primary color face for favicons, tray and small ICO frames | Partially superseded by 0142 (landing favicon framing) | 2026-12-02 |
| [0141](0141-bounded-illustration-motion.md) | Light guardian and bounded illustrated download section | Accepted | 2026-12-02 |
| [0142](0142-landing-mark-visibility.md) | Larger landing marks and compact favicon | Accepted | 2026-12-02 |
| [0133](0133-linux-wireguard-apparmor-and-iptables.md) | Linux WireGuard AppArmor and iptables multicall | Accepted | 2026-11-26 |
| [0001](0001-record-decisions-with-madr.md) | Record decisions as MADR ADRs, research as dated notes | Accepted | 2026-11-17 |
| [0002](0002-agents-md-cross-vendor-instructions.md) | `AGENTS.md` as the cross-vendor agent instructions | Accepted | 2026-11-17 |
| [0003](0003-product-model-gui-first-cli-complete.md) | One product, GUI-first, CLI-complete | Accepted | 2026-11-17 |
| [0004](0004-detached-daemon-lifecycle.md) | Detached daemon: views never stop tunnels, only `down` | Accepted | 2026-11-17 |
| [0005](0005-privileged-helper-service.md) | Privileged helper service: closed op list, IPC auth, lease, fail-open | Accepted | 2026-11-17 |
| [0006](0006-provider-adapters-attach-mode.md) | Provider adapters with attach mode; direct WireGuard/OpenVPN way | Accepted | 2026-11-17 |
| [0007](0007-openvpn-pushed-routes-binary-cd.md) | OpenVPN: accept pushed routes, binary resolution, `--cd` | Accepted | 2026-11-17 |
| [0008](0008-policy-routing-on-tunnel-down.md) | Policy routing for all adapters, `on_tunnel_down`, notices | Superseded by ADR-0084 | 2026-11-17 |
| [0009](0009-kill-switch-split-tunneling.md) | Kill switch for split tunneling: block-only, per destination | Accepted | 2026-11-17 |
| [0010](0010-public-ip-check-opt-in.md) | Public IP check is opt-in (Local only) | Accepted | 2026-11-17 |
| [0011](0011-dashboard-vite-react-ts.md) | Dashboard migration to Vite + React + TS by phases, at `/app/` | Superseded by ADR-0043 | 2026-11-17 |
| [0012](0012-landing-cloudflare-pages-multilingual.md) | Landing on Cloudflare Pages, `kongtrol.app`, ES + EN | Accepted; hosting superseded by 0022 | 2026-11-17 |
| [0013](0013-brand-single-source.md) | Brand assets: single source in `assets/brand` | Accepted | 2026-11-17 |
| [0014](0014-i18n-language-resolution.md) | i18n: saved choice, then OS; dashboards follow the browser | Accepted | 2026-11-17 |
| [0015](0015-ci-scoped-builds-generated-docs.md) | CI: build only what changed, generated docs, non-blocking doc checks | Accepted | 2026-11-17 |
| [0016](0016-legal-contact-model.md) | Legal and contact: individual open-source project, Apache-2.0 | Accepted | 2026-11-17 |
| [0017](0017-dependabot-and-github-security.md) | Dependabot grouped weekly; GitHub security features | Superseded by 0021 | 2026-11-17 |
| [0018](0018-failover-only-to-declared-profiles.md) | Failover only to explicitly declared profiles | Accepted | 2026-11-17 |
| [0019](0019-track-supported-go-release.md) | Track a supported Go release (1.27) | Accepted | 2026-11-17 |
| [0020](0020-forticlient-multi-version-strategies.md) | FortiClient multi-version support: detect the version, pick a strategy, keep attach fallback | Accepted | 2026-11-17 |
| [0021](0021-renovate-for-dependency-updates.md) | Renovate for dependency updates; Dependabot only for alerts | Accepted | 2026-11-17 |
| [0022](0022-landing-on-workers-static-assets.md) | Landing on Cloudflare Workers static assets (Workers Builds) | Accepted | 2026-11-17 |
| [0023](0023-provider-logos-on-landing.md) | No third-party logos on the landing: our own monograms for every VPN | Accepted | 2026-11-18 |
| [0024](0024-landing-motion-a11y-performance.md) | Landing polish: CSS-only motion without layout shift, WCAG 2.2 AA, Core Web Vitals | Accepted (boot resume superseded by 0026) | 2026-11-18 |
| [0025](0025-desktop-release-channels-first-run.md) | Desktop release, package managers, signing, safe upgrades and first run without a terminal | Accepted; uninstall data and update check superseded by 0034 | 2026-11-18 |
| [0026](0026-landing-hydrate-prerendered-html.md) | Landing hydrates its prerendered HTML (hydrateRoot) with a hydration check in CI | Partially superseded by ADR-0136 (tooling) | 2026-11-18 |
| [0027](0027-landing-download-ctas.md) | Landing download buttons: one primary per view, recommended OS, phones send the page to a computer | Accepted | 2026-11-18 |
| [0028](0028-landing-hig-material3-review.md) | Landing review with Apple HIG and Material 3: 11px text floor, 44px targets, state layers, readable guide on phones | Accepted | 2026-11-18 |
| [0029](0029-landing-device-class-before-first-paint.md) | Landing marks phones before first paint (boot script `data-device`) so the hero never shifts | Accepted | 2026-11-18 |
| [0030](0030-wireguard-liveness-by-handshake.md) | WireGuard liveness by latest handshake (read-only helper op `wg.stats`); a silent server is a drop, unreadable counters say "unknown" | Accepted | 2026-11-18 |
| [0031](0031-landing-load-performance.md) | Landing load performance: inline CSS, hashed fonts, immutable caching, composited and on-screen-only demo loops, Suspense-split hydration | Partially superseded by ADR-0136 (tooling) | 2026-11-18 |
| [0032](0032-shared-diagnostics-and-export.md) | Shared diagnostics (`internal/doctor`, hint + only `helper_install` fix) and round-trip config export (`internal/configexport`) for CLI, API and dashboard; tray offers the helper without a daemon | Accepted | 2026-11-18 |
| [0033](0033-cli-command-restructure.md) | Reestructura de comandos del CLI: nombres unificados (policy list/show, ip, routes --system, config default-group, reload [perfil]), alias viejos ocultos con aviso traducido, preguntas solo en terminal (--yes), init/up ofrecen el ayudante, config killswitch/dns-guard | Accepted | 2026-11-18 |
| [0034](0034-uninstall-and-update-notice.md) | Uninstall keeps data unless asked (purge with exact keychain entries, never package-manager files); opt-in update notice from GitHub Releases, ≤1/24 h, never auto-update | Accepted | 2026-11-18 |
| [0035](0035-install-scripts-pinned-and-release-assets.md) | One-line install scripts: pinned to the published tag from `landing/src/links.ts` now; from v0.6.0 release assets (+ checksums) behind `kongtrol.app/install.sh` (302 to `releases/latest/download`) | Accepted | 2026-11-18 |
| [0036](0036-tray-flyout-window.md) | Branded tray flyout on left click: `web/ui` `/app/tray` in a pure-Go WebView2 popup next to the icon on Windows (loopback-only, origin filter, nonce bridge); native menu on right click and on macOS/Linux | Accepted | 2026-11-18 |
| [0037](0037-native-tray-menu-states-and-installer-upgrade.md) | Native tray menu: translated states, connected first with state dots, stopped-daemon state with "Iniciar Kongtrol", version line, icon from the vector mark with a state badge; installer PATH on by default and helper updated on every upgrade when outdated; doctor warns about other kongtrol copies in PATH | Accepted | 2026-11-18 |
| [0038](0038-new-dashboard-architecture-and-patterns.md) | New dashboard: react-router + TanStack Query fed by the WebSocket, isolated auth, shared helper state, IA of 7 sections, component kit, vector theme-adaptive brand | Accepted; router superseded by 0041, favicon by 0140 | 2026-11-18 |
| [0039](0039-browser-sessions-one-time-nonce.md) | Browser sessions: one-time nonce (`#k=`, 60 s) minted by native clients, traded for an in-memory HttpOnly session cookie; pages never hand out credentials; Host checked on every route | Accepted | 2026-11-18 |
| [0040](0040-local-hardening-review-2026-11.md) | Local hardening: purge/uninstall delete only Kongtrol's files, WireGuard tunnels bound by key, update link built from the tag, safe names, CI secrets per step and SHA-pinned actions | Accepted; Windows delayed delete superseded by 0100 | 2026-11-18 |
| [0041](0041-dashboard-data-router-and-unsaved-guard.md) | New dashboard: data router (`createBrowserRouter`), "Tienes cambios sin guardar" guard with `useBlocker` + `beforeunload`, pages loaded on demand; supersedes ADR-0038 decision 1 | Accepted | 2026-11-18 |
| [0042](0042-dashboard-api-completeness.md) | Dashboard API completeness: audit verified/rotated by size/retention/date query, leak action removed (leak only notifies, connected profiles only), profile rename + delete with references + file import, localized group/scheduler errors, scheduler hot reload + rule `enabled`, stable policy order, manual-reconnect notice, gzip for `/app/` | Accepted | 2026-11-18 |
| [0043](0043-new-dashboard-replaces-classic.md) | The new dashboard replaces the classic one and moves to `/`: parity gate closed, `/app/*` and classic pages redirect (308), `/tray`, classic dashboard + `/brand/` deleted, CSP without `unsafe-inline`; supersedes ADR-0011 | Accepted | 2026-11-18 |
| [0044](0044-tray-glyph-relleno.md) | Tray glyph relleno: the tray / menu bar icon is the solid mark derived from the logo (`source/logo-kong-solid.svg`), status dot 17 % with a gap ring (`assets.BadgeGeometry`); refines ADR-0037 §3 | Superseded by ADR-0140 | 2026-11-18 |
| [0045](0045-explorer-double-click-notice.md) | Double click on `kongtrol.exe` (Explorer, no arguments) shows a translated notice pointing to the installer and waits for Enter; cobra mousetrap off; release body starts with the Windows installer line | Accepted | 2026-11-19 |
| [0046](0046-installers-detect-existing-install.md) | Every installer (Inno Setup, `install.sh`, `install.ps1`) detects an existing install and says update / reinstall / older version, skips questions already answered; `service install` leaves a current helper alone; refines ADR-0037 §7 | Accepted | 2026-11-19 |
| [0047](0047-product-name-kongtrol-and-logo-sizes.md) | The product name is "Kongtrol" ("VPN" only in the tagline; repo, module, keychain unchanged); solid mark up to 32 px (favicon), line art from 36 px | Partially superseded by ADR-0135 (artwork) | 2026-11-19 |
| [0048](0048-tagline-todas-tus-vpn-bajo-kongtrol.md) | Tagline "Todas tus VPN bajo Kongtrol" / "All your VPNs under Kongtrol" (play on "control"); refines ADR-0047 point 1 | Accepted | 2026-11-19 |
| [0049](0049-installer-language-from-system.md) | Windows installer `ShowLanguageDialog=auto`: system language for ES/EN, dialog only for other languages, also on updates | Accepted | 2026-11-19 |
| [0050](0050-installer-resume-tunnels-and-open-request.md) | Updates reconnect the tunnels that were up (`down --all --remember` → `resume`, reusing `daemon --restart`); installer checkbox by profiles, "crear mi primera VPN" = `kongtrol-tray --open /profiles` (always opens) | Accepted | 2026-11-19 |
| [0051](0051-logo-size-cutoff-solid-to-64px.md) | Logo cutoff: solid mark up to ~64 px (landing header 40/36 px), line art from ~128 px (footer ≥ 160 px); refines ADR-0047 points 4–5 | Superseded by ADR-0135 | 2026-11-19 |
| [0052](0052-app-icon-and-installer-branding.md) | App icon: Ink squircle plate with the solid mark in Bone (the only logo with a background), plain mid-tone mark up to 24 px, per-platform geometry; icon in `kongtrol.exe` too (`rsrc`); Inno wizard images per DPI, tagline as translated text, cut-off Ready text fixed; refines ADR-0044 §2, ADR-0047 §4 | Partially superseded by ADR-0135/0140 (artwork) | 2026-11-19 |
| [0053](0053-profiles-applied-live.md) | VPN profiles created, edited, renamed and deleted without restarting the daemon (`vpn.Set` copy-on-write + `app.AdapterSync`); a connected profile keeps its settings until reconnected (`reconnect_required`, `?reconnect=true`); detect says if an app's tunnel is up | Accepted | 2026-11-19 |
| [0054](0054-recent-destinations-memory-only.md) | Recent destinations (`/api/v1/connections/recent`, `kongtrol traffic recent`): memory only, 500 entries, 1 h, on by default with a switch | Accepted | 2026-11-19 |
| [0055](0055-add-sheet-one-entry-point.md) | One "＋ Agregar" sheet hosted by the dashboard shell for every add (VPN I use, file import, site through a VPN), deep link `?add=…`; "Guardar y activar" restarts only when the daemon cannot apply it live; connected edits "Guardar y reconectar"; input read like `policy.ClassifyTargets` (shared test table) | Accepted | 2026-11-19 |
| [0056](0056-tray-flyout-ready-fallback.md) | Tray flyout: WebView2 controller visible on every show; the page answers `ready` only when on screen, after load and every show; no answer in 3 s → close it, open the native menu, log the cause, native menu on left click until restart (refines ADR-0036) | Accepted | 2026-11-19 |
| [0057](0057-installers-verify-release-signature.md) | Install scripts verify the Sigstore signature of `checksums.txt` with cosign 2.4+ when it is installed (bad or missing signature stops; `KONGTROL_SKIP_SIGNATURE=1` for pre-v0.6.0 releases); otherwise checksum only plus a one-line manual hint; cosign never downloaded | Accepted | 2026-11-19 |
| [0058](0058-linux-dropped-tunnel-dns-and-root-only-configs.md) | Linux: a dropped tunnel releases its DNS (kept for a full tunnel the kill switch holds); systemd-resolved per-link DNS; one kill switch notice per outage; root-only profile files copied with one OS prompt (sudo/pkexec) to a validating root child, never through the helper | Accepted | 2026-11-19 |
| [0059](0059-ci-parallel-jobs-and-superseded-runs.md) | CI: jobs wait only for output they use (UI build vs UI checks, release tests beside the macOS/Windows builds, Pages redirect without the landing build); superseded PR/branch runs cancelled, never tags/releases; `actions/*` pinned by SHA | Accepted | 2026-11-19 |
| [0060](0060-landing-single-theme-bands-and-line-art-marks.md) | Landing in one designed theme: Bone page, Ink bands, one Signal-amber download band, no theme switch (dashboard keeps its themes); key sections fit one laptop screen; downloads listed once; round back-to-top button; ES ↔ EN keeps the section with cross-document View Transitions; line-art mark in the header (54 px) and the in-page illustrations, solid for favicon/tray/tray mock | Partially superseded by ADR-0135 (artwork/colors) | 2026-11-19 |
| [0061](0061-landing-guide-gui-first-steps.md) | Setup guide rewritten GUI-first: panel place first, command second; numbered steps with a "you will see" line; problems as symptom → what to do → command per OS; installer/script per OS from links.ts; two Ink blocks (quickstart, how it works) on the Bone page | Accepted | 2026-11-19 |
| [0062](0062-origin-bound-sessions-token-rotation-listener-owner.md) | Browser session = cookie + per-page token (sessionStorage, `X-Kongtrol-Session`) + one-time 30 s WebSocket ticket; API token rotated on every daemon start and read per request; CLI/tray check the owner of the loopback listener before sending it (Windows SID, Linux uid, macOS unknown); CSP names the one ws origin | Accepted | 2026-11-19 |
| [0063](0063-kill-switch-lan-protected-read-and-release-hardening.md) | Review fixes: a full-tunnel kill-switch block covers the LAN unless `allow_lan` (no DNS fallback to the router); the root read releases only a WireGuard/OpenVPN client profile with one link and refuses with one generic message; release jobs without caches, in the `release` environment, exact GoReleaser/pnpm/govulncheck; install scripts never sudo into a manifest folder (reuse a default or user-writable one) and run from a function | Accepted | 2026-11-19 |
| [0064](0064-audit-log-retention-and-coverage.md) | Audit log: retention_days unset/0 = 30, new max_total_mb (default 500, oldest first), cleanup at start, per new file and every midnight; every mutating API request audited at metadata level (who, what, result, no body), refused credentials throttled, daemon start/stop and kill switch state; `kongtrol config audit-log` | Accepted | 2026-11-19 |
| [0065](0065-windows-provider-app-detection.md) | Proton VPN / NordVPN / Surfshark on Windows found by the uninstall entry and default folders, newest `v<version>` folder compared numerically; one lookup shared by detection and the adapters' launch | Accepted | 2026-11-19 |
| [0066](0066-landing-gold-accent-footer-and-fixed-hero-terminal.md) | Landing accent is one gold `#ffb020` on every tone (fills with Ink text, Ink accent text with gold marks on Bone, a gold download band); footer GitHub once and facts above the wordmark; fixed-height hero terminal log | Partially superseded by ADR-0135 (colors) | 2026-11-19 |
| [0067](0067-dashboard-floating-layers-own-controls-and-action-transitions.md) | Dashboard: Floating UI + Popover API for every floating layer (CSSOM positioning, CSP unchanged); own Tooltip, Menu (⋯), Select, Combobox and DateRangePicker in the kit (replaces ADR-0043's native select); one primary per row; tables to cards by container width; tunnel and group actions stay pending until the live state ends them, with a timeout and what to do | Accepted; refined by ADR-0068 | 2026-11-19 |
| [0068](0068-dashboard-kit-on-react-aria-components.md) | Dashboard kit primitives on React Aria Components (Select, searchable MultiSelect with chips, DateRangePicker with live range, Tooltip; overlays portal into the open dialog; CSP kept with a `<style>` guard; es/en locales only); Floating UI, own Combobox and Menu removed; audit filter by several profiles (API + CLI); icon-square row actions with tooltips; Inicio in two independent columns; no language/theme in the header; collapsible side menu | Accepted | 2026-11-19 |
| [0069](0069-dashboard-and-tray-use-the-landing-gold.md) | Dashboard and tray flyout use the landing gold `#ffb020` on both themes with the landing's roles (fill, text, mark) plus an Ink edge and mark for filled controls on Bone; light focus is an Ink ring; tray flyout: connected first, kill-switch notice, "Agregar VPN" (`open-add`), what-to-do for failed connects | Superseded by ADR-0135 | 2026-11-20 |
| [0070](0070-landing-instrument-terminal-style-contour-edges-and-short-gold-band.md) | Landing style "Terminal de instrumentos" (Terminal/CLI UI + instrument panel, contour lines as signature); tone bands end on contour-line edges (CSS masks, varied per boundary, some straight); the gold band holds only the download call to action, the rest on Bone | Partially superseded by ADR-0135/0137/0141 (palette, imagery and download band) | 2026-11-20 |
| [0071](0071-panel-navigation-polish-traffic-order-and-release-tag-pinning.md) | Panel tabs never scroll when they fit; side menu collapses with an animation and a direction arrow; Tráfico in order of importance; landing tmux bar lists only the page sections; release pins GORELEASER_CURRENT_TAG / PREVIOUS_TAG (stable tag on its rc commit) | Accepted | 2026-11-20 |
| [0072](0072-live-settings-changes-and-flyout-reauth.md) | Successful API changes are announced on the WebSocket (opt-in envelopes, ?events=1): panel tabs and the tray flyout refetch and re-read preferences at once; the flyout asks the tray to reload it (`reauth`) when a daemon restart ended its session; window focus on open | Accepted | 2026-11-20 |
| [0073](0073-installers-stop-when-the-new-binary-cannot-run.md) | `install.ps1`, `install.sh` and the Windows installer probe `kongtrol version`: a binary the system will not run (Defender false positive, Gatekeeper, noexec) stops the install before the old copy is touched, the old copy comes back if the installed one fails, "updated" only after it runs; installed version kept in the manifest for the downgrade check | Accepted | 2026-11-20 |
| [0074](0074-tray-flyout-prewarm-and-reauth.md) | Tray flyout pre-warmed once the daemon answers (hidden window, page loaded); a warm click shows it with no daemon probe; reload with a fresh nonce when the api-token changed or the page posts `reauth` (≤ 1 per 5 s); open timings in `tray.log` (cold always, warm above 150 ms) (refines ADR-0036/0056) | Accepted | 2026-11-20 |
| [0075](0075-install-scripts-install-cli-and-tray.md) | Every install path gives the same product: `install.sh` / `install.ps1` install CLI + tray by default (`install.ps1` from the release zip, Start menu shortcut, HKCU Run "Kongtrol"); `--cli-only` / `-CliOnly` / `KONGTROL_CLI_ONLY=1`, or no desktop (Linux without a session, Windows Server Core), installs only the CLI; updates keep the manifest choice; `install.ps1` refuses next to a Windows installer copy; tray `--version` probe; `kongtrol uninstall` removes the tray, shortcut and Run value | Accepted | 2026-11-20 |
| [0076](0076-data-and-privacy-wording.md) | Data and privacy wording: every string about data says where it lives (this computer: `~/.kongtrol` + system keychain, no copy elsewhere), what leaves (only the two opt-in lookups) and what is deleted (folder, passwords, audit key; what stays; cannot be undone); uninstall help, export, wizard kill switch/DNS guard hints, dashboard Privacy/delete dialog, landing privacy/terms/guide (refines ADR-0034 wording) | Accepted | 2026-11-20 |
| [0077](0077-which-file-for-whom-app-first-downloads.md) | Release notes and landing say which file is for whom; macOS downloads the app (universal zip), Linux shows the one-line install (app + command) and points to .deb/.rpm; bare binaries labelled "command only" | Accepted | 2026-11-20 |
| [0078](0078-panel-motion-hover-intent-and-fixed-action-slots.md) | Panel: sliding tab mark, hover that says what the click does (Desconectar red, gold glow + Ink edge), fixed row slots [secondary][main][＋], fluid status pills, loader for pending latency, one-line Inicio lead | Accepted | 2026-11-20 |
| [0079](0079-landing-hero-cta-and-one-screen-footer-on-phones.md) | Landing: bigger hero call to action with a facts row; footer fills one phone screen (mark beside the claim, links in rows, no chips, no tmux offset); the phone jump menu hides with the header | Accepted | 2026-11-20 |
| [0080](0080-import-detects-wireguard-or-openvpn-by-content.md) | A .conf is imported as WireGuard ([Interface]) or OpenVPN (client/remote/dev tun…) by its content — OpenVPN GUI on Windows uses .conf; OpenVPN files with separate certificates are used in place (profile path), not copied | Accepted | 2026-11-20 |
| [0081](0081-author-and-publisher-ruben-luna.md) | Author and publisher "Rubén Luna" everywhere (Windows installer, packages, winget, AUR, npm, macOS app), a NOTICE file shipped with LICENSE, and "Hecho con ♥ por Rubén Luna" in the landing footer | Accepted | 2026-11-20 |
| [0083](0083-direct-diagnostics-from-errors.md) | Open Diagnostics directly from connection errors | Accepted | 2026-11-21 |
| [0082](0082-resume-first-rule-after-panel-sign-in.md) | Reopen the panel with a fresh nonce after the first profile restart and resume the rule draft | Accepted | 2026-11-21 |
| [0084](0084-per-profile-tunnel-down-protection.md) | Inherit tunnel-down protection from a VPN profile and enforce it independently of TCP observation | Accepted | 2026-11-21 |
| [0085](0085-native-wireguard-default-egress.md) | Opt into native WireGuard default routing on Linux | Superseded by ADR-0090 | 2026-11-21 |
| [0086](0086-observe-vpn-coexistence.md) | Report observed VPN coexistence signals | Accepted | 2026-11-21 |
| [0087](0087-normalize-rule-dns-input.md) | Normalize DNS names in VPN rules | Accepted | 2026-11-21 |
| [0088](0088-tray-command-and-existing-linux-wireguard.md) | Open the tray on demand and reuse active Linux WireGuard links | Accepted | 2026-11-21 |
| [0089](0089-compact-landing-and-release-refresh.md) | Compact compatibility, guide FAQ, landing visuals and release refresh | Accepted | 2026-11-21 |
| [0090](0090-wireguard-default-egress-windows.md) | Select WireGuard default egress on Windows and Linux | Accepted | 2026-11-21 |
| [0091](0091-play-the-route-map-on-selection.md) | Play the route map when a visitor selects a destination | Accepted | 2026-11-21 |
| [0092](0092-activate-first-profile-live.md) | Apply the first profile in the current panel and tray session | Accepted | 2026-11-22 |
| [0093](0093-report-uninstall-data-removal.md) | Report Windows uninstall data removal failures | Accepted | 2026-11-22 |
| [0094](0094-stop-setup-daemon-before-upgrade.md) | Stop the setup daemon before updating Windows files | Accepted | 2026-11-22 |
| [0095](0095-save-rules-paused-and-bound-auto-connect.md) | Save rules paused, bound traffic-triggered retries and defer direct WireGuard while Proton is active on Windows | Accepted | 2026-11-22 |
| [0096](0096-repair-missing-helper-on-windows-upgrade.md) | Install or repair a missing helper with its task selected on Windows upgrades | Accepted | 2026-11-22 |
| [0097](0097-user-disconnect-never-a-drop.md) | A user disconnect is never a kill switch drop: an intended tunnel re-arms only after it was seen down and up again | Accepted | 2026-11-23 |
| [0098](0098-bounded-reconnect-and-restore-at-start.md) | Bounded reconnects, restore at start and a visible sign-in switch | Accepted; default of restore_tunnels superseded by 0101 | 2026-11-23 |
| [0099](0099-refuse-second-full-tunnel-and-switch-aware-kill-switch.md) | Refuse a second full tunnel and never block a full-tunnel drop another VPN replaced | Accepted | 2026-11-23 |
| [0100](0100-uninstall-sudo-deferred-delete-inno-workdir.md) | Uninstall under sudo, deferred self-delete and Inno working directory | Accepted | 2026-11-23 |
| [0101](0101-guided-restore-at-start-and-network-wait.md) | Ask once before restoring VPNs at start, wait for the network, never launch provider apps at boot | Accepted | 2026-11-23 |
| [0102](0102-kill-switch-offered-after-first-drop-and-recover-button.md) | Offer the kill switch once after the first unexpected drop; "Recuperar internet" on every kill switch block; notice offers (`monitor.Event.Offer`) | Accepted | 2026-11-23 |
| [0103](0103-proton-same-account-and-shared-tunnel-address.md) | A Proton file never runs next to the Proton app; one tunnel address, one tunnel (refines 0099) | Accepted | 2026-11-23 |
| [0104](0104-move-rules-to-provider-app-profile.md) | After adding a provider app, offer to move the rules of that provider's files to it (`POST /api/v1/policies/move`, `kongtrol policy move`) | Accepted | 2026-11-23 |
| [0105](0105-import-ovpn-with-referenced-files.md) | Import an .ovpn with the files it names: native file picker through the daemon, several files at once, "Agregar <name>" (refines 0042) | Accepted | 2026-11-24 |
| [0106](0106-recent-list-load-more-and-held-updates.md) | Live lists (Recientes) use "load more" + filters and hold new entries behind "N nuevas · Mostrar", never pages (`kongtrol traffic recent --search/--via`) | Accepted | 2026-11-24 |
| [0107](0107-show-each-vpns-own-routes-read-only.md) | Show the routes each VPN brings by itself, read-only, with what wins against a rule (`GET /api/v1/vpns/routes`, `kongtrol routes vpn`) | Accepted | 2026-11-24 |
| [0108](0108-show-and-change-profile-priority.md) | Show each profile's priority where rules overlap, with who decided and a link to change it; visible priority field; `kongtrol profile priority`, `kongtrol profile list`, ORDER in `policy list`; range 0–1000 | Accepted | 2026-11-24 |
| [0109](0109-validate-routing-by-executable.md) | Validate routing by executable | Proposed | 2026-11-24 |
| [0110](0110-five-consumer-vpn-apps.md) | Integrate five consumer VPN apps | Accepted | 2026-11-24 |
| [0111](0111-activate-linux-executable-egress.md) | Activate executable egress on Linux and preserve explicit destination routes by default | Accepted | 2026-11-25 |
| [0112](0112-find-a-dropped-ovpns-files-automatically.md) | A dropped `.ovpn`'s identical original is found in the usual folders (name, size, SHA-256; bounded); absolute and `../` references read with PEM-only checks; "Elegir la carpeta donde están" (`import/pick-folder`, `ref_dir`); wider import sheet, stacked missing-files banner (refines 0105) | Accepted | 2026-11-24 |
| [0113](0113-label-app-rules-honestly.md) | Label program (`app:`) rules honestly until per-program routing exists: "aún no se aplica" in the Add sheet, Reglas, Tráfico, CLI and docs | Accepted | 2026-11-24 |
| [0114](0114-traffic-charts-skeleton-and-latency-states.md) | Tráfico charts: same-size skeleton (kit `SkeletonBlock`, aria-busy) and latency that never spins forever: loader for 45 s of samples, then "Sin medición para esta VPN" with why | Accepted | 2026-11-24 |
| [0115](0115-save-without-connecting.md) | New profiles in the "＋ Agregar" sheet: "Guardar y activar" (primary) saves and connects, "Guardar" only saves; CLI parity already (`profile add`, then `up`) (amends 0055) | Accepted | 2026-11-25 |
| [0116](0116-identical-copies-are-not-ambiguous.md) | A dropped .ovpn found in several complete folders whose referenced files are all identical is not ambiguous: the first by search-root order is used (refines 0112) | Accepted | 2026-11-25 |
| [0117](0117-file-dialog-stays-in-front.md) | The native file dialog stays topmost while open; a second click brings it to the front; closing the sheet closes it (refines 0105, 0112) | Accepted | 2026-11-25 |
| [0118](0118-check-the-file-before-saving.md) | The "＋ Agregar" file step checks the file as soon as it is chosen (same import with `"check": true`, nothing stored; a taken name is a field); saving waits for a passed check; CLI `profile import --check` (refines 0042, 0105, 0112, 0115) | Accepted | 2026-11-25 |

## Statuses

From MADR 4.0.0 and Nygard (see [research](../research/2026-11-17-adr-templates.md)):

| Status | Meaning |
|---|---|
| Proposed | Under discussion, not yet in force. |
| Accepted | In force. A suffix such as "(implementation in progress)" says the code does not fully match yet. |
| Rejected | Considered and not adopted; kept for the record. |
| Deprecated | No longer applies; nothing replaces it. |
| Superseded by ADR-NNNN | Replaced; the new ADR links back with "Supersedes ADR-NNNN". |

ADRs are immutable once accepted: to change a decision, write a new ADR that supersedes the old
one and only edit the old one's status line. Numbers are never reused (Nygard).

## How to add an ADR

1. Copy the structure of an existing ADR (MADR 4.0.0 sections: Context and Problem Statement,
   Decision Drivers, Considered Options, Decision Outcome, Consequences, Confirmation, More
   Information). The full template: https://github.com/adr/madr/blob/4.0.0/template/adr-template.md
2. Name it `NNNN-title-with-dashes.md` with the next free number.
3. Start with the logo line and `Version X.Y.Z · YYYY-MM-DD`, then a
   `Status · Date · Decision-makers` line.
4. Link the code that implements it and the research note(s) that back it. Every external fact
   needs a URL; if it could not be verified, write **no verificado** (not verified).
5. Add a row to the index above in the same change.
