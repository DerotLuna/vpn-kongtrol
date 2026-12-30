<img src="../../assets/brand/logo-kong-64.png" alt="VPN Kongtrol" width="48" align="left" />

# ADR-0152: Import one OpenVPN profile from a Viscosity `.visc` folder

Version 1.0.0 · 2026-12-27

Status: Proposed · Date: 2026-12-27 · Decision-makers: project maintainer

Addresses [GitHub issue #65](https://github.com/DerotLuna/vpn-kongtrol/issues/65) and refines
[ADR-0118](0118-check-the-file-before-saving.md). Research:
[Viscosity `.visc` imports](../research/2026-12-27-viscosity-visc-import.md).

## Context and Problem Statement

Viscosity exports a standard connection as a `.visc` folder containing `config.conf`, its referenced
certificates/keys and optional Viscosity settings/scripts. The generic importer would otherwise
classify `.conf` by content and cannot receive a native folder through the existing file picker.
Viscosity also documents `.visz`, a tar.gz-compressed bundle, which has a different threat model and
is outside issue #65.

## Decision Drivers

- Follow the vendor's simple `config.conf` + local-files contract.
- Keep OpenVPN validation and stored output identical to ordinary imports.
- Never execute scripts, import Viscosity settings or elevate to read a bundle.
- Support native folder selection and browser directory/drop flows safely.
- Avoid silently expanding scope to `.visz` or generic nested archives.

## Considered Options

1. Ask users to open the bundle and choose `config.conf`. This works for some flat bundles but loses
   the folder context in browser/native selection and gives no format-specific guidance.
2. **Chosen:** recognize the `.visc` folder, resolve its local references and import one OpenVPN
   candidate through the existing path.
3. Add `.visz` at the same time by treating it as ZIP. This contradicts the vendor's tar.gz format
   and would introduce unreviewed archive/link risks.
4. Translate Viscosity preferences and scripts into Kongtrol behaviour. There is no safe general
   mapping and scripts must remain inert.

## Decision Outcome

Chosen: option 2.

### Candidate and validation

The selected root must be a real directory whose name ends in `.visc`, with exactly one canonical
root file named `config.conf` in that exact spelling. A regular file/symlink named `.visc`, missing
or duplicate/case-variant configs and unsupported `.visz` receive distinct translated hints.

`config.conf` is forced to OpenVPN validation. The suggested profile name comes from the bundle
name. `profileimport.Resolve` inlines referenced files and `profileimport.Import` stores the normal
0600 self-contained OpenVPN profile. No second validator or persistent `.visc` representation is
introduced.

Only referenced files are read. Unreferenced files, custom scripts, Viscosity settings and
`#viscosity` comments do not create Kongtrol settings or actions. If scripts/preferences are
present, one preview note says they were omitted and directs the user to review Kongtrol's supported
connection/security settings. Candidate directives for OpenVPN hooks/plugins remain refusals.

### Reads and limits

Disk reads use the existing anchored, no-follow, regular-file and identity-checked mechanisms.
References resolve relative to the bundle root using path-aware lookup. Absolute paths and `..`
that leave the root are refused; `Refs.Disk`, outside-folder PEM exceptions and `Locator` are off.
The container never enters root-only protected reads or the elevated helper. Unreadable content
gets a "make a user-readable copy" hint.

- `config.conf`: existing **512 KiB** maximum.
- References: existing **8 files**, **256 KiB each**, **512 KiB aggregate**.
- Enumeration: **1,024 entries**, depth **16**, relative path **1,024 bytes**.
- Raw/multipart browser folder transport: **4 MiB**, including path metadata; actual content still
  obeys the tighter limits above.

The enumeration/transport ceilings are proposed product bounds, not vendor-published limits. The
scan reads only reference targets, not every certificate-looking or executable file.

### CLI, panel and review

`kongtrol profile import <folder.visc> [--check] [--create]` follows the existing single-profile
command; extra manual certificate arguments are unnecessary because the bundle supplies its files.
The native panel uses the existing folder picker. Browser selection uses `webkitdirectory`, drops
use directory-entry traversal, and the daemon validates all supplied paths, duplicates and limits.

Choosing the folder immediately runs the ADR-0118 review with proposed name, OpenVPN type, included
and missing references, credential requirement and `exists`. Check writes nothing and never offers
elevation. Both save buttons retain their current behaviour; save repeats every check before the
ordinary importer writes anything.

## Consequences

- Good: the common Viscosity export needs no manual extraction and produces the same portable
  OpenVPN profile as other imports.
- Good: scripts and Viscosity-only preferences cannot acquire Kongtrol or operating-system effects.
- Trade-off: a bundle depending on outside paths or more than the existing reference ceilings must
  be made self-contained or handled by a later decision.
- `.visz` gets a clear unsupported-format path and requires separate research/ADR before support.

## Confirmation

- Fixtures for inline and external keys/certificates, exact `config.conf`, missing/duplicate/case
  variants, regular-file/symlink roots, `.visz`, credentials and name conflicts.
- Traversal, absolute/backslash references, link/junction/reparse-point and replacement-race tests;
  no protected read or helper call is possible.
- Same-base-name files in different subdirectories cannot be mixed; valid references are inlined.
- Scripts/preferences have no effects and produce the preview note; OpenVPN hooks remain refused.
- Entry/depth/path/content/transport ceilings, cancellation and check-without-writes tests.
- Browser directory and drag/drop tests, including multiple directory-reader batches.
- CLI help/generated docs, API/security documentation and the landing guide in ES/EN explain folder
  selection, omitted Viscosity behaviour and the separate unsupported `.visz` format.
- Manual imports of real macOS and Windows Viscosity exports. More than eight references or nested
  exporter layouts are **no verificado** until those fixtures are available.

The ADR can move to Accepted when the implementation and these checks pass.

## More Information

- [Research with Spark Labs and browser primary sources](../research/2026-12-27-viscosity-visc-import.md)
- [ADR-0105: referenced OpenVPN files](0105-import-ovpn-with-referenced-files.md)
- [ADR-0151: related Tunnelblick folder handling](0151-import-tunnelblick-tblk-packages.md)
