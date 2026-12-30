<img src="../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Local API reference

Version 1.21 · 2026-12-29

<!-- feature:api -->
The daemon's local API (IPC on this machine only — nothing leaves the host). The tray, the CLI and
the dashboard (`web/ui/`, served at `/`) are clients of it — everything they can do is
reachable directly too. All endpoints are under `http://127.0.0.1:9741` by default and require
the local capability stored in `~/.kongtrol/api-token`. The daemon writes a new one every time it
starts, so read the file for each request rather than once
([ADR-0062](adr/0062-origin-bound-sessions-token-rotation-listener-owner.md)):

```bash
curl -H "X-Kongtrol-Token: $(cat ~/.kongtrol/api-token)" \
  http://127.0.0.1:9741/api/v1/tunnels
```

Kongtrol's own clients (`internal/daemonctl`) also check that the program listening on that
address belongs to you before sending the token; `curl` does not.

Browsers never get that token ([ADR-0039](adr/0039-browser-sessions-one-time-nonce.md),
[ADR-0062](adr/0062-origin-bound-sessions-token-rotation-listener-owner.md)):

```bash
POST   /api/v1/session/nonce   # token header only → {"nonce","expires_in":60}; single use
POST   /api/v1/session         # {"nonce"} from the page; Origin required → kongtrol_session cookie
                               #   + {"session_token"}: send it as X-Kongtrol-Session on every request
DELETE /api/v1/session         # sign the browser out (every page of that cookie)
POST   /api/v1/ws-ticket       # cookie + X-Kongtrol-Session → {"ticket","expires_in":30}; single use
GET    /api/v1/ws/metrics?ticket=<ticket>   # browser WebSocket: daemon Origin + cookie + ticket
                               #   (native clients: X-Kongtrol-Token header instead)
```

Clients open pages with `daemonctl.(*Client).PanelURL(path)`, which returns
`<base><path>#k=<nonce>` (`/`, `/tray`, `/profiles`…); the page (`web/ui/src/api/auth.ts`) trades
the nonce for the cookie and its page token (kept in `sessionStorage`). The cookie alone gets
401: browsers send it to every port of 127.0.0.1. Pages never set credentials; a 401 means "open
it from Kongtrol".

