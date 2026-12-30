# AGENTS.md

Version 1.40 · 2026-12-29

Guidance for coding agents (any vendor) working in this repository. `CLAUDE.md` only imports this file.

Public site: https://kongtrol.app (guide `/guia`, terms `/terminos`, privacy `/privacidad`, security `/seguridad`; English under `/en/` with localized slugs: `/en/guide`, `/en/terms`, `/en/privacy`, `/en/security`). `kongtrol.dev` and the old GitHub Pages URL only redirect there — never reference them.

## Module

`github.com/vpn-kongtrol/kongtrol` — Go 1.27+

## Common Commands

```bash
# Build
make build                  # current platform → build/dist/kongtrol
make build-all-cli          # cross-compile CLI for all platforms (CGO_ENABLED=0)
make build-tray-native      # tray app, native only (requires CGO)

# Test
go test ./...               # all packages
go test ./internal/policy/  # single package
go test -run TestEngine_ResolveIP ./internal/policy/  # single test
make test-race              # with race detector

# Docs (see docs/DOCS-TOOLING.md)
make docs                   # regenerate docs/CLI*.md, docs/cli.json, docs/CONFIG*.md
make docs-check             # report-only: stale generated docs, change impact, i18n parity

# Vet / lint
go vet ./...
golangci-lint run ./...

# Tidy
go mod tidy
```

The tray binary (`cmd/kongtrol-tray`) needs `CGO_ENABLED=1` and a native build only on macOS (Cocoa); on Windows and Linux `fyne.io/systray` is pure Go (Win32 / D-Bus StatusNotifierItem) and cross-compiles like the CLI (`cmd/kongtrol`). Packaging lives in `packaging/` (Inno Setup, macOS `.app`, `.desktop`, Homebrew formula, npm).

## Architecture

### Adapter pattern

Every VPN is a `vpn.VPNAdapter` (defined in `internal/vpn/adapter.go`). Each adapter package registers itself via `init()` using `vpn.Register(name, factory)`. The binary activates adapters through blank imports in `cmd/kongtrol/main.go`.

When adding a new adapter:
1. Create `internal/vpn/<name>/adapter.go` + `cli.go` + `util.go`
2. Call `vpn.Register("name", ...)` inside `func init()`
3. Add a blank import `_ "github.com/vpn-kongtrol/kongtrol/internal/vpn/<name>"` in `cmd/kongtrol/main.go`
4. Add the type key to the `oneof` validator in `internal/config/schema.go`
5. Add an example entry in `configs/example.yaml`

`Status()` must call `.Normalize()` on the internal status field before returning — zero value (`""`) must never escape to callers.

### Product decisions (settled — do not re-ask)

<!-- feature:providers -->
**Provider adapters vs direct configs.**
- A provider adapter (`forticlient`, `protonvpn`, `nordvpn`, `surfshark`, …) works with the
  provider's **official app**. Bringing the connection up and managing the tunnel are separate:
  however the app's connection gets up, Kongtrol manages the tunnel the same way (detects it by
  network interface — `interface:` overrides the name pattern — and attaches: status, watchdog,
  DNS, policies).
- On `up`: (1) if the tunnel is already up → attach; else (2) if `auto_connect` (default true)
  → launch the app and try to connect automatically (official CLI, or GUI automation for
  corporate clients); automation is **best effort** — if it fails (e.g. app version change) it
  is not an error: fall back to (3); (3) launch the app, tell the user what to do (translated)
  and **wait**, attaching as soon as the user connects — before or during `up`.
- If Kongtrol can't disconnect (no CLI), `down` asks the user to disconnect in the app and
  waits; the watchdog notifies instead of reconnecting.
- Never GUI-automate a consumer VPN app; GUI automation only for corporate clients with no
  alternative (e.g. FortiClient).
- The **direct** way, `type: wireguard` / `type: openvpn` with the provider's downloadable
  `.conf` / `.ovpn`, stays available and needs no app (e.g. Proton on Windows as `wireguard`).

<!-- feature:daemon_lifecycle feature:tray_exits -->
**Daemon lifecycle.**
- `kongtrol up` starts the detached hidden `kongtrol daemon` (or reuses a running one) and then
  opens a live view. Quitting any view (q / Ctrl+C, `status --watch`, tray, dashboard) **never**
  stops the daemon or its tunnels. Only `kongtrol down` (or the tray's
  "Salir y desconectar todo") stops them. No terminal has to stay open.
- Restore at start (ADR-0098): the daemon keeps the profiles the user wants up in
  `~/.kongtrol/run/wanted.json` (`daemonctl.Wanted`; atomic write on every change): added by a
  user connect that succeeds (`userConnectProfile`: API, `daemon <profiles>`), removed by a user
  disconnect, emptied by `POST /api/v1/shutdown` (`StartupHooks.OnStopAll`; a restart keeps it)
  and the data purge. Watchdog, scheduler and rule connects never touch it. On start, with
  preferences.json `restore_tunnels` on (unset = off, ADR-0101), `restoreWanted` first waits for
  the network (`monitor.NetworkReady`, every 2 s up to 90 s, then the next `NetworkFingerprint`
  change; no watchdog attempt spent), then connects them once; provider-app profiles are only
  attached if their tunnel is already up (`appattach.ActiveTunnel`), never launched; a failure
  hands over to the watchdog's bounded policy. The first successful user connect sets
  `restore_ask` (`markRestoreQuestion`): `GET /api/v1/startup` `ask: true` → the panel (Inicio)
  and tray flyout (`RestoreQuestion`) and `kongtrol up` (`offerRestoreAtStart`) ask once;
  `PUT {"restore_answer": bool}` answers (yes also turns on autostart when supported). "Abrir Kongtrol al iniciar sesión" is
  `internal/autostart` (Windows Run + `StartupApproved\Run`, XDG `Hidden=true`, macOS
  LaunchAgent); both in Ajustes › Al iniciar, `GET/PUT /api/v1/startup`,
  `kongtrol config autostart|restore-tunnels`.
- Planned startup connects are registered before the API listens (ADR-0121):
  client snapshots say `connecting` plus `restoring` for restore/restart, without
  changing internal adapter state. Cancel waits for the scheduled attempt before
  disconnecting; disabling restore cancels automatic restores, not explicit restarts.
  Provider restores use `ProfileService.ConnectAttached`, which never starts an
  adapter if its tunnel disappeared after planning.
- After `kongtrol down` the tray stays open: header "Kongtrol detenido", an "Iniciar Kongtrol"
  item (`ensureDaemon`), and it recovers by itself when any client starts the daemon again
  (it keeps polling; refused connection = stopped, timeout = "no responde"). ADR-0037.
- There is exactly one daemon per user; CLI, tray and dashboard are clients of its local API
  (127.0.0.1, token in `~/.kongtrol/api-token` for CLI/tray, rewritten on every daemon start and read
  per request, sent only through `daemonctl.HTTPClient`/`DialContext`, which first checks that the
  listener belongs to this user; browsers get a session from a one-time nonce, never the token:
  `daemonctl.(*Client).PanelURL`, ADR-0039; the session is the cookie plus a per-page token in
  `X-Kongtrol-Session`, the WebSocket a one-time ticket, ADR-0062). This local API is IPC on the same machine —
  nothing leaves the host.

<!-- feature:first_run -->
**First run and restart (ADR-0025).**
- The daemon applies the first saved profile through live adapter sync and exits setup mode in
  the same browser session. The tray replaces its temporary menu items in place (ADR-0092).
  If an explicit restart interrupts setup, the Add sheet can recover a local draft after a fresh
  nonce exchange. Unauthorized tabs stop REST requests and WebSocket ticket retries (ADR-0082).
- With no `kongtrol.yaml`, only `kongtrol daemon` may start, in **setup mode**
  (`config.NewEmpty()`, `GET /api/v1/setup`): the tray starts it and opens the dashboard's
  Perfiles page (`/profiles`), whose profile editor writes the first profile to `config.DefaultPaths()[0]`. Every
  other command still points to `kongtrol init`, which stays the terminal path.
- Restart = new daemon process: the dashboard's `POST /api/v1/restart` makes the daemon spawn
  `daemon --restart <connected profiles>` from its own executable and then stop like `down`;
  `kongtrol restart` stops it and spawns the replacement from the CLI's own executable (after a
  package-manager upgrade the binary path may change). The replacement waits for the old API to
  go away (holding the spawn lock) and drops profiles that no longer exist.
- The first-run tray menu also carries "Instalar ayudante (una vez)" (shown while the helper is
  missing, checked by pinging it when no daemon answers) plus a one-time notice
  `tray.helper_first_run` (ADR-0032).
- First run in one command: `kongtrol init` ends by checking the helper (`offerHelperInstall`,
  default yes) and asking "¿Conectar ahora?" (`finishInit`: restarts a running daemon, then the
  `up` path). `up` on a TTY offers the helper when a connect fails with
  `service.error.not_installed|outdated`. `reload` with profiles the daemon does not know offers
  the restart path (`restartRunningDaemon`, shared with `kongtrol restart`).

<!-- feature:cli_names -->
**CLI names and questions (ADR-0033).** Old command/flag names stay as hidden deprecated aliases
(`cmd/kongtrol/deprecated.go`: `deprecatedCommand` / `warnDeprecated` print `cli.deprecated` on
stderr; cobra/pflag deprecation texts are English-only, so they are not used). Yes/no questions
only through `cmd/kongtrol/prompt.go` (`confirmAction`): asked only on an interactive terminal,
never with `--json`/`-q`, `--yes` answers for scripts, otherwise print the "what to do" line.

