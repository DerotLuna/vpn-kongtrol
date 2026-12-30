<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Research: Tunnelblick `.tblk` imports

Version 1.0.0 · 2026-12-27

## Question

Issue #65 asks Kongtrol to import Tunnelblick VPN Configuration folders without executing their
contents or using the privileged helper to read them. Which layouts must be recognized, how are
OpenVPN references resolved, and which Tunnelblick features must deliberately have no effect?

## Sources

| # | Source | Accessed |
|---|---|---|
| 1 | [Tunnelblick: VPN Configurations Details (`cPkgs`)](https://tunnelblick.net/cPkgs.html) | 2026-12-27 |
| 2 | [Tunnelblick: Setting Up and Installing Configurations](https://raw.githubusercontent.com/Tunnelblick/tunnelblick.github.io/master/cConfigT.html) | 2026-12-27 |
| 3 | [Tunnelblick: Downloading and Installing Configurations](https://raw.githubusercontent.com/Tunnelblick/tunnelblick.github.io/master/cInstallConfigurations.html) | 2026-12-27 |
| 4 | [Tunnelblick: Using Scripts](https://tunnelblick.net/cUsingScripts.html) | 2026-12-27 |
| 5 | [MDN: directory selection with `webkitdirectory`](https://developer.mozilla.org/en-US/docs/Web/API/HTMLInputElement/webkitdirectory) | 2026-12-27 |
| 6 | [MDN: `File.webkitRelativePath`](https://developer.mozilla.org/en-US/docs/Web/API/File/webkitRelativePath) | 2026-12-27 |
| 7 | [MDN: traverse dropped directories with `webkitGetAsEntry`](https://developer.mozilla.org/en-US/docs/Web/API/DataTransferItem/webkitGetAsEntry) | 2026-12-27 |
| 8 | Kongtrol `internal/profileimport/refs.go`, `refs_disk.go`, `localpath.go`, `localpath_other.go`, `localpath_windows.go`; `internal/filepicker`; `internal/privops/ovpnconf.go` | 2026-12-27 |

## Findings

### Actual package layouts

- A `.tblk` is a **folder**, treated as a package by macOS. It may describe one or more VPNs [1].
  It is OpenVPN material: `.ovpn` and `.conf` candidates must both go through OpenVPN validation,
  rather than Kongtrol's generic `.conf` content heuristic treating one as WireGuard.
- A not-yet-installed package can be a flat folder containing optional `Info.plist`, one or more
  `.ovpn`/`.conf` files, keys, certificates and scripts. It can also contain nested `.tblk`
  packages, but only **one nested configuration level** is permitted by Tunnelblick [1].
- The installed/command-line layout is `Name.tblk/Contents/Resources/config.ovpn`, with optional
  scripts, certificates and keys in `Resources`; optional `Info.plist` is in `Contents` [1].
- If there is one OpenVPN file, Tunnelblick names the profile after the `.tblk`; with several, it
  uses each configuration filename [1]. Kongtrol can use that precedent for default names while
  retaining its existing profile-name collision checks.
- `Info.plist` can carry replacement, sharing, auto-connect and forced/default Tunnelblick
  preferences [1]. These are not Kongtrol preferences and must not trigger an install, overwrite,
  connection or setting change during import.

### Scripts are data to ignore, not functionality to preserve

Tunnelblick documents `pre-connect.sh`, `connected.sh`, `post-disconnect.sh` and other scripts,
many running as root; `.user.` scripts run as the logged-in user. OpenVPN hook directives can also
name included scripts [4]. Installation normally needs administrator approval partly because a
package can contain privileged scripts [3].

Kongtrol should read only configuration candidates and the certificate/key files they reference.
It should ignore package scripts and `Info.plist` for execution/settings. Existing
`privops.SanitizeOpenVPNConfig` must still reject script/plugin/hook directives inside a candidate.
An imported profile is a new self-contained OpenVPN configuration, not a Tunnelblick installation.
The preview should say when package-only preferences/scripts were omitted, without listing secret
file contents.

### Safe reference resolution

- For an installed layout, resolve references from the candidate's own `Resources` directory. For a
  flat/pre-install layout, use the candidate's containing directory within the selected `.tblk`.
  Keep path identity through normalization; never flatten all files by base name.
- A reference that escapes its package, an absolute path, or a missing file is a preview error.
  Set `Refs.Disk = false`; the existing dropped-file `Locator` and outside-folder PEM exception do
  not apply to a package whose vendor contract is self-containment.
- Disk traversal must use the existing anchored `os.Root`/`openat` + `O_NOFOLLOW` approach and
  regular-file/identity/size checks [8]. Reject symlinks, junctions, reparse points and non-regular
  files. `filepath.WalkDir` alone is insufficient for adversarial directory replacement.
- A `.tblk` is never sent through the root-only protected-file path. If the user's own process
  cannot read it, show the existing style of actionable error and ask for a user-readable copy.

### Proposed limits

No vendor size/entry ceiling was found. These are **reasoned proposals for the ADR**, not measured
Tunnelblick limits:

- At most **64 configuration candidates**, **1,024 visited entries**, depth **16** (while enforcing
  Tunnelblick's one nested `.tblk` level) and 1,024 bytes per relative path.
- Existing 512 KiB per configuration and 256 KiB per referenced file; at most **16 MiB aggregate**
  across configurations plus referenced files. Read only referenced files, not every item merely
  because it has a certificate-looking extension.
- Bound traversal time and memory and support cancellation. Do not cache package contents after the
  preview/import session ends.

The native flow already has `PickFolder`; add `.tblk` as a deliberate folder-pick type. Browser
selection can use `webkitdirectory`, whose `File` objects preserve `webkitRelativePath` [5][6].
Dropped folders need `DataTransferItem.webkitGetAsEntry()` traversal; directory readers must be
drained repeatedly rather than assuming one batch contains all entries [7]. Browser-provided paths
are untrusted and must pass the same canonical-path and duplicate/collision checks as disk paths.

### Integration

Use a package scanner that returns candidate metadata and reference names. On selection, construct
an unprivileged path-aware `Refs` source rooted at the proper directory, then call the existing
`profileimport.Resolve` and `Import`. Do not write a parallel OpenVPN validator or a second stored
format. Multiple candidates need the same preview/selection and batch-result decision as provider
ZIPs. `check: true` scans and validates but creates no profile, config or folder.

## Hostile and compatibility tests

- Flat single and multiple configurations; one nested level; installed `Contents/Resources` layout;
  empty package and nested packages beyond the supported level.
- Same base config/key names in sibling directories; each gets only its own references.
- `../`, absolute and backslash references; symlink/junction ancestors; a swapped directory/file
  between check and read; root-only package; cancellation during traversal.
- Root and user scripts, plugin/hook directives and auto-connect/overwrite preferences: no process
  starts, no setting changes and no overwrite. Valid referenced certificates are inlined normally.
- Browser paths with traversal components, case collisions, duplicate files and directory batches
  larger than 100 entries.
- More than 64 candidates, excessive depth/entries/size, partial invalid batches and name conflicts.

## Confidence

High for package layouts, nesting, naming and script behaviour (current Tunnelblick primary docs).
High for Kongtrol's existing reference mechanics from source. Medium for reference resolution in
all historical provider-made packages: the official pre-install layout is flexible, so real-world
fixtures are still needed. Low for proposed ceilings until representative packages and benchmarks
are collected. No external `.tblk` sample was executed or installed during this investigation.

## Open questions

- Collect benign flat and installed provider fixtures to see whether references ever legitimately
  cross the proposed per-candidate directory boundary.
- Decide whether omitted scripts/preferences are a preview note per package or one common note.
- Reuse the ZIP multi-selection UI/API, including the unresolved atomic-vs-partial save contract.

## Used by

- [ADR-0151](../adr/0151-import-tunnelblick-tblk-packages.md)