The WebSocket sends the whole tunnel map on every state change and on a 5 s heartbeat. Without
parameters each frame is that map, keyed by profile name (`kongtrol up`'s live view). With
`?events=1` (the panel and the tray flyout, ADR-0072) every frame is an envelope:
`{"type":"metrics","tunnels":{…}}` for the map, and `{"type":"changed","rev":N}` after any
successful mutating request (profiles, groups, rules, security, settings, preferences, reload),
so clients refetch what they show. A change frame carries no data.
During a queued or running startup restoration, both the WebSocket and
`GET /api/v1/tunnels` report `Status: "connecting"` and `restoring: true`.
Cancelling the profile prevents a queued attempt from starting and waits for
an active attempt to stop before disconnecting (ADR-0121).

Commands: [CLI.en.md](CLI.en.md) (Español: [CLI.md](CLI.md)).

## Endpoints

```bash
# Tunnels & monitoring
GET  /api/v1/tunnels                         # live snapshot of all tunnels
GET  /api/v1/metrics/history                 # persistent per-profile history (reconnects, jitter, samples)
GET  /api/v1/routes                          # active OS routes with resolved policy/profile
GET  /api/v1/network/overview                # default egress, local IPs, last public IP (only if the lookup is on; never fetched here), connected count
POST /api/v1/tunnels/{name}/connect          # 202 {"status":"connecting"}; 409 {error,hint,error_key} before 202 when it would clash:
                                             #   api.err.connect_full_conflict[_app] (second full tunnel, ADR-0099), api.err.connect_proton_app
                                             #   (a Proton file while the Proton app is connected), api.err.connect_same_address (same tunnel address, ADR-0103)
POST /api/v1/tunnels/{name}/cancel_connect
POST /api/v1/tunnels/{name}/disconnect
POST /api/v1/tunnels/{name}/reload           # reload kongtrol.yaml + restart this tunnel in place if connected
GET  /api/v1/connections/recent?limit=n     # recent destinations, memory only (ADR-0054): {"supported","enabled","max":500,"ttl_seconds":3600,
                                             #   "connections":[{"host","remote_ip","port","process","via","interface","first_seen","last_seen","count"}]};
                                             #   newest first; via "" = direct; bad limit → 400 api.err.recent_limit
GET  /api/v1/dns/resolve?domain=...&via=...  # split-DNS resolution for a specific tunnel
GET  /api/v1/resolve?target=...&app=...      # flow-aware policy resolution (app + target)

# Policies
GET/POST  /api/v1/policies                  # GET: each policy + `resolved` [{cidr, host, last_seen, expires_at}] (resolved IPs expire 6h unseen)
PUT/DELETE /api/v1/policies/{name}          # refusals: {error,hint,error_key} in X-Kongtrol-Lang — 409 api.err.policy_exists,
                                             #   404 api.err.policy_not_found, 400 api.err.policy_* | name_required (same check as `kongtrol policy add|remove`)
POST /api/v1/policies/reload                 # reload kongtrol.yaml from disk, hot-swap the policy engine and apply profiles live:
                                             #   {"status","policies","restart_required":bool,"reconnect_required":[profile]}
POST /api/v1/policies/move                   # {"from","to"}: every rule of `from` now goes through `to`, one validated save (ADR-0104);
                                             #   {"status":"moved","from","to","moved":[rule]}; 400 api.err.policy_via_unknown | policy_move_same
POST /api/v1/policies/test                   # dry-run a policy against a target/app before saving
GET  /api/v1/policies/explain?target=...     # which policy/VPN a target (IP, domain, URL, app:exe) uses and why; same JSON as `kongtrol policy show --json`
                                             # GET policy items expose effective on_tunnel_down and raw on_tunnel_down_override.
                                             # GET includes disabled rules. POST/PUT accepts disabled: true to pause or false to activate.
                                             # POST/PUT accepts on_tunnel_down: "" to inherit, or allow, block, connect.

# VPN profiles (config + OS keychain; applied live, ADR-0053 — see "Profile changes" below)
GET/POST  /api/v1/vpns                      # GET includes app_route_supported for eligible Linux WireGuard profiles.
                                             # POST → 201 {"status":"created","profile","restart_required":false,"reconnect_required":false}
                                             # Profile GET exposes on_tunnel_down; POST/PUT accepts allow, block, connect.
                                             # GET adds "provider" ("protonvpn") for a direct profile made from that provider's file (ADR-0103/0104).
GET  /api/v1/vpns/detect                     # VPN clients installed here (same local probes as `kongtrol init`; read-only, runs nothing):
                                             #   [{"label","adapter_type","path","active":true|false|null,"interface"}]; active = the provider app's
                                             #   tunnel is up now (interface listing / macOS scutil, no admin, no automation); null = cannot tell
GET  /api/v1/vpns/routes[?profile=<name>]    # Routes each VPN brings by itself, read-only (ADR-0107; same JSON as `kongtrol routes vpn --json`):
                                             #   {"profiles":[{"name","type","connected","source":"config"|"app"|"unreadable","all_traffic",
                                             #   "rules_only","server_pending","routes":[{"destination","origin":"file"|"server",
                                             #   "conflicts":[{"rule","via","destination","winner":"rule"|"vpn"|"system"}]}]}]}
                                             #   origin file = .ovpn route/route-ipv6/redirect-gateway or WireGuard AllowedIPs; server = pushed
                                             #   (only while connected; server_pending otherwise). rules_only = WireGuard without default_egress:
                                             #   Kongtrol replaces AllowedIPs with the rule destinations, the file's routes are not used.
                                             #   source app = a provider app decides (all_traffic for Proton, NordVPN, Surfshark).
                                             #   conflicts: active IP rules through another profile; winner by longest prefix, "system" = same
                                             #   prefix, the OS picks by metric. 404 for an unknown profile.
PUT/DELETE /api/v1/vpns/{name}              # PUT with a different "name" renames (→ {"status":"renamed","profile","previous"}): policies, groups,
                                             #   failover lists, scheduler rules, expected_ips, keychain entries and favorites follow;
                                             #   409 api.err.vpn_exists | api.err.vpn_rename_busy (tunnel up or connecting).
                                             # DELETE: 409 api.err.vpn_in_use listing policies, groups, failover and schedules at once;
                                             #   409 api.err.vpn_last; its expected IP is dropped; trial config validated first.
                                             #   409 api.err.vpn_delete_busy while its tunnel is up or connecting.
                                             # PUT ?reconnect=true: "save and reconnect" (see below) → adds "reconnected":true.
POST /api/v1/vpns/import                     # {"name","type":"wireguard"|"openvpn","content_base64","overwrite":false} → 201
                                             #   {"status":"imported","path","type","overwritten"}: stored 0600 as ~/.kongtrol/configs/<name>.conf|.ovpn;
                                             #   a file from a Proton account adds "provider":"protonvpn", "hint_key":"profile.import.proton_hint"
                                             #   and "hint" (translated: do not connect it while the Proton app is connected; ADR-0103);
                                             #   validated like the helper does (no PostUp/…; no up/down/plugin/script-security>1/log/config…;
                                             #   the stored .ovpn is self-contained). 409 api.err.import_exists unless overwrite; 400 api.err.import_* (hook, directive,
                                             #   script_security, file_ref, not_wireguard, invalid…; same rules as `kongtrol profile import`)
                                             #   Files an .ovpn names (ca ca.crt, tls-auth ta.key 1…, ADR-0105) are put inside the stored copy, from
                                             #   "files":[{"name","content_base64"}] (≤ 8, each ≤ 256 KiB, matched by base name) and, for a "path"
                                             #   import, from the file's own folder (inside it only; no links; ≤ 256 KiB each). The answer adds
                                             #   "included":[names]; still missing → 400 api.err.import_missing_files with "missing":[names];
                                             #   api.err.import_ref_unreadable|ref_too_big|ref_not_text; 413 api.err.import_too_many_files.
                                             #   Body cap for this route: 2 MiB (1 MiB elsewhere).
                                             #   "check":true (ADR-0118): the same import, nothing stored → 200 {"status":"checked","type","file",
                                             #   "exists","included":[…],"missing":[],"needs_credentials","found_in"?,"provider"?,"hint"?}; a taken
                                             #   name is "exists":true (not 409); refusals keep their status and body; "elevate" is ignored (403
                                             #   config.err.file_root_only); no config lock, no "changed" frame; audited as config.profile.import_check
                                             #   ADR-0112: "file_name" (the dropped file's own name): with no path and files missing, the daemon
                                             #   looks for its identical original (same name, size, SHA-256) in the usual folders (bounded: depth 3,
                                             #   20 000 entries, 1 s) and reads the files there → "found_in":"<folder>". "ref_dir":"<abs folder>"
                                             #   (from import/pick-folder) replaces the file's folder. Absolute and ../ references are read too
                                             #   (local paths only, no links, PEM key blocks only → else 400 api.err.import_ref_not_key), never
                                             #   for the elevated read.
                                             #   Or {"path":"/abs/file.conf","elevate":false} instead of content: a file only root can read
                                             #   answers 403 config.err.file_root_only; "elevate":true reads it after the OS permission
                                             #   window (pkexec, Linux) → 201, or 403 api.err.import_elevated_failed (ADR-0058)
                                             #   The path must be absolute (Windows: drive letter only, no \\.\, \??\ or UNC share), without "..", a regular file (no link, folder, device);
                                             #   else 400 api.err.import_protected_path. The read (and the permission window, up to 3 min) runs
                                             #   without the config lock; only storing the file takes it (ADR-0062)
GET  /api/v1/vpns/import/pick                # {"available":bool}: the daemon can open the OS's own "Open file" dialog (ADR-0105)
POST /api/v1/vpns/import/pick                # opens it (one at a time, up to 10 min, no config lock) → {"path","name","type","content_base64"}
                                             #   for the .ovpn/.conf picked (read like a "path" import; the panel then imports with "path"),
                                             #   or {"cancelled":true}; 503 api.err.picker_unavailable (use the browser's input), 409 api.err.picker_busy.
                                             #   Audited as config.profile.import_pick (never the path or content).
                                             #   A .zip / .tblk / .visc pick answers {"path","name","container":true} and a .png/.jpg/.jpeg pick
                                             #   answers {"path","name","qr":true}: the panel then starts the container / QR flow below.
POST /api/v1/vpns/import/pick-folder         # the same dialog in folder mode ("Elegir la carpeta donde están", ADR-0112) → {"path","name"}
                                             #   or {"cancelled":true}; only a clean local real folder (else 400 api.err.import_protected_path);
                                             #   nothing in it is read here (the panel imports again with "ref_dir"); 503/409 as above.
                                             #   Audited as config.profile.import_pick_folder (never the path)
POST /api/v1/vpns/import/container           # preview a provider ZIP, a Tunnelblick .tblk or a Viscosity .visc and choose profiles (ADR-0150/0151/0152;
                                             #   see "Container and QR imports" below). Body: {"path":"<abs>"} for a natively picked file/folder
                                             #   (read with your own rights, no helper; not a local absolute path → 400 api.err.import_protected_path;
                                             #   not a .zip/.tblk/.visc/.visz → 400 api.err.import_container_type; .visz → 400 api.err.import_visz);
                                             #   the raw ZIP bytes with Content-Type application/zip | application/octet-stream (≤ 128 MiB, else 413
                                             #   api.err.import_archive_too_big); or multipart/form-data for a browser folder ("package_name",
                                             #   "paths" = JSON array of relative paths, one "files" part per path; any field order, "package_name"
                                             #   and "paths" at most once; ≤ 1,024 files and ≤ 1,026 parts, more is 413 api.err.import_package_entries; the ceiling
                                             #   counts every byte of the request: 20 MiB for a .tblk, 4 MiB once "package_name" says .visc — 413
                                             #   api.err.import_package_too_big). Any other content type → 415. Browser paths are strict: only
                                             #   canonical relative slash paths (./x, backslashes, absolute, .. → 400 api.err.import_package_path);
                                             #   duplicates or case-only differences → 400 api.err.import_archive_duplicate. → 200
                                             #   {"session_id","candidates":[{id,path,name,type,size}],"note"}; 409 api.err.import_container_busy
                                             #   (another container operation running, or two sessions already). Enumeration only: nothing is
                                             #   extracted or executed.
POST /api/v1/vpns/import/container/check     # {"session_id","select":[id or path],"names":{id:name}} → 200 {"status":"checked","results":[…],"note"};
                                             #   one result per selected profile {ok,id,path,name,type,file,exists,included,missing,needs_credentials,
                                             #   error,error_key,hint}; writes nothing (no "changed" frame); 410 api.err.import_session_expired,
                                             #   409 api.err.import_container_busy; a taken file name is "exists":true on an ok result. A package
                                             #   reference over 256 KiB → api.err.import_ref_too_big; one Kongtrol may not open (link, junction,
                                             #   device, non-regular) → api.err.import_ref_unreadable; a missing one → api.err.import_missing_files.
POST /api/v1/vpns/import/container/save      # the same body + "overwrite" → 200 {"status":"imported","results":[…],"note"}; any validation failure
                                             #   (including a taken name while overwrite is false) blocks the whole save and writes nothing: a row
                                             #   that passed the review but was not stored because another one failed answers
                                             #   api.err.import_batch_blocked (ok means stored). The session is kept then, so the selection can
                                             #   be fixed and retried; an unexpected disk failure can leave earlier items stored (the commit is
                                             #   not atomic: the per-item results say which) and discards the session then; 400 with the same
                                             #   shape when nothing was stored. Audited as config.profile.import; one "changed" frame after the
                                             #   batch.
DELETE /api/v1/vpns/import/container/{id}    # {"status":"cancelled"} — only the calling client's session; audited as config.profile.import_container_cancel
POST /api/v1/vpns/import/qr                  # a WireGuard QR code, decoded locally (ADR-0153; see "Container and QR imports" below):
                                             #   {"path","name","check","overwrite"} for a natively picked PNG/JPEG (the path goes through
                                             #   profileimport.ReadQRImage, the same reader the CLI uses: regular file, no links, identity checked,
                                             #   ≤ 10 MiB; not a local absolute path → 400 api.err.import_protected_path, not a .png/.jpg/.jpeg name
                                             #   → 400 api.err.import_qr_format, missing / a folder / a link → 400 api.err.import_qr_unreadable),
                                             #   or the raw image bytes with ?name=…&check=true&overwrite=true. Too big: 413
                                             #   api.err.import_qr_image_size (over 10 MiB encoded), 413 api.err.import_qr_dimensions (over
                                             #   20,000,000 pixels or a side over 16,384 px), 413 api.err.import_qr_text (decoded text over
                                             #   16 KiB); one decode at a time (409 api.err.import_qr_busy). Zero QR codes → 400
                                             #   api.err.import_qr_none; no valid WireGuard payload → 400 api.err.import_qr_invalid; several
                                             #   distinct valid payloads → 400 api.err.import_qr_multiple (it never picks one); more than
                                             #   40 finder-like patterns → 400 api.err.import_qr_too_many, answered before any
                                             #   search starts (gozxing's finders grow with the cube of them). "check" → 200
                                             #   {"status":"checked","type","file","exists",…}; save → 201, stored as an ordinary 0600 .conf.
                                             #   Audited as config.profile.import_qr (SECURITY) / config.profile.import_qr_check (INFO, check)
PUT  /api/v1/vpns/{name}/killswitch          # {"override": "inherit"|"on"|"off"}
GET/PUT /api/v1/vpns/{name}/default-egress    # PUT {"enabled":bool}, 409 while connected/connecting
                                             # Both return {enabled,compatible,reason?}, see ADR-0085

# Groups
GET/POST  /api/v1/groups
PUT/DELETE /api/v1/groups/{name}
POST /api/v1/groups/{name}/connect
POST /api/v1/groups/{name}/disconnect
POST /api/v1/groups/{name}/reload            # reload kongtrol.yaml + restart the group's active tunnels in place

# Security — live toggles, immediately re-applied (not just persisted)
GET  /api/v1/security/status                # + dns_guard_servers [ip], dns_guard_interface, dns_guard_profiles {profile:[ip]},
                                             #   kill_switch_error {message,hint,error_key,detail} in X-Kongtrol-Lang (absent when the last apply worked)
GET  /api/v1/security/blocked                # read-only: {"state","prefixes":[cidr],"count","blocking":[profile],"full_tunnel":[profile],"policy_blocking":[policy]}
POST /api/v1/security/killswitch             # {"enabled": true|false}
POST /api/v1/security/publicip               # {"enabled": true|false} — opt-in public IP lookup (off by default)
POST /api/v1/security/publicip/check         # one lookup now ("Revisar"); 409 publicip.err.disabled while off
POST /api/v1/security/dnsguard               # {"enabled": true|false}

# Settings & scheduler
GET/PUT   /api/v1/settings                   # health check, scheduler, split DNS, kill switch/DNS guard tuning, public IP lookup (public_ip_check_enabled, public_ip_endpoints, expected_ips {profile: ip} — replaced whole, empty value drops it, validated: existing profile + one IP), audit log (audit_log_path, audit_log_max_size_mb, audit_log_retention_days, audit_log_max_total_mb, audit_log_sign; the GET answers the values in use, never 0; applied live, ADR-0064), recent_connections_enabled (default true; off empties the list at once)
GET/POST  /api/v1/scheduler/rules
PUT/DELETE /api/v1/scheduler/rules/{name}    # rule {name,profiles,weekdays,start,end,"enabled":bool (false = paused)}; changes apply live (no restart)

# Audit log (every retained day; same reader as `kongtrol logs`)
GET  /api/v1/audit?profile=&level=&limit=&from=&to=&before=
#   newest first; profile may repeat (profile=a&profile=b: an entry of any of them, case-insensitive; ADR-0068);
#   limit 1–1000 (default 200); from/to = local day YYYY-MM-DD (to inclusive) or RFC 3339;
#   before = RFC 3339 cursor (exclusive): pass the last entry's timestamp for the next page.
#   Body: [{id,timestamp,level,action,profile,message,hmac,"signed":bool,"verified":bool}];
#   verified = signed and its HMAC matches the key in the OS keychain (the key never leaves the daemon).
#   Header X-Kongtrol-Audit-More: true|false. Bad limit/date → 400 api.err.audit_limit|audit_date|audit_range.

POST /api/v1/shutdown                        # ask a running daemon to shut down gracefully

# Diagnostics, helper and export
GET  /api/v1/doctor                          # same checks as `kongtrol doctor`, translated (X-Kongtrol-Lang): {"checks":[{section,label,status ok|warn|fail,detail,hint,fix,help}],"failures","warnings"}; fix: "helper_install"; help: "tunnelbear_driver"
GET  /api/v1/version                         # {"version"}: the daemon build version (what `kongtrol version` prints); tray menu and the dashboard show it
GET  /api/v1/helper/status                   # {"installed","running","available","elevated","needs_install","outdated",…}; outdated = answers with an older protocol ("Actualizar ayudante")
POST /api/v1/helper/install                  # installs the privileged helper (one OS permission prompt)
GET  /api/v1/config/export                   # kongtrol.yaml as a download (application/yaml, kongtrol-export.yaml; no passwords: they stay in the keychain); 404 export.err.no_config before the first profile

# First run and restart (ADR-0025)
GET  /api/v1/setup                           # {"setup_mode","needs_setup","restart_pending","config_path"}: daemon started with no kongtrol.yaml
POST /api/v1/restart                         # 202 {"status":"restarting"}: starts a fresh daemon (re-reads kongtrol.yaml, reconnects the tunnels that were up), then this one stops; 500 if the replacement could not start (this daemon keeps running)

# Update notice and "delete all my data" (ADR-0034)
GET  /api/v1/updates                         # {"check_enabled","host","current","latest","url","newer","checked_at"} from the remembered last check; never contacts GitHub
POST /api/v1/updates                         # {"enabled": true|false}: saves updates.check_enabled (opt-in, off by default); 409 cli.update.no_config before the first profile
GET  /api/v1/startup                         # {"start_at_login","start_at_login_supported","restore_tunnels","ask"} (ADR-0098); restore_tunnels is off until chosen, ask = the question after the first connect is pending (ADR-0101)
PUT  /api/v1/startup                         # {"start_at_login"?: bool, "restore_tunnels"?: bool, "restore_answer"?: bool}: the OS sign-in entry and preferences.json restore_tunnels; restore_answer answers the question (true also turns on the sign-in start when the tray is installed); 409 startup.err.no_tray on a CLI-only install
POST /api/v1/data/purge                      # {"confirm": true} (required, else 400 purge.err.confirm): deletes profiles, preferences and Kongtrol credentials while retaining in-use daemon/tray files, then restarts into setup mode → {"status":"purged","restarting":bool}
```

<!-- feature:first_run -->
The replacement process requires a new browser session. After a 401 on the restart probe,
the panel tells the user to reopen it from Kongtrol to exchange a fresh local nonce.

<!-- feature:update_check feature:uninstall -->
**Update notice and purge.** Reading `/api/v1/updates` never makes a request; with
`check_enabled` the daemon asks GitHub at most once per 24 h and emits one `update_available`
event (`update.event.available`, args latest, current, release page) per new version on
`/api/v1/events`. `/api/v1/data/purge` uses the same auth as every route (token or browser session:
cookie + X-Kongtrol-Session, same origin, `application/json`) plus the explicit `confirm`; the running daemon keeps
`api-token`, `run/` and its logs until it restarts.

<!-- feature:killswitch -->
**Notices and their actions.** `GET /api/v1/events?after=<seq>` returns `{"events":[…],"seq":N}`;
each event is `{seq, time, kind, level, key, args, profile, policy, action, can_connect, offer}`
(`internal/monitor/events.go`). `key` + `args` are an `internal/i18n` key the client translates.
`can_connect` asks for a "Conectar" / "Reintentar" button (connect `profile`). `offer` (ADR-0102)
asks for one more button:

| `offer` | Button | What the client calls |
|---|---|---|
| `enable_killswitch` | "Activar protección" + "No, gracias" | `POST /api/v1/security/killswitch {"enabled":true}`; "No, gracias" only closes it (the daemon already recorded that it asked) |
| `release_block` | "Recuperar internet" | `POST /api/v1/tunnels/{profile}/disconnect` (a user disconnect lifts the kill switch block) |
| `add_provider` | "Agregar <App>" | opens `/?add=vpn&type=<args[last]>` (the "＋ Agregar" sheet with that provider) |

Clients ignore an `offer` value they do not know. No new endpoint backs these actions.

<!-- feature:first_run -->
**Setup mode.** A daemon started with no config file (the tray spawns it on first run) serves the
dashboard with no profiles; `GET /api/v1/vpns` returns `[]` and the first valid
`POST /api/v1/vpns` writes `~/.kongtrol/kongtrol.yaml` and applies the first profile to the live
adapter set. On success it returns `restart_required: false` and leaves setup mode in the current
session (ADR-0092). A server without live adapter sync still returns `restart_required: true`.

<!-- feature:profile_live -->
**Profile changes (ADR-0053).** Creating, editing, renaming or deleting a
profile (and `POST /api/v1/policies/reload` after a hand edit) takes effect in the running daemon
at once: `restart_required` is `false` (`true` only if the daemon cannot build that profile, e.g.
an unknown type). A profile whose tunnel is up is never renamed or deleted (409
`api.err.vpn_rename_busy` / `api.err.vpn_delete_busy`). Editing it is saved, but the running tunnel
keeps its old settings: the answer says `reconnect_required: true` and nothing is reconnected
behind the user's back. `PUT /api/v1/vpns/{name}?reconnect=true` ("Guardar y reconectar") saves and
then disconnects and reconnects only that tunnel (same path as `/tunnels/{name}/reload`: the kill
switch knows the drop is intended); the answer adds `"reconnected": true` (the connect finishes in
the background: follow it in `/api/v1/tunnels` or the live feed) or `"reconnect_error"`. Priority,
failover and the kill switch override apply without a reconnect. `POST /api/v1/restart` keeps
working.

<!-- feature:default_egress -->
**WireGuard default egress (ADR-0090).** Compatibility checks the saved profile file locally on Windows and Linux.
A compatible direct WireGuard profile can select the option for its next connection on Linux.
The response's `enabled` field describes the saved selection. It can remain enabled if
the file later becomes incompatible, in which case the option can still be turned off.

<!-- feature:recent_connections -->
**Recent destinations (ADR-0054).** `GET /api/v1/connections/recent` lists the destinations
this computer connected to in the last hour, read from the OS TCP table without admin (Windows
`GetExtendedTcpTable`, Linux `/proc/net/tcp`; macOS `supported: false`). Kept only in the daemon's
memory (500 entries, forgotten 1 h after last seen, emptied when turned off or on shutdown),
never written to disk or logs and never sent off the machine; only this authenticated local API
serves it. Turn it off with `recent_connections_enabled: false` in `/api/v1/settings` or
`kongtrol config recent-connections off`. The dashboard asks for every entry and pages, searches and
filters them itself (ADR-0106); `kongtrol traffic recent --search/--via` filters the same way.

<!-- feature:profile_import -->
**Container and QR imports (ADR-0150, ADR-0151, ADR-0152, ADR-0153).** A provider ZIP, a Tunnelblick
`.tblk` package or a Viscosity `.visc` folder is previewed as a list of candidates (`.conf`/`.ovpn`
for a ZIP, always OpenVPN for folders) and you select 1–100 of them; only the selected entries are
inflated and validated with the same importer as a single file (`profileimport.Import`); nothing is
ever extracted to disk and no package script, binary, `Info.plist` or Viscosity preference is
executed or stored (their presence adds the package-level `note`). A `.visz` is refused
(`api.err.import_visz`). Limits (constants in `internal/profileimport/container.go` and `qr.go`):
archive ≤ 128 MiB and ≤ 65,536 entries (directories included), ≤ 32,768 `.conf`/`.ovpn` candidates,
relative paths ≤ 1,024 bytes and 16 components; selection ≤ 16 MiB actually read across the
selected configurations and the files they reference; per profile the existing 512 KiB
configuration and ≤ 8 referenced files of 256 KiB each (512 KiB together). Folders: ≤ 1,024
visited entries, depth 16, ≤ 64 `.tblk` candidates with one
nested `.tblk` level (installed `Contents/Resources` layouts are recognized), and a `.visc` must
contain exactly one root `config.conf`. ZIPs accept only Store and Deflate: encrypted entries,
unsupported methods, malformed ZIP64, nested archives and unsafe/duplicate/case-colliding paths are
refused; OpenVPN references resolve only inside the candidate's own directory.

Container sessions live in the daemon's memory only (so raw archive storage is capped at
2 × 128 MiB): the session ID is 128 bits of `crypto/rand`, bound to the authenticated client (the
browser session cookie or the native token), expires after 10 minutes of inactivity, at most two
sessions exist at a time and one enumeration/inflation/check/save runs at a time (the others get
the translated busy answer). A new upload from the same client replaces its previous session;
sessions are discarded on cancel, daemon stop and a save that stored something (a save that
stored nothing keeps it for a corrected selection). A session belongs to its uploading client:
another authenticated client gets the same `api.err.import_session_expired` (410) as an unknown
or expired ID, and only an expired session is ever removed by that answer. Session IDs and
archive bytes are never logged or audited.

