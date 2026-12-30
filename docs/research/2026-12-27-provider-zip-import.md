<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Research: provider ZIP imports

Version 1.0.0 · 2026-12-27

## Question

Issue #65 asks Kongtrol to import provider archives containing many WireGuard `.conf` and/or
OpenVPN `.ovpn` files. The user must be able to review and select one or several configurations.
What real sizes must this support, how should paths and decompression be constrained, and where
does archive handling end so the existing import validators remain authoritative?

## Sources

| # | Source | Accessed |
|---|---|---|
| 1 | [Go `archive/zip` 1.27.5: `Reader`, `FileHeader`, `ErrInsecurePath`](https://pkg.go.dev/archive/zip@go1.27.5) | 2026-12-27 |
| 2 | [Go `path/filepath` 1.27.5: `IsLocal`, `Localize`](https://pkg.go.dev/path/filepath@go1.27.5) | 2026-12-27 |
| 3 | [Go `io/fs` 1.27.5: path rules and `ValidPath`](https://pkg.go.dev/io/fs@go1.27.5) | 2026-12-27 |
| 4 | [WireGuard Android `TunnelImporter.kt`](https://raw.githubusercontent.com/WireGuard/wireguard-android/master/ui/src/main/java/com/wireguard/android/util/TunnelImporter.kt) | 2026-12-27 |
| 5 | [NordVPN public OpenVPN archive](https://downloads.nordcdn.com/configs/archives/servers/ovpn.zip), HTTP HEAD and ranged EOCD read | 2026-12-27 |
| 6 | [Proton VPN: download an individual WireGuard configuration](https://protonvpn.com/support/wireguard-configurations/) | 2026-12-27 |
| 7 | [Mullvad: manual WireGuard configuration](https://mullvad.net/en/help/wireguard-and-mullvad-vpn) and [its configuration script](https://raw.githubusercontent.com/mullvad/mullvad-wg.sh/main/mullvad-wg.sh) | 2026-12-27 |
| 8 | [Snyk: Zip Slip directory traversal](https://security.snyk.io/research/zip-slip-vulnerability) | 2026-12-27 |
| 9 | Kongtrol `internal/profileimport/profileimport.go`, `refs.go`, `refs_disk.go`; `internal/api/handlers_vpn_import.go`; `cmd/kongtrol/cmd_profile.go`; `web/ui/src/components/add/FileStep.tsx` | 2026-12-27 |

## Findings

### Real provider and client behaviour

- WireGuard Android accepts a `.conf` or ZIP. For ZIP it scans `.conf` entries, parses each with
  its normal `Config.parse`, creates the valid tunnels and reports partial success [4]. This is a
  useful precedent for multi-profile import, but Kongtrol should preview before creating anything.
- Proton documents downloading one generated `.conf`; it does not establish a public bulk ZIP
  contract [6]. Mullvad's documented script generates one file per relay in `/etc/wireguard` [7].
  These formats still occur in user-created collections.
- Nord's public archive is a necessary upper-bound case. A HEAD response gave
  `Content-Length: 69385186` (66.17 MiB). A 65,536-byte range request returned the ZIP end record:
  30,720 entries and a 3,313,536-byte central directory. This was measured directly, without
  downloading the whole archive [5]. The older "about 69 MB" estimate is therefore confirmed, but
  entry names and uncompressed totals are **no verificado** because the central directory was not
  downloaded.
- Kongtrol currently accepts one 512 KiB configuration, at most eight 256 KiB references per
  import, and a 2 MiB dashboard import request. `profileimport.Import` runs the helper's own
  WireGuard/OpenVPN validation and stores one self-contained profile [9]. Those single-profile
  checks should remain unchanged.

### Proposed archive contract

These are defensive design values, not provider requirements. They must be decided in the ADR and
covered by tests:

- Compressed archive at most **128 MiB**, so the measured Nord archive fits with headroom.
- At most **65,536 total entries**, **32,768 configuration candidates**, depth 16 and 1,024 bytes
  per path. Count directory entries too; metadata alone can exhaust memory.
- Existing **512 KiB per selected configuration**. Select at most **100 profiles** and at most
  **16 MiB of selected configuration bytes** in one batch. OpenVPN references retain their
  per-file and per-profile limits.
- Accept only Store and Deflate; reject encryption, unsupported methods, malformed ZIP64 and
  duplicate normalized paths. Never recurse into a nested archive.
- Never trust `UncompressedSize64`: read each selected entry through a limiting reader and fail at
  limit+1. Enforce the selected aggregate while reading. `File.Open` verifies the checksum when
  the stream is read [1]. A compression-ratio ceiling can be added, but byte limits are the
  primary defence and avoid rejecting unusually compressible valid text.
- Bound concurrent archive scans and make enumeration/reads cancellable. Previewing a large
  archive must not let one local request exhaust the daemon.

### Paths: validate even if nothing is extracted

Kongtrol should read selected entries in memory and pass their bytes to `profileimport`, never
extract the archive tree. That removes filesystem overwrite as a goal, but entry names still become
profile names, reference lookup keys and UI labels, so hostile paths must be rejected explicitly.

- Require an unrooted, slash-separated canonical path: no empty/`.`/`..` element, leading slash,
  backslash, drive/UNC prefix, NUL or trailing slash on a file. `fs.ValidPath` is necessary but not
  sufficient because it permits backslashes and colons as ordinary characters [3].
- Use `filepath.IsLocal`/`Localize` for host-specific checks when a disk path is involved [2].
  Go's optional `ErrInsecurePath` behaviour is not a sufficient policy: the application must reject
  every non-local name itself rather than depend on `GODEBUG` [1].
- Reject entries whose mode denotes a symlink or another non-regular object. Detect duplicates
  after slash normalization, plus case-fold collisions where the lookup is case-insensitive.
- Keep each candidate's relative directory. `Refs` currently indexes supplied files by base name;
  flattening `udp/ca.crt` and `tcp/ca.crt` can associate the wrong key with a profile [9]. Archive
  references need a path-aware virtual filesystem rooted at the candidate's directory, with no
  reads outside the archive root and `Refs.Disk` off.

### Integration and API shape

1. **Enumerate and preview** without running, installing or persisting any profile. Return stable
   candidate IDs, relative names, type, size and validation/ref-reference status. Large lists need
   search and pagination in the Add sheet and CLI.
2. **Select one or several** candidates. Read only their bytes and required references.
3. Feed every selected candidate through the existing `profileimport.Resolve`/`Import` path. The
   helper is never used to read or elevate access to an archive or its members. No entry is
   executed; script directives remain subject to the existing OpenVPN sanitizer.

The 2 MiB JSON endpoint cannot carry the real Nord case. The ADR should choose between a bounded
raw/multipart upload with a short-lived in-memory import session, and browser-side central-directory
parsing followed by upload of selected entries only. The first keeps decoding and validation in Go;
the second avoids a 66 MiB upload but adds a browser ZIP dependency and two implementations. A
native-picker/CLI path can open the user-readable archive directly. Any temporary archive spool
must be unprivileged, private and deleted on every exit; `check: true` must still persist no profile.

Batch creation needs an explicit result contract: validate all first, then either commit all or
report per-item success. Existing single-file `Import` does not provide an atomic multi-profile
transaction, so claiming all-or-nothing requires new coordinated config/file persistence.

## Hostile and compatibility tests

- Measured-size Nord-shaped index: 30,720 entries; preview stays bounded and only selected bodies
  are inflated.
- `../x.ovpn`, `/x.ovpn`, `C:\x.ovpn`, backslash variants, `.` components, NUL, invalid UTF-8,
  absolute symlinks, device entries and duplicate/case-colliding paths.
- ZIP64, encrypted/unsupported compression, truncated central directory, bad CRC and declared size
  smaller than actual output.
- A tiny highly compressed bomb, excessive entry count/depth/path length, cancellation and two
  simultaneous large previews.
- Same base filename in separate directories with different referenced keys; no cross-profile
  mixing. Missing references identify only their own candidate.
- Mixed valid/invalid WG and OpenVPN entries, zero candidates, duplicate profile names, overwrite
  conflicts and failure during a multi-save. No script or nested archive executes.

## Confidence

High for Go ZIP semantics, official client behaviour and Nord's archive size/entry count (primary
source plus direct HTTP measurement). High for current Kongtrol constraints from code. Medium for
the proposed ceilings: they accommodate the measured case but need memory/time benchmarks and more
provider samples before becoming final ADR values.

## Open questions

- Measure uncompressed totals and benchmark 30,720-entry enumeration on all supported platforms.
- Choose the browser upload/session design and its global memory/temporary-storage budget.
- Decide whether multi-create is atomic or explicitly partial, and how credentials are collected
  for several OpenVPN profiles.
- Confirm whether 100 selected profiles is a useful product ceiling; it is a proposal, not data
  from user research.

## Used by

- [ADR-0150](../adr/0150-preview-and-select-provider-zip-archives.md)
