<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Research: Viscosity `.visc` imports

Version 1.0.0 · 2026-12-27

## Question

Issue #65 asks Kongtrol to import a Viscosity `.visc` connection bundle with its `config.conf` and
referenced files. What is the documented structure, which Viscosity-specific material is relevant,
and can the existing safe OpenVPN resolution path handle it without elevation?

## Sources

| # | Source | Accessed |
|---|---|---|
| 1 | [Spark Labs: Exporting and Distributing Connections](https://www.sparklabs.com/support/kb/article/exporting-and-distributing-connections/) | 2026-12-27 |
| 2 | [Spark Labs: Advanced Configuration Commands](https://www.sparklabs.com/support/kb/article/advanced-configuration-commands/) | 2026-12-27 |
| 3 | [MDN: directory selection with `webkitdirectory`](https://developer.mozilla.org/en-US/docs/Web/API/HTMLInputElement/webkitdirectory) | 2026-12-27 |
| 4 | [MDN: `File.webkitRelativePath`](https://developer.mozilla.org/en-US/docs/Web/API/File/webkitRelativePath) | 2026-12-27 |
| 5 | [MDN: dropped directory entries](https://developer.mozilla.org/en-US/docs/Web/API/DataTransferItem/webkitGetAsEntry) | 2026-12-27 |
| 6 | Kongtrol `internal/profileimport/profileimport.go`, `refs.go`, `refs_disk.go`; `internal/filepicker`; `internal/privops/ovpnconf.go` | 2026-12-27 |

## Findings

### Documented format

- `.visc` is the standard Viscosity connection bundle. It is a macOS bundle and therefore appears
  as a folder on Windows and Linux [1].
- The folder name ends in `.visc`; it contains an OpenVPN configuration named exactly
  **`config.conf`**. Every certificate, key or other file it references is in the folder and should
  be referenced locally, with no absolute paths [1].
- A bundle can contain Viscosity settings and custom scripts in addition to the OpenVPN material
  [1]. Advanced Viscosity directives use comments beginning `#viscosity` [2]. Kongtrol should not
  translate these into its own settings or run any included script.
- `.visz` is the compressed distribution counterpart: Spark Labs describes it as a compressed
  `.visc` in `.tar.gz` form [1]. It is a distinct container, **not required by issue #65**. Its path
  traversal, link and decompression rules should not be silently folded into the folder importer.

### Import boundary

The `.visc` importer can be deliberately small:

1. Validate that the selected root is a real, user-readable `.visc` directory.
2. Open exactly `config.conf` through the anchored unprivileged filesystem code, forcing the
   candidate type to OpenVPN rather than inferring WireGuard from `.conf`.
3. Resolve referenced certificates/keys relative to that bundle root and pass bytes through
   `profileimport.Resolve` to the existing `privops` sanitizer. The result is the same
   self-contained stored `.ovpn` as other imports [6].
4. Ignore unreferenced files, scripts and Viscosity preferences. Never execute a bundle file,
   install Viscosity, change a Viscosity setting or auto-connect because of bundle metadata.

`Refs.Disk` and `Locator` must be off. Absolute paths and `..` escaping the root are missing/invalid
references rather than reasons to read elsewhere. The new container path must never enter the
root-only `read-protected` elevation flow; failure with the user's own permissions gets a clear
"make a readable copy" hint.

The current base-name-only `Refs.Files` is safe only for a flat bundle with unique reference names.
The scanner should preserve normalized relative paths and resolve in the bundle filesystem. It
must not flatten arbitrary nested content into a map where `a/ca.crt` can overwrite `b/ca.crt` [6].
The documented common case is flat, but path-aware resolution is needed for robust hostile-input
handling.

### Proposed limits

Spark Labs gives no size/count limits. Reuse the existing validated OpenVPN limits unless real
fixtures show a need to change them:

- One 512 KiB `config.conf`; each referenced file at most 256 KiB; at most eight required reference
  files and 512 KiB aggregate referenced content, matching `profileimport.NewRefs` today [6].
- At most **1,024 enumerated entries**, depth **16**, 1,024-byte relative paths, and a bounded/cancel-
  able scan. Only referenced files need their contents read, so bundled scripts do not consume the
  reference-content budget. These enumeration ceilings are **proposed, no verificado** against a
  broad sample of real bundles.
- No archive decompression for `.visc`; reject a regular file merely named `.visc` and recommend
  selecting the folder. Treat `.visz` as unsupported with its own explanatory key until separately
  designed.

Native selection uses the existing one-at-a-time folder dialog. Browser directory selection exposes
relative paths [3][4], and drag/drop requires directory-entry traversal [5]. All supplied names are
untrusted; enforce canonical relative paths, duplicate/case-collision rejection and the same limits
in daemon code rather than relying on browser behaviour.

### Parity and preview

CLI and native-panel flows select the folder; browser flows upload the bounded relevant tree. The
Add sheet can show one candidate (default profile name from the bundle), missing references and the
ordinary credential requirement. `--check`/`check: true` performs the exact scan and validation but
writes nothing. Save uses `profileimport.Import`, so CLI and API keep identical accepted directives,
refusal reasons and 0600 self-contained output [6].

## Hostile and compatibility tests

- Minimal bundle with inline keys; flat external `ca`, `cert`, `key`, `tls-auth`/`tls-crypt`;
  username/password prompt requirement; Windows and macOS path casing.
- Missing `config.conf`, multiple case variants, a regular file/symlink named `.visc`, unreadable
  bundle and cancellation of the folder dialog.
- Absolute, `../`, backslash and symlink/junction references; replacement races; duplicate relative
  paths; same base name in different subdirectories.
- Included root/user scripts and plugin/hook directives: nothing executes and dangerous OpenVPN
  directives are refused by the existing sanitizer. `#viscosity` comments have no Kongtrol effect.
- Oversized config/reference, too many entries/references, deep traversal and a `.visz` input.
- Preview/check creates no files; save stores only the normalized OpenVPN profile, never scripts.

## Confidence

High for `.visc`/`.visz` structure and local-reference rule (vendor documentation). High for the
existing Kongtrol validation/storage path from code. Medium for handling uncommon nested bundles:
the vendor says files are local but does not publish a detailed filesystem grammar. Proposed scan
ceilings remain unmeasured.

## Open questions

- Obtain benign vendor-exported bundles from macOS and Windows to confirm whether any exporter uses
  nested reference paths or more than eight files.
- Decide the concise preview wording for ignored scripts/Viscosity-only preferences.
- Keep `.visz` explicitly out of #65 or schedule its own research/ADR; do not equate "zipped" in one
  vendor sentence with ZIP: the same official page defines the distribution format as tar.gz [1].

## Used by

- [ADR-0152](../adr/0152-import-viscosity-visc-folders.md)