The QR endpoints decode entirely on this machine: a PNG/JPEG (other signatures, including SVG and
WebP, are refused) goes through the Go decoder (`makiuchi-d/gozxing`), and the dashboard camera
decodes frames in the browser with `zxing-wasm`, whose WASM is served from the daemon's own origin
(`/assets/zxing_reader.wasm`, `application/wasm`; the library's default CDN lookup is overridden
with `locateFile` and would be a new outbound call, so it is forbidden). Camera frames never leave
the browser — only the decoded text reaches the loopback API. The camera needs `wasm-unsafe-eval`
in the page CSP (`script-src 'self' 'wasm-unsafe-eval'`; no `unsafe-eval`, no `unsafe-inline`).
The Go decoder cannot be interrupted and its work does not depend on the picture's size but on
how many same-size finder patterns it holds (both gozxing finders weigh every group of three:
324 patterns took half a minute from a 3.5 KB PNG), so the daemon counts them first with
gozxing's own tests and refuses more than 40 (`api.err.import_qr_too_many`) before the search
starts; one code has three.
`kongtrol profile import <archivo>` takes the same sources: `.zip`/`.tblk`/`.visc` with
`--list`/`--search`/repeatable `--select` (one candidate is selected implicitly; several need
explicit selection; `--name` only with one), an image decodes and follows the single-profile path,
and `--camera` opens the authenticated dashboard Add sheet at `?add=file&source=qr-camera` (no
native camera stack; scripts and headless machines use image files).