<!-- feature:distribution -->
**Distribution (ADR-0025).** Tags `v*` run `release.yml`: macOS app (native, cgo), Windows Inno
Setup per-user installer (native), GoReleaser OSS for the rest (CLI, Linux/Windows tray,
archives, `.deb`/`.rpm`, Scoop, winget, AUR, SBOM, cosign), then attestations, Homebrew
**formula** (never a cask: casks get the quarantine flag) and npm (esbuild-style
`optionalDependencies`, no postinstall). Every publisher skips itself without its secret.
Upgrades in place keep `~/.kongtrol`, keychain entries and the helper, and reconnect the tunnels
that were up (ADR-0050): the NEW binary runs hidden `down --all --remember` (writes
`~/.kongtrol/run/resume.json`, one-shot, 24 h), then after files and the helper check
hidden `resume` reconnects them (`daemon --restart <profiles>`, or the running daemon's API). The
Inno finished-page checkbox depends on profiles existing; "crear mi primera VPN" runs
`kongtrol-tray --open /profiles`, which always opens it (also from a second tray instance).
`install.sh`/`install.ps1` are
release assets too, served as `https://kongtrol.app/install.sh` / `install.ps1` (302 to releases/latest,
`landing/public/_redirects`); the one-liner base lives only in `landing/src/links.ts` (ADR-0035). They
check `checksums.txt` and, only when `cosign` 2.4+ is installed, its Sigstore bundle first (bad or
missing signature stops; never download cosign; ADR-0057). Every path gives the same product (ADR-0075):
the scripts install CLI + tray by default (`install.ps1`: from `kongtrol_windows_<arch>.zip`, Start
menu shortcut, HKCU Run "Kongtrol"); `--cli-only` / `-CliOnly` / `KONGTROL_CLI_ONLY=1` (or no desktop:
Linux without DISPLAY/WAYLAND_DISPLAY/XDG_CURRENT_DESKTOP, Windows Server Core) installs only the CLI;
updates keep the manifest `components=` choice; `install.ps1` refuses next to an Inno install.
The release body starts with the Windows installer line (`.goreleaser.yaml` `release.header`); a
double-clicked `kongtrol.exe` (Explorer, no arguments) prints `cli.explorer_notice` and waits for
Enter — cobra's own mousetrap is off because it adds an English-only line (ADR-0045).
Every installer detects an existing install (Inno: HKCU `{AppId}_is1` `DisplayVersion` in
`InitializeSetup`; scripts: `install.manifest` + `kongtrol version`) and presents itself as
update / reinstall / older version (SemVer precedence, same table in all three), skipping
license/folder/tasks and reusing previous folders and choices; an older version is confirmed
only interactively (ADR-0046). Every installer first runs the new binary's `kongtrol version`: one the
system will not start (Defender false positive, Gatekeeper, noexec) stops the install before the
old copy is touched, a failed installed copy is rolled back, and "updated" is printed only after it
runs; the scripts keep the installed version in `install.manifest` (`version=`) so the downgrade
check works when the old binary cannot answer (ADR-0073). Plain `kongtrol service install` leaves a current helper alone
(no UAC/sudo) and says "Actualizando" for another version.

<!-- feature:uninstall -->
**Uninstall keeps data unless asked (ADR-0034).** `internal/uninstall`: `Detect` picks the channel
(install.sh/ps1 via `~/.kongtrol/install.manifest`, Windows installer = `unins000.exe` next to the
exe, package manager by path, else manual) and only script-installed files are ever deleted;
`Purge` deletes `~/.kongtrol` + exactly `vpn-kongtrol` keychain items `<profile>.username|password`
(profiles read from `kongtrol.yaml`, `config.yaml` and backups — go-keyring cannot list) +
`_system.audit_hmac_key`. Surfaces: `kongtrol uninstall [--purge|--data-only] [--yes] [--dry-run]`,
`install.sh --uninstall [--purge]`, `install.ps1 -Uninstall [-Purge]`, the Inno uninstaller
(asks, default No; silent never deletes), web/ui Ajustes "Borrar todos mis datos" →
`POST /api/v1/data/purge {"confirm":true}` (keeps the running daemon and tray files, including
WebView2, then restarts into setup). The standalone purge stops both processes before
removing their data (ADR-0093). The tray has no uninstall item on purpose.

<!-- feature:update_check -->
**Update notice: opt-in, never auto-update (ADR-0034).** `updates.check_enabled` (default false;
`kongtrol config update-check on|off|status`, web/ui Ajustes, one question in `init`).
`internal/update` asks `api.github.com/repos/DerotLuna/vpn-kongtrol/releases/latest` at most once
per 24 h (state `~/.kongtrol/update-check.json`), generic `User-Agent: kongtrol/<version>` only,
https, 5 s, 1 MiB, pre-releases ignored. Newer → `monitor.Event` `update_available`
(`update.event.available`, args latest/current/url) once per version; `version`/`status` show a
line from the remembered state (no request).

**Standards first, then improve.** Before designing a mechanism, research how others already
solve it — official docs, RFCs and standards, mature open-source projects, vendor docs,
papers and known open problems; never limit the search to a fixed list of names. Build on
and reuse what works (prefer a vetted library over our own code); innovating is welcome
when it improves on that base or solves problems others still have, and we can say why.
Cite sources in proposals and say when something is reasoned but unverified.

**Verify, then record.** Nothing is proposed, claimed or applied without verifying it
(official docs, code, tests); say "no verificado" when you can't. Every decision gets an ADR in
`docs/adr/` and every investigation a note with sources and access date in `docs/research/`,
in the same work as the change.

<!-- feature:public_ip -->
**Nothing stale stays.** Unused or obsolete code, assets, keys, docs and scripts are deleted
(git is the history). The only exception is ADRs: per the ADR standard (Nygard; MADR status
`superseded by ADR-NNNN`) a changed decision gets a NEW ADR and the old one only flips its
status to superseded — never edited otherwise, never deleted, numbers never reused. Research
notes stay only while an ADR cites them.

**Local only.** The app never sends or processes user data off the machine. Any outbound call
(other than the VPN connection itself) must be opt-in, documented in `/privacidad` (EN
`/en/privacy`) and listed in `docs/SECURITY.md`.

**Docs stay in sync.** Every change updates, in the same work, every surface it touches: CLI
`--help` and `docs/CLI.md`, README, `AGENTS.md`, the dashboard (`web/ui`),
the tray, the wizard, `configs/example.yaml`, `docs/` and the landing (`landing/`, ES+EN,
including the guide). The landing only advertises what already works.

**Generated docs — never edit by hand.** `docs/CLI.md`, `docs/CLI.en.md`, `docs/cli.json` (from the
cobra tree + `internal/i18n`) and `docs/CONFIG.md`, `docs/CONFIG.en.md` (from
`internal/config/schema.go` + descriptions in `internal/docgen/text.go`) are written by `make docs`
(`go generate ./cmd/kongtrol`). The landing guide's command reference reads `docs/cli.json`. Change
the source (help keys, flag texts, schema, `text.go`), then run `make docs`. A new config field needs
an ES+EN description in `internal/docgen/text.go`.

**Change impact check (required, non-blocking).** Before finishing any change, check
`docs/impact.yml`: for every feature whose code you touched, update all its surfaces or write
`no aplica: <motivo>` in the PR/commit description. Run `make docs` if CLI/config changed. CI only
warns; it never blocks for docs. Mark new user-facing paragraphs with `<!-- feature:<name> -->`
(Markdown) or `// feature:<name>` (TS/TSX/JS) and list them as `path#name` surfaces; a new
top-level package goes into a feature or into `internal` (tested). See
`docs/DOCS-TOOLING.md`.

**Build only what changed.** CI and deploys are scoped by path: a landing-only change builds
and deploys only the landing; a Go-only change never rebuilds the landing; `web/ui` builds only
when its sources change. `web/**` and `assets/**` are part of the Go binary (embedded), so they
do trigger the Go pipeline. Even when a resource is free or unlimited (CI minutes, API quotas,
tokens, network calls, polling, binary size), use it with judgment — optimal, never at the cost
of quality, correctness or coverage: cut waste, not checks.

<!-- feature:brand_identity -->
**Brand and icon standard (owner-approved, ADR-0134/0135/0138/0140).** Petroleum + jade roles live in
`assets/brand/palette.css`, shared by landing/dashboard/flyout and mirrored by CLI/wizard.
`source/logo-head.png` is the current full-color source (307 × 260): preserve its face,
arc and three nodes without tracing. The owner rejected both vector reconstructions.
Web marks remain transparent PNG; dark adds a restrained perimeter, never a flat jade
inversion. Only the wordmark and social lettering are vector geometry. Do not claim
that a PNG inside SVG is vector or that resampling recovers source detail.
`assets/brand/generate.go` generates logo/tray PNG, app ICO/PNG, installer artwork and
localized social JPEGs. Social cards use the existing network banner with large readable
copy (`source/social-es.svg`, `source/social-en.svg`), not another logo treatment.
The OG promise uses "Kongtrol", not "control", as one sentence across two lines.
Illustration grading preserves OKLCH lightness and smooth glows (ADR-0139);
do not replace highlights with thresholded RGB tints.
The exported network banner has straight, opaque corners and no white frame;
rounding belongs to the consuming CSS, not the artwork.
Only the app icon has a plate.
Favicons, native tray icons and plateless ICO frames use the same primary color logo,
never a thresholded mask. macOS uses a regular image, not `SetTemplateIcon`. State badges
keep a transparent gap and stay off the light face; never recolor the logo to indicate state.
The landing favicon alone uses the owner-approved original face crop, generated at
16/32/64px (ADR-0147); never apply that crop to native, tray or dashboard icons.
Browser chrome determines its displayed size. The landing header keeps the full
symbol beside Kongtrol and beta; the footer keeps its larger full mark.
Installer wizard side/header artwork uses the guardian at its original aspect ratio;
application and tray icons keep the primary head.
Supplied illustrations remain raster; Astro serves AVIF/WebP/PNG. The guardian
stays near its native 335px width and rests on the security terminal. See DESIGN.md for
platform geometry, sizes and semantic contrast.
A new surface reuses these assets; deviations need approval and an ADR.

<!-- feature:landing_astro -->
**Landing architecture (ADR-0136/0143).** Astro generates the ten static ES/EN pages;
React islands hydrate only interactive regions. Legal bodies and guide command tables
stay static. Cloudflare Workers remains assets-only. `scripts/finalize.mjs` preserves
`/en/` and hashes emitted inline scripts into built `_headers`; no script unsafe-inline.
Use Node 24+, `pnpm run build`, then SEO, strict i18n, palette and Playwright checks
(`pnpm run check` combines them). Lazy GSAP loops the guardian and download banner;
the attach demo loops its connection sequence. A lazy Three.js route field is
decorative. One localized icon beside "armed" in the bottom status bar stops these,
CSS motion and desktop Lenis (the compact status bar remains on phones);
reduced-motion and save-data keep static fallbacks. GSAP and WebGL suspend offscreen
and in hidden tabs. Decorative digits and shapes never represent visitor data.
The rule map fades gradually into the light security section. The guardian
rests on the security terminal and follows its sticky scroll on desktop. The home page
teases technical details; the guide has the full explanation and a return link.
The provider story is a static petroleum/jade input-to-hub diagram, not another
looping demo; it leads into the interactive rules map.
Provider labels and the native compatibility disclosure work without JavaScript
(ADR-0146).

<!-- feature:landing_navigation -->
The landing header contains the complete symbol, Kongtrol and beta, contextual
download, secondary GitHub and a destination-language link (ADR-0147);
it hides on downward scroll and returns on upward scroll or keyboard focus.
Every page shares the bottom Home/Guide/Privacy/Security/Terms links in the
original slim numbered tmux style, with its solid active window and clock.
Inicio has no section menu. Guide/legal pages retain their existing lateral
contents menu with only subtle visual polish. The footer has its original
Kongtrol and Legal link columns and a motion control; the bottom bar hides when
the footer appears, except while focused, and returns when scrolling up (ADR-0149).
GitHub stars are a build-time public metadata snapshot (`scripts/github-stars.ts`);
omit the number on failure. Never request it from a visitor's browser.

**Product model.** One product, GUI-first, CLI-complete. Everyone (devs included) uses the
app: installer, tray, dashboard to set up and connect. The CLI has full parity for
automation. No feature may exist only in the terminal (or only in the GUI).

**User guidance.** Non-technical users rely on Kongtrol: guide a lot, in short lines.
Every command states what it's doing and suggests the next step; every error adds one
"what to do" line (never a raw OS/Go error alone); every wait says what's expected from
the user. Avoid jargon (daemon, API, token) or explain it in a few words. The daemon sends
phase + i18n key/args; clients render.

**No admin terminal (target).** Kongtrol must work entirely without an elevated terminal: all
or nothing, never "some commands need admin". Target design: a privileged helper service
installed once (`kongtrol service install`) runs only a closed list of network operations;
user-session parts (tray, CLI, dashboard, keychain, GUI automation of corporate clients) stay
unprivileged because services can't reach the user desktop or keychain.

<!-- feature:windows_installer_shutdown -->
Windows setup closes the tray before asking the daemon to shut down. Its bundled
`down --all --remember` works even before a profile exists. The daemon reports
which VPNs to resume and cleans up its own connections before Setup copies files.

### Data flow: connect lifecycle

Clients (CLI, tray, dashboard) call the daemon's local API; the daemon runs
`internal/app/profile_service.go`:

```
ProfileService.Connect(name)
  → resolves credentials from OS keychain (config.GetCredential), preflight
  → adapter.Connect(ctx, AdapterConfig)          // blocks until tunnel up (privileged work via privops)
  → watchdog.MarkActive(name)                    // re-arms reconnect
  → dnsMgr.OnConnect(name, info.DNS)             // applies DNS guard if enabled
  → policy routes + kill switch state updated
```

```
ProfileService.Disconnect(name)
  → watchdog.MarkIntended(name)                  // suppresses reconnect; kill switch won't block
  → adapter.Disconnect(ctx)
  → dnsMgr.OnDisconnect(name)                    // restores DNS when last tunnel drops
```

### Key subsystems

| Package | Responsibility |
|---|---|
| `internal/vpn` | `VPNAdapter` interface, `Status` type, registry, `Set` (the daemon's live adapter set, ADR-0053) |
| `internal/config` | YAML schema (`Config`, `VPNConfig`), loader (env expansion, `~/` paths), keychain access |
| `internal/policy` | IP longest-prefix match + domain glob → VPN profile name |
| `internal/app` | `ProfileService` (connect/disconnect lifecycle), `KillSwitchService`, `AdapterSync` (profiles applied without a restart) |
| `internal/routing` | Route manager (writes via privops) and no-admin route listing per OS |
| `internal/security` | Kill switch, DNS guard, blocked destinations (via privops), leak tester, HMAC-signed audit log |
| `internal/privops` | Closed list of privileged operations: `Local` (elevated) or `Client` (to the helper); per-OS `sys_*.go` |
| `internal/privhelper` | Privileged helper service (named pipe / unix socket, caller auth, lease, audit) |
| `internal/daemonctl` | Shared daemon client + spawn logic used by CLI and tray; every token-carrying connection goes through `DialContext` (listener-owner check, `ForeignListenerError`, ADR-0062) |
| `internal/sockowner` | Who owns the server end of a loopback TCP connection, no admin: Windows `GetExtendedTcpTable` + process token SID, Linux `/proc/net/tcp` uid, macOS unknown (ADR-0062) |
| `internal/vpn/appattach` | Attach mode shared by provider adapters |
| `internal/vpndetect` | Per-OS detection of VPN client binaries (wizard, preflight, doctor); `FileVersion` (Win32 version API, never launches the binary) |
| `internal/filepicker` | The OS's own "Open file" dialog for the panel's "Elegir archivo" (`github.com/ncruces/zenity`, no cgo; one at a time; Windows z-order raise), ADR-0105; folder mode `PickFolder`, ADR-0112; the dialog stays topmost while open (re-asserted every 250 ms) and a second click while it is open brings it to the front before answering 409 `api.err.picker_busy`; closing the Add sheet aborts the request, which closes the dialog (ADR-0117; Windows posts WM_CLOSE, ADR-0120) |
| `internal/update` | Opt-in new version notice: GitHub Releases latest, ≤1 request/24 h, semver compare, never downloads (ADR-0034) |
| `internal/uninstall` | Uninstall plan per channel (install.manifest, Windows installer, package managers) and data purge with the exact keychain entries (ADR-0034) |
| `internal/doctor` | Diagnostics shared by `kongtrol doctor` and `GET /api/v1/doctor`: `Run(Options)` → translated checks, each with a "what to do" `Hint` and an optional `Fix` (only `helper_install`, offered by the GUI) |
| `internal/configexport` | `Write(w, cfg, lang, Style)`: the config as YAML that loads back unchanged (no secrets: passwords live in the keychain); `kongtrol export` and `GET /api/v1/config/export` |
| `internal/netstats` | No-admin per-interface traffic counters |
| `internal/monitor` | `Collector` (metrics snapshot), `Watchdog` (bounded auto-reconnect, ADR-0098), `DNSManager` (reference-counted DNS guard), `RecentConnections` (memory-only recent destinations, ADR-0054) |
| `internal/api` | Embedded HTTP server + REST handlers (tunnels, routes, policies, VPN profiles, groups, security toggles, settings, scheduler rules, audit) + WebSocket live feed; imports `web` package for `//go:embed` |
| `web/` | the dashboard `web/ui/` (see below), embedded by `web/ui_embed.go` and served at `/` |
| `assets/` | Shared petroleum/jade palette and supplied primary PNG; generated transparent color tray icons and favicon, platform icons (`assets/logo.ico`, `brand/app-icon-*.png`), installer PNGs and localized social JPEGs. Regenerate with `go run -tags brandgen assets/brand/generate.go` (ADR-0138/0139/0140). Native badges use `TrayMark`/`TrayICO`/`TrayPNG`; Windows resources still use `akavel/rsrc`, macOS uses `.icns`. |
| `landing/` | Astro static ES/EN pages with selective React islands and lazy brand motion, deployed by Cloudflare Workers Builds as static assets (`landing/wrangler.jsonc`, ADR-0022/0136/0143). |
| `cmd/kongtrol` | cobra CLI: `main.go` (commands + wiring) + `wizard.go` (`kongtrol init`) |
| `cmd/kongtrol-tray` | systray app; client of the shared daemon (spawns `kongtrol daemon` via `internal/daemonctl` if absent). Two exit items: "Salir y desconectar todo" (shutdown daemon + close tray) and "Cerrar ícono (las VPN siguen)" (close tray only). Left click on Windows opens the flyout (`flyout*.go`, `web/ui` `/tray`, ADR-0036); right click and other OSes keep the native menu. Native menu (ADR-0037): header → actions → version → exits; VPN lines are always "name · <state word>" (`tray_state.go`, never a raw status), connected ones checked and first, a DESIGN.md state dot per line; icon badge = aggregate state; per-OS icon code in `trayicon_<os>.go` |

### OS-specific files

Build tags control OS implementations — never use runtime `switch runtime.GOOS` for system-level operations:

- `internal/privops/sys_windows.go` / `sys_linux.go` / `sys_darwin.go` / `sys_unix.go` — all privileged per-OS work (routes, DNS, kill switch, WireGuard, OpenVPN, hosts)
- `internal/routing/windows.go` (route listing only) / `list_other.go`; `manager.go` is cross-OS via privops
- `internal/security/killswitch_priv.go` / `dnsguard_priv.go` are cross-OS via privops
- `internal/vpn/openvpn/process_windows.go` / `process_linux.go` / `process_darwin.go`
- `internal/vpn/wireguard/wg_windows.go` / `wg_unix.go` (+ `wg_priv.go` via privops)

### `//go:embed` constraints

Go embed paths are relative to the source file — no `../` allowed. Embed points:
- `web/ui_embed.go` embeds `ui/dist/`
- `assets/embed.go` embeds from `assets/brand/`
- Never commit duplicate brand files: web clients get logos from `assets/brand` (bundled by Vite from `@brand` or copied at build time).

### User-facing vocabulary

Use **VPN profile** for a named Kongtrol configuration; several profiles may
use the same provider. Show the provider and app or protocol when known, never
guess a provider from WireGuard or OpenVPN. A **rule** is the user's choice of
destinations and behavior; a **route** is an actual network route, including
those supplied by a VPN. Use the existing "Agregar regla de salida" action
consistently (ADR-0124/0125).

### Dashboard (`web/ui/`)

Vite + React + TS (pnpm, oxlint, Vitest), the only dashboard (ADR-0043 replaced the classic
`web/dashboard`). Built to `web/ui/dist`, embedded by `web/ui_embed.go`, served at `/` by
`internal/api/ui_assets.go`: build files as they are, a missing file → 404, any other non-`/api`
path → `index.html` (client routes); `/app/*` and the classic page names (`/studio.html`, …)
answer 308 to the same page at `/` (the `#k=` fragment survives). Page CSP has no
`'unsafe-inline'`: no inline script or style in `web/ui`. Only `dist/.gitkeep` is tracked, so `go build`
works without Node (shows a "not built" page); release builds always build the UI. `make ui-dev`
proxies `/api` to the daemon. External URLs only in `src/links.ts`.

Architecture (ADR-0038); `docs/dashboard-parity.md` is the closed record of the migration:
- Routes: `react-router` data router (`createBrowserRouter`, `basename` `/`, ADR-0041) in
  `src/App.tsx`, pages loaded with route `lazy` (Inicio eager); sections in `src/app/sections.ts`.
  `/tray` is the tray flyout (ADR-0036), outside the shell.
- A form with edits calls `useUnsavedChanges(dirty)` (`src/app/unsaved.ts`): the tab-close prompt
  and the shell's "Tienes cambios sin guardar" dialog (`useBlocker`) follow from it.
- Data only via `src/data` (TanStack Query, cache keyed by resource in `keys.ts` or a
  per-domain `src/data/<domain>.ts`); the one WebSocket (`live.ts`, `?events=1` envelopes) writes into the same cache,
  and a `changed` frame (any successful API change, ADR-0072) refetches the rest and the preferences.
  Pages never fetch on their own; changes use `useOptimisticMutation` (rollback + toast with the
  "what to do" line); errors render through `describeError` (on screen: kit `ErrorState`).
  Requests only through `http.get/post/put/delete` in `src/api/client.ts` (language header,
  auth, reachability, `ApiError`); data modules keep their endpoints next to their hooks.
- Auth only in `src/api/auth.ts` (no token handling anywhere else; 401 → "open from Kongtrol"): it trades
  `#k=` for the cookie + page token (kept in `sessionStorage`), gives `client.ts` the
  `X-Kongtrol-Session` header and `data/live.ts` a one-time WebSocket ticket (ADR-0062).
- Every "add" (profile, imported file, rule) opens the one shell-hosted "＋ Agregar" sheet
  (`src/components/add`, ADR-0055) through the deep link `?add=menu|vpn|file|rule[&via=&target=&app=]`
  (`src/app/addLink.ts` `useAddSheet`); never a page-local create form. New profiles offer
  "Guardar y activar" (primary: create, then connect) and "Guardar" (create only, like
  `kongtrol profile add`; ADR-0115); the sheet restarts itself only on `restart_required: true`;
  a native pick ("Elegir archivo", folder) is aborted when the sheet closes (`AbortSignal` →
  `http.post(…, { signal })`, read as cancelled); editing a connected profile saves with
  "Guardar y reconectar" (`PUT ?reconnect=true`). The sheet reads "Sitio, IP o programa" like
  `policy.ClassifyTargets` (shared table `internal/policy/testdata/classify_targets.json`).
- UI kit in `src/components/ui` (review at `/_kit`, dev builds only); shell in
  `src/components/layout`. Full-color marks use the shared PNG, with a restrained dark-theme perimeter; the favicon uses its 32px color derivative.
- No native `<select>`, `<datalist>` or date input: the kit's `Select`, `MultiSelect`
  (search + chips), `DateRangePicker` and `Tooltip` (every IconButton), built on React Aria
  Components (ADR-0068: behaviour and a11y from the library, look in `theme/kit-controls.css`;
  overlays portal to `<body>` or into the open kit `Dialog` via `UNSAFE_PortalProvider`;
  positions are CSSOM writes, allowed by the CSP; `lib/ariaStyleGuard.ts` keeps React Aria from
  injecting a `<style>` the CSP would block; `I18nProvider` follows the panel language; the
  build keeps only es-ES/en-US strings). Row actions are 36px icon squares with tooltips (only
  the state's own action carries weight). Tables switch to cards by their container's width
  (container queries), never by window width.
- Kit `Dialog`: fixed title + close, only `.k-dialog__content` scrolls, actions stay visible (a
  step's own `.k-dialog__actions` footer is sticky); the page behind never scrolls
  (`html:has(dialog[open])`, `scrollbar-gutter: stable`). A component imports its own CSS
  (`profiles/Bits.tsx` → `bits.css`, `profiles/TypePicker.tsx` → `picker.css`) so it looks the
  same in any page or sheet. Long live lists show 10 rows + "Ver 20 más" and hold new entries
  behind "N nuevas · Mostrar" (Recientes `recentView.ts`, audit log `activity/auditView.ts`,
  which asks `GET /api/v1/audit?before=` when the loaded rows run out). Header (DESIGN.md):
  the landing's brand (48 px primary mark, ADR-0119/0135), never styled as a link; version at the foot of the side menu.
- Header search (ADR-0119): Ctrl/Cmd+K opens a local React Aria palette of sections, add actions,
  profiles, rules and groups; Esc closes it. Dashboard status pills have words and color, no dot.
- Inicio and the tray flyout show known provider/type per VPN profile and search long lists locally.
  Their order is captured on entry/show: connected first, then existing `LastConnectedAt` history
  (including automatic reconnects), then name; connected profiles remain visible (ADR-0120).
- The native tray fixes its profile order at menu creation, connected then last connection
  when the daemon answers, otherwise by name. It shows known type/provider and links long
  lists to dashboard search; it never reassigns a menu slot while a user may click it (ADR-0121).
- A tunnel action stays pending until the live state ends it (`src/data/transition.ts`:
  connected / error / provider app waiting for the user / timeout with what to do), not just
  while the HTTP request runs; Inicio, Grupos and the tray flyout share that rule.
- Strings: `src/i18n/common.ts` (shared) + `src/i18n/pages/<page>.ts`, composed in
  `src/i18n/messages.ts`; ES+EN parity and no duplicate key across modules are tested.

### Config validation

`internal/config/schema.go` uses `go-playground/validator` tags. The `vpns` field has `validate:"required,min=1,dive"` — the `dive` tag is required for validator to recurse into `map[string]VPNConfig` values. Adding a new adapter type requires updating the `oneof` tag on `VPNConfig.Type`.

`config.Validate(cfg)` (in `internal/config/loader.go`) exposes the same struct-tag + semantic
validation `Load()` runs, for callers that mutate an already-loaded `*Config` in memory before
persisting it — used by the dashboard API's trial-then-commit pattern (build a modified copy,
`config.Validate(&trial)`, only write if it passes).

User-facing validation errors are `*config.ValidationError` (`internal/config/errors.go`): an
i18n key (`config.err.*`, with a `.fix` "what to do" line) + args; `Error()` stays English.
Clients render it via `config.LocalizeError`: CLI `localizeConfigErr`/`localizedErrText`
(`cmd/kongtrol/localize.go`), API `writeLocalizedError` (language from `X-Kongtrol-Lang`, then
`Accept-Language`; body adds `hint` + `error_key`). Provider, failover, policy, group and
scheduler checks use it, and so do the group/scheduler API errors (`api.err.*`); remaining
plain-English errors migrate the same way.

### Dashboard REST API + machine-local preferences

`internal/api/handlers_*.go` follow one repeated pattern for every dashboard CRUD endpoint (policies,
VPN profiles, groups, scheduler rules, settings): `s.loadRuntimeConfig()` → mutate a copy →
`config.Validate` → `s.saveRuntimeConfig()` (marshals YAML, hot-swaps the policy engine, calls
`onPolicyUpdate`). Security toggles (`POST /api/v1/security/killswitch|dnsguard`) additionally call
`s.onSecurityToggle`, which re-runs `applyKillSwitchState()`/`applyDNSGuardState()` in
`cmd/kongtrol/daemon_runtime.go` so the change takes effect immediately, not just on the next connect.

Profile rename (PUT with another `name`) moves every reference + keychain entries and is refused
while the tunnel is up; DELETE lists all references (`api.err.vpn_in_use`).
<!-- feature:profile_import -->
`POST /api/v1/vpns/import` and `kongtrol profile import` share `internal/profileimport`: a
`.conf`/`.ovpn` validated by the helper's own `privops` validators, refusals mapped to specific
`api.err.import_*` keys (hook, directive, script_security, file_ref, not_wireguard), stored 0600 in
`~/.kongtrol/configs/` (ADR-0042); the result carries `provider` (`profileimport.ProviderForContent`, Proton only) and the API adds a translated `hint` (ADR-0103).
`"check": true` (`profileimport.Request.Check`, ADR-0118) runs that same import and stops before writing: 200
`{"status":"checked","type","file","exists","included","missing":[],"needs_credentials",…}`, the same refusals; a taken
name is `exists` (not 409); never elevates; no config lock, no `changed` frame (`markRequest`), audited as
`config.profile.import_check`. The Add sheet's file step runs it on every file, certificate or folder change (loader,
newer check aborts older) and enables both save buttons only after it passed; CLI `kongtrol profile import --check`.
Files an `.ovpn` names (`ca ca.crt`…, ADR-0105) are inlined into the stored copy by
`profileimport.Resolve` (`Refs{Dir, Files}` → the helper's sanitizer): `Dir` is the picked file's
folder (only inside it, no links/junctions, regular files ≤ 256 KiB, `O_NOFOLLOW` + `os.SameFile`),
with opened directories anchored by `os.Root` and the Unix final component opened with `openat`
(ADR-0127), so a later ancestor replacement cannot redirect the read;
`Files` are added by hand (`"files":[{name,content_base64}]`, ≤ 8, matched by base name); what is
still missing is `api.err.import_missing_files` with `missing` (panel: "Agregar <name>"; CLI: extra
arguments, `kongtrol profile import <file> [certificates…]`). "Elegir archivo" in the Add sheet opens
the OS's own dialog through the daemon (`POST /api/v1/vpns/import/pick`, `internal/filepicker` =
`github.com/ncruces/zenity`, no cgo; `GET` says if available, else the browser's `multiple` input;
a `.zip`/`.tblk`/`.visc`/`.visz` pick answers `"container":true` and a `.png`/`.jpg`/`.jpeg` pick
`"qr":true`, starting those flows instead); on
Windows the dialog is raised in z-order because a background process cannot take the foreground. Drop
zones use `useDropZone` (depth counter). ADR-0112: a dropped `.ovpn` (no path; the panel sends
`file_name`) with missing files is matched to its identical original (`profileimport.Locator`: same
name, size, SHA-256; `SearchRoots()` = OpenVPN GUI config folders, Downloads/Desktop/Documents via the
OS, client folders on Linux/macOS; depth ≤ 3, 20 000 entries, 1 s, no links/junctions/network drives),
whose folder then acts as `Dir` (answer `found_in`); several complete copies whose referenced files are all identical (size + SHA-256) are not ambiguous: the first by `SearchRoots()` order is used (ADR-0116); `Refs.Disk` reads absolute and `../` references
too (`readOutside`: `CleanLocalPath`, real folders from the root, PEM key blocks only →
`api.err.import_ref_not_key`), never for the elevated read; "Elegir la carpeta donde están" =
`POST /api/v1/vpns/import/pick-folder` (`filepicker.PickFolder`) then `ref_dir`. Tests set
`importSearchRoots` so they never walk the real home folder. A file only root can read (`/etc/wireguard/wg0.conf`) is never read
through the helper: `config.CheckFileReadable` → `config.err.file_root_only` (profile save, preflight,
doctor), and the user copies it with one OS prompt — CLI/wizard `sudo`, dashboard `{"path","elevate":true}`
→ `pkexec` — to the hidden `kongtrol profile read-protected`, which releases it only after
`profileimport.ReadProtected` (absolute, .conf/.ovpn, no symlink, link count 1, size cap, helper validators, `.ovpn` needs `remote` + `client`/`tls-client`; every refusal is the generic `api.err.import_protected_path`, never a file detail) (ADR-0058, ADR-0063). Audit entries carry `signed`/`verified` (key stays in the daemon); the audit logger and
the scheduler are reconfigured live on every save (`applyAuditConfig`, `applySchedulerConfig`).
A new mutating route needs an audit action in `internal/api/audit_requests.go` (a test fails
otherwise): who / what / result, never the body (ADR-0064). The audit log keeps
`retention_days` (unset = 30) within `max_total_mb` (unset = 500), cleaned at start, per new file
and every midnight; inventory in `docs/SECURITY.md` "Audit log".

<!-- feature:profile_import -->
**Containers and QR (ADR-0150–0153).** `profile import` also accepts a provider `.zip`, a Tunnelblick
`.tblk`, a Viscosity `.visc` folder (`.visz` refused, `api.err.import_visz`) and a WireGuard QR
PNG/JPEG. One scanner per format (`internal/profileimport/zip.go`, `folder.go`, `open.go`) enumerates
candidates — ZIP: Store/Deflate only, canonical unrooted paths, no duplicate/case collisions, no
nested archives, ≤ 128 MiB / 65,536 entries / 32,768 candidates, path ≤ 1,024 bytes and 16
components; folders: OpenVPN forced for every candidate, ≤ 1,024 entries / depth 16, ≤ 64 `.tblk`
candidates with one nested level (installed `Contents/Resources` recognized), a `.visc` needs exactly
one root `config.conf`, and scripts, binaries, `Info.plist` and Viscosity preferences are inert —
their presence only raises the package-level `note` (never executed, never stored). A browser folder
upload (multipart) is capped at 20 MiB counting every byte of the request, tightened to 4 MiB once
`package_name` says `.visc`; other content types on the container route are 415. Selection
(1–100 profiles, ≤ 16 MiB actually read) runs through the ONE validator, `profileimport.Import` —
container code never implements protocol rules; nothing is extracted to disk. Sessions live in
`internal/api/handlers_vpn_container.go`: memory only, 128-bit `crypto/rand` ID bound to the
authenticated client, 10 min TTL (its own timer drops an idle session, with no request needed), at
most 2 sessions and 1 operation at a time (translated busy
answer), a new upload replaces the same client's session, discarded on cancel/daemon stop and on a
save that stored something (a refused save keeps it for a corrected retry; another client's
session answers `api.err.import_session_expired` without being deleted); IDs and
bytes are never logged or audited. The save validates everything first: any failed row (or a taken
name without `overwrite`) blocks the whole save, a row that passed but was not stored carries
`api.err.import_batch_blocked` (ok means stored), nothing is written and the API answers 400 when
nothing was stored — it then reports per item; only a disk failure while writing can leave earlier
items stored (the commit is NOT atomic). The save is audited as `config.profile.import` and emits
one `changed` frame; checks emit none. Same-named candidates are told apart by their folder
(`udp/server.conf` → `udp-server`), then `-2`, `-3`. QR (`handlers_vpn_qr.go`,
`profileimport/qr.go`, `makiuchi-d/gozxing`): PNG/JPEG only, ≤ 10 MiB / 20,000,000 px / 16,384 px
side, decoded text ≤ 16 KiB, one decode at a time (409 `api.err.import_qr_busy`); a missing or
unreadable image is `api.err.import_qr_unreadable` (400) and a wrong extension
`api.err.import_qr_format` (400); zero / no-valid-WireGuard / several-distinct-valid payloads are
separate refusals (`import_qr_none|invalid|multiple` — never picks one); more than 40 finder-like
patterns is `import_qr_too_many` (400), counted with gozxing's own row test before any search:
the decoder cannot be interrupted and both of its finders weigh every group of three patterns,
so 324 of them held a core for half a minute from a 3.5 KB PNG (measured; in the research
note); `"check": true` is audited
as `config.profile.import_qr_check` and never writes. The camera decodes in the
browser (`zxing-wasm`, reader WASM served same-origin at `/assets/zxing_reader.wasm` with
`application/wasm` via `locateFile`; the library's jsDelivr default is forbidden) and only the
decoded text reaches the loopback API; frames never leave the browser. This is the only CSP
exception: `script-src 'self' 'wasm-unsafe-eval'` — never `unsafe-eval` or `unsafe-inline`. CLI:
`--list` (rows `path\tname\ttype\tsize` + the next step; `--json` answers the candidates),
`--search` (a search that leaves one candidate takes it; none is its own refusal),
repeatable `--select` (a relative path or a candidate id; one candidate implicit, several
explicit — with several and none the command lists up to 20 rows and says how to choose —
`--name` only with one), `--check`, `--create`, `--overwrite`; `--camera` opens the Add sheet at
`?add=file&source=qr-camera` (no native camera stack; scripts use image files).
<!-- feature:policies -->
Policy create/delete and profile create live in `internal/configedit` (`AddPolicy`, `RemovePolicy`,
`AddVPNProfile`/`SaveVPNProfile`, `Save` = Validate + policy engine + atomic write), shared by the
API handlers and the CLI with no daemon (`kongtrol policy add|remove`, `kongtrol profile add`,
`profile import --create`); with a daemon the CLI calls the same endpoints. `policy.ClassifyTargets`
is the "＋ Agregar" input classifier (URL → host, `*.host` unless `--no-subdomains`, IP/CIDR,
`app:`); web/ui mirrors it. `kongtrol profile detect` = `GET /api/v1/vpns/detect` (vpndetect).
The Add sheet exposes the profile's `on_tunnel_down` on both creation paths, default unchanged.
Rule suggestions (Claude, ChatGPT/OpenAI and Oracle/Java)
append editable destinations in rule creation and editing. After creating a profile, "Agregar
regla de salida" opens that same form for it; Back returns to the saved profile and keeps the
draft. Suggestions never promise full coverage and materialize selected subdomains before
switching off automatic expansion (ADR-0122, ADR-0126).
The header bell opens Activity's in-memory events; important event toasts stay until dismissed
or a known recovery resolves them, and historical connect actions follow current tunnel state.

<!-- feature:rule_move -->
Moving rules (ADR-0104): `configedit.MovePolicies` points every rule of one profile at another in one
validated save, behind `POST /api/v1/policies/move {"from","to"}` and `kongtrol policy move <from> <to>`.
`GET /api/v1/vpns` carries `provider` (`app.DirectProfileProvider`). After a provider-app profile is
saved, the Add sheet's Done step (`web/ui/src/components/add/MoveRules.tsx`) finds that provider's
direct profiles with rules itself (no link parameter: the tray cannot pass one) and offers one card
each; `kongtrol profile add <provider>` asks the same on a terminal (`app.RuleMoveCandidates`, never
answered by `--yes`) or prints the `policy move` line.

<!-- feature:profile_live -->
VPN profile CRUD (and `POST /api/v1/policies/reload` after a hand edit) applies live (ADR-0053):
the daemon's adapters are a `vpn.Set` (copy-on-write map behind `atomic.Pointer`; readers never
lock, never index a raw map) and `app.AdapterSync.Sync(cfg)` runs after every save
(`commitRuntimeConfig` → `configedit.Save`): new profiles get an adapter (`app.NewProfileAdapter`),
removed ones are dropped (`Watchdog.Forget`), an edited one gets a new adapter only when its
adapter seed changed **and** it is disconnected. A busy profile is never replaced, renamed or
deleted (409 `api.err.vpn_rename_busy` / `vpn_delete_busy`); editing a connected one answers
`reconnect_required: true` and is applied by `Resync()` after its next disconnect.
`PUT /api/v1/vpns/{name}?reconnect=true` reconnects only that tunnel (`restartProfilesInPlace`);
never reconnect without the client asking. `kongtrol reload` asks per changed connected profile.
Responses carry `restart_required` (true only in setup mode or when an adapter cannot be built);
`POST /api/v1/restart` / `kongtrol restart` stay. `GET /api/v1/vpns/detect` and `profile detect`
add `active`/`interface` from `appattach.ActiveTunnel` (provider matchers registered with
`appattach.RegisterMatcher`; others `null`).

<!-- feature:recent_connections -->
Recent destinations (ADR-0054): `monitor.RecentConnections` reads the OS TCP table every 15 s
(`tcpConnections`, shared with PolicyWatch; macOS `supported:false`), memory only (500 entries,
1 h, emptied when off and on shutdown; never on disk, in logs or the audit log), host only from
`PolicyResolver.HostOf` (no reverse DNS). `GET /api/v1/connections/recent`, `kongtrol traffic
recent`, setting `monitor.recent_connections.enabled` (default on; `config recent-connections`,
settings API `recent_connections_enabled`). Panel and CLI read it the same way (ADR-0106): 10 rows +
"Ver 20 más", search + "Salió por" filters (`kongtrol traffic recent --search/--via`), live updates
held behind "N nuevas · Mostrar" (`web/ui/src/components/traffic/recentView.ts`).

Settings that are genuinely local to one machine — not the shared `kongtrol.yaml` — live in
`~/.kongtrol/preferences.json` instead (`cmd/kongtrol/preferences.go`): CLI display language,
favorites, default group, and the dashboard's own bind/port override
(`kongtrol config dashboard set-port/set-bind`, applied by `config.ApplyDashboardPreferences`
in both the CLI and the tray). This is intentionally **not** editable from the dashboard itself —
changing the port from the page serving that request would cut the connection mid-response.

### Credential rule

`AdapterConfig.Password` must be zeroed immediately after `Connect()` returns. Passwords are fetched from the OS keychain (`config.GetCredential`) immediately before calling `Connect()` — never stored in config structs at rest.

<!-- feature:watchdog -->
### Watchdog internals

`monitor.Watchdog` polls adapter `Status()` every 5 seconds per profile goroutine. Call `MarkIntended(name)` **before** `Disconnect()` to suppress reconnect. Call `MarkActive(name)` **after** a successful `Connect()` to re-arm it. Bounded (ADR-0098): `monitor.DefaultRetryDelays` = 3 attempts per outage (2 s, 30 s, 2 min), then `reconnect_gave_up` once (notice `watchdog.event.gave_up*` with `can_connect`: "Reintentar" in panel/tray, `kongtrol up` in the CLI; the `_blocking`/`_blocking_full` variants say how to get traffic back while the kill switch keeps its block) and no more attempts until `NetworkFingerprint` changes or `WokeFromSleep` (then one silent round). A connected status ends the outage (a later drop gets a full round and a new notice). `SetWaitForUser` classifies errors only the user can fix (another VPN carries all traffic, ADR-0099): not an attempt, one `reconnect_blocked` notice, same re-arm signals. `MarkActiveAfterFailedConnect` counts a failed restore connect as attempt 1.

- It only reconnects profiles that were brought up (`MarkActive`). **No implicit failover** (ADR-0018): profiles reach different networks and are never linked by name, type or `priority`. The only other profiles it may connect are those the user declared on the dropped profile, `vpns.<name>.failover: [backup, …]` (validated: exist, not itself, once, no cycles), tried in order once per outage; a backup that takes over pauses retries of the original until the user connects it again.
- No declared backup (or none worked): retry the same profile within the bounded policy above and notify once per outage — `monitor.Event` kind `tunnel_watchdog`, keys `watchdog.event.*` (tray, dashboard toasts and Actividad, live view render them). `monitor.Event.Offer` adds one action button (`enable_killswitch`, `release_block`, `add_provider`; ADR-0102): panel `src/data/offers.ts` + `OfferActions`, flyout `src/tray/TrayOffer.tsx` (closed `open-add-<type>` messages), native menu `tray_offer.go`, live view `offerHintCLI`; strings in `internal/i18n/killswitch_offer.go`. Health-check failures only notify.
- `MarkIntended` cancels the watchdog's in-flight reconnect/failover for that profile; `ProfileService.Disconnect` also cancels and waits for any running `Connect` of the profile (`trackConnect`/`cancelConnects`), so `down` reports a final status and no provider app opens afterwards.
- WireGuard liveness (ADR-0030): an existing interface is not "connected". The adapter reads `privops.WGStats` every 10s and `healthTracker` decides `vpn.TunnelHealth` (`ok` / `idle` / `no_response` / `unknown`, `vpn.HealthReporter`, `TunnelMetrics.Health` json `health`). `no_response` (handshake older than 200 s with PersistentKeepalive, or tx growing with rx flat for 15 s, or never handshaked but sent something; 30 s grace after connect) makes `Status()` return `StatusError`, so watchdog reconnect/failover, kill switch and `on_tunnel_down` treat it like a drop; the reconnect replaces the tunnel (`wgUp` restart). An unused tunnel without keepalive is `idle`, never flagged. Stats unreadable (helper missing/outdated) → `unknown` + `ReasonKey`, status stays connected. The watchdog emits `no_response` once per outage and `responding` when the handshake is fresh again (`watchdog.event.*`); clients render health with `health.*` keys.
- `priority` is only the policy-engine tie-break (`policy.New`): higher number first for domain/app rules and equal-length IP prefixes; unset (0) = position (earlier first), on the same scale as explicit numbers. Range 0–1000 (`config.MaxPriority`, `config.err.profile_priority`). Visible (ADR-0108) <!-- feature:profile_priority -->: Reglas shows "Prioridad N" / "por posición" only on rows in an overlap the order settles, and each overlap says who decided (priority, position, or one of each) with "Cambiar prioridad" → `/profiles?edit=<name>&focus=priority`; the profile editor has its own "Orden de sus reglas" field (new profiles 10); `kongtrol profile priority <name> [N|none]`, `kongtrol profile list`, ORDER column in `kongtrol policy list` (`--json` `priority`).

### DNS manager internals

`monitor.DNSManager` is reference-counted across simultaneous tunnels. `OnConnect` merges + deduplicates DNS servers from all active profiles and applies the guard. `OnDisconnect` re-applies with the remaining set, or restores original DNS when the last profile disconnects. A tunnel that drops on its own (watchdog `reconnect_attempt` / `manual_reconnect_required`) calls `Release(profile)` unless `KillSwitchService.HoldsAllTraffic` (full tunnel held by the kill switch); the reconnect re-applies it (ADR-0058). On Linux with systemd-resolved the helper sets DNS per tunnel link (`resolvectl dns`/`domain ~.`, undone with `revert`, dropped by resolved with the link) instead of rewriting `/etc/resolv.conf`. Always call `ForceRestore()` on the daemon's SIGTERM/panic path (`daemon_cmd.go`); `up` is only a client of the daemon.

<!-- feature:openvpn -->
### OpenVPN adapter internals

- Binary resolution (`FindBinary` in `internal/vpn/openvpn/binary*.go`): profile `binary_path` (must exist) → `PATH` → Windows registry `HKLM\SOFTWARE\OpenVPN\exe_path` / `%ProgramFiles%\OpenVPN\bin\openvpn.exe`; on Unix `/usr/sbin`, `/usr/local/sbin`, `/opt/homebrew/sbin`.
- openvpn runs with `--cd <config dir>`, so relative `ca`/`cert`/`key`/`tls-crypt` paths inside the `.ovpn` resolve like OpenVPN GUI. Self-contained configs need no `auth.cert`/`auth.key`.
- Server-pushed routes are always accepted; Kongtrol adds policy routes on top (see Policy routing) and skips a destination the server already routes on the tunnel interface.
- `binary_path` reaches the adapter via `AdapterConfig.Extra`. `TunnelInfo` reports `InterfaceName` and pushed DNS.
- Latency comes only from the daemon health probe (`healthCheckProfile`: TCP to `host`/`RemoteIP`, else the tunnel DNS). OpenVPN reports no `RemoteIP`, so without `host` and pushed DNS there is no reading; Tráfico shows a loader for 45 s of samples, then "Sin medición para esta VPN" with why, never an endless spinner (ADR-0114).
- Runs via the privileged helper when not elevated (`privops.OpenVPNStart`); Kongtrol answers the management password prompt; interface/DNS come from the helper log tail, falling back to an IP match.
- An openvpn that exits on its own (killed, crashed) is reaped on the next `Connect`/`Disconnect` (`reapExitedLocked`: management connection closed, helper session stopped), so the watchdog can reconnect instead of getting "already connected".

<!-- feature:helper -->
### Privileged helper internals

- All privileged ops go through `privops.Default()` (`Local` when elevated, `Client` to the helper otherwise; `ErrHelperNotInstalled` → `GuidanceKey`). Installed once with `kongtrol service install`.
- Linux `wg-quick` receives a 0600 per-invocation copy under a root-owned
  `/etc/wireguard/.kongtrol-*` directory, removed after the command; the authoritative
  helper copy remains in `/run`. This respects Ubuntu's AppArmor profile without
  changing it. An abrupt helper termination can leave the root-only staging copy.
  Linux iptables/ip6tables run their validated resolved binary with the correct
  multicall argv[0] (ADR-0133).
- GUI install (always one OS permission prompt, never silent elevation): tray item "Instalar ayudante (una vez)" ("Actualizar ayudante (una vez)" when `helper/status` says `outdated`) on every OS, also in the first-run menu; after success the tray notifies "Ayudante listo" and hides the item at once; with no daemon answering the tray pings the helper itself, and tells the user once (`tray.helper_first_run`). The dashboard's Diagnóstico card offers "Reparar" for checks with `fix: helper_install`; both use `POST /api/v1/helper/install`.
- Direct WireGuard on Linux supports opt-in `app_route_mode`: `prefer_destinations` or `all`. The helper leases executable routes, keeps peer defaults in a private copy, and uses `Table = off`. Keep app-only rules separate from destination policies. See ADR-0114.
- The protocol is versioned (`privops.ProtocolVersion`; bump it on any wire change). With the network helper task selected, Windows Setup runs `service install --if-needed` on upgrades before resuming tunnels. A compatible helper needs no elevation. A missing, unhealthy or incompatible helper takes the existing installation path. The per-process lease (renew 5s, expire 20s) undoes OpenVPN, DNS, hosts, blocked destinations and the kill switch on expiry. Ordinary WireGuard and its route lifecycle stay independent of leases. Opt-in executable egress is leased.
- `block.set` (`SetBlockedDestinations`) replaces the whole set of blocked outbound prefixes: Windows Firewall BLOCK rules `KongtrolBlock`, Linux `KONGTROL_BLOCK` iptables/ip6tables chains (REJECT), macOS pf anchor `com.kongtrol` table. Only block rules: in Windows Defender Firewall a block rule always beats an allow rule, so "block all + allow exceptions" cannot work — a full-tunnel block is sent as the complement of its exceptions. An older helper answers "unknown operation" → `ErrHelperOutdated`.
- `wg.stats` (`WGStats`, protocol 4) is read-only: `wg show <iface> dump` for a tunnel the helper manages, or the caller's own profile tunnel (same checks as `wg.remove`, nothing adopted). Only peer public key, latest handshake, rx/tx and keepalive leave the helper (`ParseWGDump` drops private/preshared keys; a failure never echoes the output). Successful read-only ops are not audited (polled every 10s); failures are.
- The helper only runs root/admin-owned binaries; Homebrew binaries are refused (user-swappable dylibs), so macOS OpenVPN via the helper needs a bundled signed openvpn (pending).

<!-- feature:killswitch feature:policies feature:routes -->
### Policy routing, kill switch, on_tunnel_down

- Domain matching is case-insensitive and accepts Unicode names via IDNA.
  The optional root dot is preserved when the resolver makes a DNS lookup.
  A `*.` pattern matches one label. Route discovery probes common hostnames.
  Add exact hostnames that the policy must route.
- Program rules (`match.apps`, `app:<exe>`) route only through a direct WireGuard profile on Linux with `app_route_mode` (ADR-0111); elsewhere they are matched only by resolve / `policies/test` / explain (PolicyResolver, KillSwitchService and PolicyWatch use domains/IPs). Every surface labels the rest honestly (ADR-0113; panel `useAppRoutedProfiles`, CLI `appRouted`): Add sheet Done step and preview, Reglas chip tag "aún no se aplica" + tooltip, Tráfico lookup, `policy add|list|show|test` (`cli.policy.apps_not_applied`), config docs, landing demo. Never claim a program goes through a VPN unless its profile routes programs.

Rules inherit `vpns.<name>.on_tunnel_down` (default `allow`) unless they explicitly select `allow`, `block` or `connect` (ADR-0084). `allow` leaves the system's existing routes available. `block` and `connect` keep the winning rule's known destinations blocked while the VPN is off, including after an individual disconnect.
- Rules with `disabled: true` remain editable and do not affect routing, DNS, blocking or demand connections. The dashboard saves new rules paused. CLI parity uses `policy add --paused` and `policy state <name> on|off`. Existing rules without the key are active.
- `monitor.PolicyResolver` resolves policy domains (tunnel up or not), installs OS routes for every adapter type through the tunnel interface (WireGuard also gets AllowedIPs), follows tunnels via `TunnelProbe` (attach mode, reconnects) and removes routes when the tunnel goes down. Its cached destination order is longest prefix, profile priority, then rule order. Resolved IPs expire after 6h unseen.
- `app.KillSwitchService` owns the blocked set. The independent kill switch protects a tunnel after an unexpected drop (`ProfileService` reports intent via `OnIntent`). A user disconnect is never a drop: after `OnIntent(name, true)` a "connected" reading re-arms the tunnel only once it was seen down and up again, so an `Apply` during `adapter.Disconnect` or a status read taken before the intent cannot turn it into one (#46, ADR-0097). A split-tunnel drop blocks captured routes and policy destinations, exempting directly connected subnets. A full-tunnel drop blocks everything except VPN endpoints and reserved ranges. `allow_lan` / legacy `mode: loose` also exempts the LAN (ADR-0063). Rule protection adds the winning `block` and `connect` destinations, including before an individual disconnect removes routes. For domains this covers only IPs resolved so far. The daemon releases its firewall rules on shutdown. States `off`/`armed`/`active` (`security.KillSwitchStatus`) describe the independent kill switch. `SetOnBlock` emits one notice per unexpected outage (ADR-0058); every block notice carries `Offer: release_block` ("Recuperar internet" = a user disconnect of that profile). Kill switch off: the first unexpected drop (`reconnect_attempt`, `ProtectsProfile` false) emits `killswitch.event.offer` with `Offer: enable_killswitch` once ever (`killswitch_offered` in preferences.json, written when asked; `cmd/kongtrol/daemon_killswitch_offer.go`, ADR-0102). A dropped full tunnel is never blocked while another VPN carries all traffic (a connected Kongtrol full tunnel, or a Proton/Nord/Surfshark app tunnel via `SetExternalTunnels`): the drop counts as a switch, `SetOnSuperseded` emits `killswitch.event.superseded` once. `ProfileService.CheckFullTunnelConflict` refuses a full-tunnel connect while another full tunnel is up (`app.ErrFullTunnelConflict`, `api.err.connect_full_conflict[_app]`; `POST .../connect` answers 409 with the hint before 202) (ADR-0099). The same check, split tunnel or not, refuses a direct profile made from a Proton account file (`app.DirectProfileProvider`, detected by `profileimport.ProviderForContent`) while the Proton app tunnel is up (`api.err.connect_proton_app`) and a direct profile whose WireGuard address a connected one already uses (`api.err.connect_same_address`); when the Proton app connects while such a profile is up, the daemon disconnects it as a system action (kept in `wanted.json`) with one `watchdog.event.proton_handover[_add]` notice (ADR-0103).
- `monitor.PolicyWatch` samples TCP sockets every 15 seconds on Windows and Linux. It may miss rejected or brief attempts, and macOS uses manual connection. An automatic connect gets three attempts per profile with waits of 3 and 6 minutes after failure, only when traffic is detected. A successful connection rearms it. On Windows, a detected active Proton VPN defers automatic direct WireGuard starts without consuming attempts. The firewall handles blocking independently. `GET /api/v1/events?after=<seq>` supplies events to the tray, dashboard and live view.

<!-- feature:default_egress -->
One direct WireGuard profile on Windows or Linux may opt into `default_egress` (ADR-0090). The profile
editor and `kongtrol routes check-default|default-egress` share a local compatibility check.
Linux uses the native `wg-quick` table. Windows uses two /1 routes per family in the helper's
private copy so provider firewall rules do not block more-specific routes through other interfaces.
The helper checks for conflicts before startup and preserves the tunnel's AllowedIPs until teardown.
The setting applies when Kongtrol next starts the tunnel.

<!-- feature:vpn_routes -->
Routes a VPN brings by itself (ADR-0107) are read-only: `app.OwnRoutes` (shared by
`GET /api/v1/vpns/routes` and `kongtrol routes vpn [perfil]`) lists per profile the `.ovpn` `route`/`route-ipv6`/
`redirect-gateway` lines (`openvpn.ConfigRoutes`; `net_gateway` routes skipped), server-pushed routes while
connected (`RouteReporter`, origin `server`), WireGuard AllowedIPs (`wireguard.ConfigAllowedIPs`; `rules_only`
without `default_egress`, because `ProfileService.policyAllowedIPs` replaces them) and provider apps only as
"la app decide". Who wins against an active IP rule through another profile is the OS's longest prefix match:
the longer prefix wins, equal prefixes are `system` (metric, not controlled by Kongtrol), /0 and /1 never
conflict (PolicyResolver never installs them). `priority` never takes part. The Reglas page shows them under
the rules table as "Rutas propias de cada perfil", with the known provider and app or protocol;
its one action opens the "＋ Agregar" rule sheet (`?add=rule&target=`).

### Public IP lookup (opt-in)

- `security.LeakTester` (`internal/security/leaktest.go`) is the only code that asks an external service for the public IP. Off by default: `Config.PublicIPCheckEnabled()` = `security.public_ip_check.enabled` or the legacy `security.leak_detection.enabled` (its old `interval`/`action` keys are gone, ADR-0042). The kill switch and DNS guard never enable or need it. Leak check: the public IP must equal `integrity_check.expected_ips` of a **connected** profile (`LeakTesterOptions.Active`); a leak only notifies (alert + audit), never blocks.
- Never periodic: `Trigger()` after a successful connect/disconnect (`cmd/kongtrol/daemon_runtime.go`; ≥30s apart, coalesced, 3s settle) and `CheckNow()` on demand (`kongtrol ip`, `POST /api/v1/security/publicip/check`, dashboard "Revisar", tray line). Disabled → no request, `LastResult()` nil, clients show "—" + `cli.public_ip.enable_hint`.
- Endpoints: `security.public_ip_check.endpoints` (https only, `config.ValidatePublicIPEndpoint`), default `https://api.ipify.org`; 5s timeout, body ≤64 bytes, must parse as an IP. Toggle: `POST /api/v1/security/publicip`, `kongtrol config public-ip on|off`, wizard, dashboard Security page. Enabling shows `cli.public_ip.notice` ("Usa un servicio externo (<host>) que ve tu IP pública").

### Provider attach mode internals

- Mullvad, PIA, ExpressVPN, Windscribe and CyberGhost use the shared desktop adapter in `internal/vpn/appattach`. A named interface or an explicit `interface:` is required for Kongtrol routing. ExpressVPN on Windows and CyberGhost use manual attach. CLI location and platform details are in [the provider configuration guide](docs/CONFIGURATION.md#additional-provider-apps).
- `internal/vpn/appattach`: shared by `forticlient`, `protonvpn`, `nordvpn`, `surfshark`. Each adapter embeds an `appattach.Session` and builds an `appattach.Provider` per call: `App` (launch locations), `Matcher` (interface name/description globs, `Exclude`, `RequireIPv4`, macOS `Services` for `scutil --nc list`), `Location`, optional `AutoConnect` / `Disconnect` funcs (nil = none on this OS).
- `Session.Connect`: (1) interface already up → `PhaseAttached`; (2) `auto_connect` + `AutoConnect` → wait `AutoWait` → `PhaseAuto`; any failure falls through; (3) launch app → `PhaseWaitingUser` (Status `connecting`, `Reason` = short automation error) → wait `wait_timeout` (default 5m) → `PhaseUser`, or `vpn.ErrUserActionTimeout`. No lock is held while waiting.
- `Session.Disconnect`: `Disconnect` func then wait for the drop; otherwise launch app, `PhaseWaitingDisconnect`, return `vpn.ErrManualDisconnect` (Status stays `connected` until the interface drops). `ProfileService` runs DNS / kill-switch cleanup in the background once it drops; the API answers 202 `{"status":"waiting_user"}`; `daemonctl.Client.Disconnect` maps that back to `ErrManualDisconnect`; `kongtrol down` polls and shows the message.
- `Session.Status`: interface detection on every call; an external tunnel becomes `PhaseAttached`; an unrequested drop becomes `PhaseDropped` when `Capabilities().ManualReconnect` (no automatic path, or `auto_connect: false`). The watchdog then emits `manual_reconnect_required` once per drop instead of reconnecting; the daemon turns it into the notice `watchdog.event.manual_reconnect` (tray, both dashboards, live view).
- User-facing state: `vpn.AttachState` (`AttachReporter`) → `monitor.TunnelMetrics.Attach` (`json:"attach"`) in `/api/v1/tunnels` and the WebSocket snapshot. Clients render `AttachState.MessageKey()` with `internal/i18n` (`attach.*`) in their own language; the dashboard mirrors it in `attachKey()` (`web/ui/src/components/home/model.ts`). Never pre-render these strings in the daemon.
- Config: standard fields `auto_connect` (*bool, default true), `country`, `city`, `server` (exact), `interface`, `wait_timeout`, `app_path`; nordvpn-only `group`. `VPNConfig.AdapterExtra()` is the single mapping to `AdapterConfig.Extra`; `validateProvider` (`internal/config/semantics.go`) rejects location fields on providers that cannot select (surfshark, forticlient).
- FortiClient versions (ADR-0020, matrix in `docs/forticlient-support.md` — update it with every change): `DetectInstall` (folder from `app_path` / registry `INSTALLDIR`, `FortiClient.exe` ProductVersion via the Win32 version API, `FortiVPN.exe` presence) → `SelectPlan` (pure, one test case per matrix row): `FortiVPN.exe` → `fortivpn-cli` (`--cli --connect --tunnel` + native auth dialog, contributor-reported); 6.x or unknown → `gui-6.4` (verified on 6.4.10 only); other versions → `attach` (no automation). Never click a layout nobody measured; never pass credentials on a command line (`FortiSSLVPNclient.exe -u user:pass` is rejected for that). `kongtrol doctor` shows version · strategy · status.
- FortiClient GUI automation (`internal/vpn/forticlient/script.go` generates, `gui_windows.go` runs): the script text holds no user data — FortiClient path, tunnel, username and password go on stdin as base64 lines (a typographic quote also ends a PowerShell single-quoted string); booleans render as `$true`/`$false`; written as UTF-8 **with BOM** (Windows PowerShell 5.1 reads a BOM-less script in the ANSI code page, which broke parsing and mangled non-ASCII text); golden files in `testdata/` (`go test ./internal/vpn/forticlient -run Golden -update` after a reviewed change) and the Windows PowerShell parser test (fails, not skips, in CI); its failure becomes one line (`scriptErrorLine`: the script's `ERROR:` line or PowerShell's message + script line, never the source excerpt); cancelling the connect kills the script and clears the clipboard.
- Interface names: FortiClient, NordVPN (NordLynx, TAP-NordVPN) and Proton (TAP-ProtonVPN, Linux proton0/pvpn*) are documented or known; Surfshark ("Surfshark DCO adapter" per its docs, Linux `surfshark*`) and the macOS Network Extension services are best effort, so `interface:` overrides them.
- Proton file vs Proton app (ADR-0103): a `wireguard`/`openvpn` profile made from a Proton account file is recognised at run time from the file (no config field; Proton comment keys + 10.x.0.2/10.x.0.1, or a `*.protonvpn.net` host); import surfaces show `profile.import.proton_hint`. A split `no_response`/failed reconnect next to the Proton app gets `watchdog.event.proton_blocks_other` once (Proton advanced kill switch, not verified).

<!-- feature:i18n -->
<!-- feature:tray_flyout -->
### Tray flyout (ADR-0036, ADR-0056, ADR-0069, ADR-0072, ADR-0074)

- Left click on the tray icon (Windows, WebView2 Runtime present) opens a frameless topmost
  window next to the icon showing `web/ui` `/tray`; right click, macOS, Linux and a missing
  runtime keep the native menu. Portable rules in `cmd/kongtrol-tray/flyout.go` (tested), the
  window in `flyout_windows.go` (`github.com/jchv/go-webview2/pkg/edge`, pure Go: the tray
  still builds with `CGO_ENABLED=0`).
- Only `http://<loopback>:<port>/tray` loads (`flyoutURL`); requests outside the daemon's
  origin get 403; an injected script pins the page and exposes `window.kongtrolTray.post` with
  a per-launch nonce. Page → tray messages are the closed list in `flyoutMessages`
  (`ready`, `close`, `open-dashboard`, `open-add`, `open-add-<provider>` (ADR-0102), `quit-tray`, `quit-all`, `reauth`;
  `web/ui/src/tray/bridge.ts` mirrors it); add one in both places and in the tests.
- The page uses the same API and cookie as the dashboard; window-only controls ("Salir",
  Escape) appear only when the bridge exists, so `/tray` also works in a browser tab.
- ADR-0056: the WebView2 controller's `IsVisible` follows the window on every show/hide
  (a window created hidden never paints otherwise: the empty flyout of #40). `ready` means
  "on screen" (`announceReady`: visible + one painted frame), sent after load and after every
  `kongtrol:shown`; a show without it in 3 s (`flyoutWatch`) closes the flyout, opens the
  native menu, logs the cause in `tray.log`, and keeps the left click on the native menu
  until the tray restarts.
- ADR-0069: rows list connected profiles first (order taken on each show, never mid-toggle);
  a blocking kill switch shows a caution notice on top; with no VPN the one primary is
  "Agregar VPN" (message `open-add` → panel `/?add=vpn`); failed connects show the panel's
  "what to do" line (`ERROR_KEYS`), never the raw error.
- ADR-0072: the page asks for WebSocket events; a `changed` frame refetches it and re-reads the
  preferences (also on every `kongtrol:shown`). After a daemon restart its session is gone (401):
  it hides the rows, says it is reconnecting and posts `reauth` once per show. On open the window
  itself takes focus (no ring on the first switch).
- ADR-0074: the flyout is pre-warmed: after the first status poll the daemon answers
  (`noteDaemonAnswered`) the tray creates the window hidden and loads `/tray`; clicks only
  show/hide. A click on a loaded page with a poll answered in the last 5 s shows it with no
  daemon probe (otherwise `ensureDaemon` as before). The page is reloaded with a fresh
  one-time nonce when the api-token changed (daemon restarted; compared by `tokenTag`, never
  stored) and when it posts `reauth` (session gone), at most once per 5 s, without hiding the
  window. `tray.log` gets one timing line per open (cold always, warm above 150 ms) plus the
  WebView2 start and each page load.

## Internationalization (i18n)

All user-visible strings — prompts, error messages, status output, banners — must be internationalized using `internal/i18n`. **Never hardcode strings directly in user-facing code.**

Rules:
- Add new keys to **both** `ES` and `EN` maps in `internal/i18n/i18n.go`
- In wizard/CLI code use `i18n.T(lang, key)` or `i18n.F(lang, key, args...)` — never `fmt.Printf("hardcoded string")`
- `ES` and `EN` are both required (keys in both maps); the language comes from the user's choice or the OS (non-Spanish → `EN`). A new language means a new map, not special cases
- Language resolution (CLI, wizard, tray): `KONGTROL_LANG` → saved choice in `preferences.json` → OS language (`i18n.System()`, build-tagged). The wizard doesn't ask; it ends with a one-line hint to change it (`kongtrol config lang <es|en>`). Wizard output goes through `w.t(key)` / `w.tF(key, args...)`. The dashboard follows the browser's language and `prefers-color-scheme` until the user picks one explicitly.

## Build on Windows

`make` targets use `SHELL := /usr/bin/bash` and Unix env-var syntax — they must be run from **Git Bash**, not from PowerShell or cmd.exe. Running `make build-all-cli` from PowerShell will fail with "The syntax of the command is incorrect".
