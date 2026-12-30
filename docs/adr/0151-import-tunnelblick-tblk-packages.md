<img src="../../assets/brand/logo-kong-64.png" alt="VPN Kongtrol" width="48" align="left" />

# ADR-0151: Import Tunnelblick `.tblk` packages as inert OpenVPN candidates

Version 1.0.0 · 2026-12-27

Status: Proposed · Date: 2026-12-27 · Decision-makers: project maintainer

Addresses [GitHub issue #65](https://github.com/DerotLuna/vpn-kongtrol/issues/65), uses the shared
selection/batch semantics of [ADR-0150](0150-preview-and-select-provider-zip-archives.md) and
refines [ADR-0118](0118-check-the-file-before-saving.md). Research:
[Tunnelblick `.tblk` imports](../research/2026-12-27-tunnelblick-tblk-import.md).

## Context and Problem Statement

A Tunnelblick VPN Configuration is a folder, not an OpenVPN executable or a single configuration
file. It can contain one or several `.ovpn`/`.conf` files, certificates, keys, preferences and
scripts. Distributed and installed packages have different layouts, and distributed packages may
contain one nested `.tblk` level.

Tunnelblick scripts can run as root and its `Info.plist` can request replacement, sharing,
auto-connect and preferences. Importing the connection must not reproduce Tunnelblick installation
behaviour. Browser folder selection also supplies untrusted relative paths rather than native paths.

## Decision Drivers

- Support official flat, installed and one-level-nested layouts.
- Treat every candidate as OpenVPN, including `.conf` files.
- Reuse safe anchored reads and the existing sanitizer; never elevate for a package.
- Make scripts and package preferences inert while explaining omitted package-only behaviour.
- Preserve path identity between profiles and their referenced files.
- Share multi-candidate preview, selection and save semantics with ZIP imports.

## Considered Options

1. Convert/install the `.tblk` through Tunnelblick. This requires Tunnelblick, elevation and script
   trust, and would manage a different client's configuration rather than a Kongtrol profile.
2. Support only installed `Contents/Resources` layouts. This excludes the documented distribution
   form and nested collections.
3. **Chosen:** scan supported folder layouts as inert OpenVPN candidates and pass selected bytes and
   referenced files through `profileimport`.
4. Recursively accept arbitrary nesting and every referenced path. This adds avoidable traversal
   complexity and exceeds Tunnelblick's own one-level nesting contract.

## Decision Outcome

Chosen: option 3.

### Recognized layouts and candidates

- **Distributed/flat:** `.ovpn` and `.conf` files in the selected `.tblk`, including files in its
  ordinary subfolders, plus one nested `.tblk` level. Nested packages are enumerated independently;
  deeper `.tblk` nesting is refused with the offending relative path.
- **Installed:** configurations under `Contents/Resources`; optional `Contents/Info.plist` is not a
  candidate. A distributed optional root `Info.plist` is likewise ignored.
- Every candidate is forced to OpenVPN validation regardless of extension or generic content
  detection. Empty packages and packages without a supported candidate get a translated error.
- For a package with one direct candidate, the suggested name comes from that `.tblk`; with several,
  it comes from each configuration filename. Nested relative path components disambiguate suggested
  names before the normal profile-name checks.

Candidate metadata, search, pagination, multi-selection, all-validation-before-commit and per-item
I/O results follow ADR-0150. The 100-profile selection ceiling applies even though a package may
contain at most 64 candidates.

### Inert scripts and preferences

The scanner reads only candidates and files they reference. It never executes or persistently
stores package scripts, binaries, `Info.plist` or other unreferenced content. OpenVPN script,
plugin and hook directives inside a candidate are still refused by
`privops.SanitizeOpenVPNConfig`.

Package preferences never overwrite a Kongtrol profile, set sharing, change settings or trigger a
connection. If scripts or recognized Tunnelblick-only preferences are present, the preview
shows one package-level note: package-only scripts/settings were omitted and the user should review
the resulting Kongtrol DNS/kill-switch settings. The note contains paths or counts, never file
contents.

### Safe disk and browser sources

On disk, the selected root must be a real user-readable `.tblk` directory. Traversal and reference
reads use the anchored `os.Root`/`openat` + `O_NOFOLLOW` mechanisms, regular-file checks and
before/after identity checks already used by `profileimport`. Links, junctions, reparse points,
devices and non-regular files are refused. Root-only packages never enter the protected-file helper
or OS elevation flow; the hint asks for a user-readable copy.

For an installed candidate, references resolve from its `Resources` directory. For a distributed
candidate, they resolve from the candidate's containing directory inside its own `.tblk` package.
References cannot leave that candidate reference root or use absolute paths. `Refs.Disk`, outside-folder PEM reads
and `Locator` are disabled. Path-aware lookup prevents two sibling `ca.crt` files from being
flattened into one base-name map.

The native panel uses the existing one-at-a-time folder picker and abort semantics. Browser folder
selection uses `webkitdirectory`; drag/drop traverses `webkitGetAsEntry()` and drains every directory
reader batch. Browser paths are treated as hostile input: canonical slash-separated relative paths,
no traversal/absolute/backslash/NUL components, and duplicate/case-collision rejection. The daemon,
not the browser, enforces all limits and validation.

### Limits

- **64 candidates**, **1,024 visited entries**, depth **16**, path length **1,024 bytes**.
- Only one nested `.tblk` configuration level, independent of the general depth ceiling.
- Existing 512 KiB per configuration and 256 KiB per referenced file.
- **16 MiB aggregate actual bytes** for candidate configurations plus referenced files in one
  session; at most **20 MiB** for its raw/multipart browser transport, including metadata.
- At most 100 selected profiles per save, shared with ADR-0150.
- Traversal and reads are context-cancellable; sessions retain no package after expiry/cancel.

These are product safety ceilings, not claimed Tunnelblick limits. Real exported fixtures may lead
to a later superseding ADR if a legitimate package cannot fit.

### CLI and check flow

`kongtrol profile import <folder.tblk>` uses the same `--list`, `--search`, repeatable `--select`,
`--check` and `--create` flow as ADR-0150. One candidate is implicit; multiple candidates require
selection. A check creates no profile, config, folder or persistent package copy. Save reopens and
revalidates native sources, or revalidates the authenticated browser session, before calling the
existing single-profile importer for each selected item.

## Consequences

- Good: users can migrate distributed or installed Tunnelblick connections without installing or
  running Tunnelblick content.
- Good: multiple profiles retain independent certificates and consistent CLI/panel errors.
- Trade-off: references relying on files outside their own package must be made self-contained first.
- Trade-off: Tunnelblick-specific DNS behaviour and lifecycle scripts are not migrated; the preview
  explicitly directs the user to Kongtrol's supported settings.

## Confirmation

- Fixtures for flat single/multiple, installed `Contents/Resources`, one nested level, deeper
  nesting, empty packages and official naming behaviour.
- Disk tests for links/junctions/reparse points, path traversal, absolute references, replacement
  races, unreadable roots and cancellation. No test may invoke a bundled script.
- Browser tests for hostile relative paths, case/duplicate collisions and directory reader batches
  larger than 100 entries.
- Same-base-name reference isolation, missing references, OpenVPN hook refusal, inert `Info.plist`
  auto-connect/replacement preferences and the package-level omission note.
- Limit, aggregate-size, preview-without-writes, selection, batch validation and per-item I/O tests.
- CLI help/generated docs, API/security documentation and the landing guide in ES/EN explain package
  selection, omitted scripts/preferences and the actual limits.
- Cross-platform manual fixtures exported by Tunnelblick, including macOS installed and distributed
  packages. Historical provider variations are **no verificado** until collected.

The ADR can move to Accepted when the implementation and these checks pass.

## More Information

- [Research with Tunnelblick and browser primary sources](../research/2026-12-27-tunnelblick-tblk-import.md)
- [ADR-0105: referenced files inlined at import](0105-import-ovpn-with-referenced-files.md)
- [ADR-0150: shared multi-selection and commit contract](0150-preview-and-select-provider-zip-archives.md)
