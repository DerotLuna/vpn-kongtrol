<img src="../../assets/brand/logo-kong-64.png" alt="VPN Kongtrol" width="48" align="left" />

# ADR-0150: Preview and select profiles from provider ZIP archives

Version 1.0.0 · 2026-12-27

Status: Proposed · Date: 2026-12-27 · Decision-makers: project maintainer

Addresses [GitHub issue #65](https://github.com/DerotLuna/vpn-kongtrol/issues/65) and refines
[ADR-0118](0118-check-the-file-before-saving.md) for multi-profile containers. Research:
[Provider ZIP imports](../research/2026-12-27-provider-zip-import.md).

## Context and Problem Statement

Providers distribute archives containing thousands of WireGuard and OpenVPN configurations. The
current importer accepts one `.conf`/`.ovpn`, its dashboard request is limited to 2 MiB and its
response represents one profile. The measured NordVPN archive is 69,385,186 bytes with 30,720
entries, so extracting everything, importing everything or inlining the archive in the existing
JSON request are not viable designs.

Archive names are attacker-controlled even when the user chose the archive. Traversal, absolute
paths, links, duplicate paths, malformed ZIP64 and decompression bombs must not turn an import into
a filesystem write, an unbounded allocation or execution of bundled material.

## Decision Drivers

- Support real provider archives while reading only the configurations the user selects.
- Review before saving, with exactly the existing `privops` validation for each profile.
- Never extract the archive tree, execute an entry or use the elevated helper to read it.
- Preserve relative paths when resolving each OpenVPN profile's certificates and keys.
- Bound memory, entries, output, concurrent work and session lifetime.
- Keep CLI and panel behaviour equivalent, including large searchable lists and partial I/O failure.

## Considered Options

1. Extract the archive to a temporary directory and import paths from it. This adds Zip Slip and
   temporary-key exposure risks and performs work for entries nobody selected.
2. Parse the central directory in TypeScript, then upload selected entries. It avoids a large
   upload but introduces a second container implementation and a browser dependency.
3. **Chosen:** upload the bounded archive once to an unprivileged, in-memory daemon import session;
   enumerate in Go, then inflate only selected entries.
4. Import every valid entry automatically. The official Android client is a precedent, but it does
   not fit Kongtrol's review-first flow or a 30,720-entry archive.

## Decision Outcome

Chosen: option 3.

### Container boundary and preview

A container adapter produces candidates with an opaque session-local ID, normalized relative path,
suggested profile name, type and declared size. Enumeration validates archive structure and paths;
it does not inflate every configuration. Selecting candidates runs the full existing import check
on those entries, including references and name conflicts. Saving runs all checks again.

`profileimport.Import` remains the only final WireGuard/OpenVPN validator and stored-profile writer.
The archive adapter never implements protocol rules and never persists a profile itself.

Native file selection and CLI open the user-readable archive directly with the user's permissions.
Browser upload uses a bounded raw/multipart body, not base64 JSON. The server holds the archive in
an authenticated, in-memory session for selection and repeated preview. Sessions have at least 128
bits of unguessable ID entropy, are bound to the authenticated client, expire after 10 minutes of
inactivity and are discarded on cancel, daemon stop or successful save. IDs and archive bytes are
never logged or audited.

At most two archive sessions may coexist globally and one archive enumeration/inflation operation
may run at a time; excess work receives a translated busy response. A new upload from the same
client replaces its previous session. Thus raw archive storage is capped at 256 MiB, in addition to
the separately bounded selected read. Cancellation stops waiting and further reads; it must also
close every opened entry.

### Limits

- Compressed archive: **128 MiB**.
- **65,536 total entries**, including directories; **32,768 `.conf`/`.ovpn` candidates**.
- Relative path: at most **1,024 bytes**, at most **16 components**.
- Selection: **1–100 profiles**, at most **16 MiB of uncompressed configuration bytes**.
- Existing per-profile limits remain: 512 KiB configuration, at most eight referenced files,
  256 KiB each and the existing aggregate reference ceiling.
- Only Store and Deflate are accepted. Encryption, unsupported methods, malformed ZIP64 and nested
  archive processing are refused.

Declared uncompressed sizes are hints only. Every selected entry is read through a limit+1 reader,
with the 16 MiB selection budget enforced across actual bytes read. Read to EOF so CRC failures are
observed. Byte ceilings, rather than a compression-ratio heuristic, are the primary bomb defence.

### Path and reference rules

Reject any file entry that is not a canonical, unrooted slash-separated path; any empty, `.` or
`..` component; absolute/drive/UNC paths; backslashes; NUL; invalid duplicate normalization; and
non-regular or link-like modes. Application checks are mandatory and do not depend on Go's optional
`zipinsecurepath` behaviour. Reject duplicate and case-colliding lookup paths.

No archive entry is extracted. Selected configuration bytes are read in memory. OpenVPN references
use a path-aware virtual source anchored at the candidate's directory inside the archive. They
cannot escape the archive or borrow a same-named file from another directory. `Refs.Disk`, outside
PEM reads, `Locator` and root-only protected reads are disabled for archive candidates.

The shared reference-resolution change must preserve existing flat-file behaviour while removing
the base-name-only assumption for containers.

### Selection and save semantics

The Add sheet provides searchable, paginated candidate rows, protocol/type, validation state and a
multi-select summary. A candidate with errors remains visible with its translated "what to do"
line. Save is enabled only after every selected candidate passes the current check. No content is
shown in the preview.

CLI extends `kongtrol profile import <archive>` with `--list`, optional `--search` and repeatable
`--select <relative-path>`. One candidate is selected implicitly; several require explicit
selection. `--check` validates the selection without saving. `--create` creates the selected
profiles. `--json` returns the same candidate/per-profile result model as the panel.

Before writing, the daemon validates the whole selection, profile names/references and requested
overwrite decisions. Any validation failure blocks the entire save. The commit is **not claimed to
be filesystem-atomic**: an unexpected I/O failure can leave earlier items committed. The response
therefore carries one result per selected profile and the CLI exits non-zero if any item failed.
Successful changes emit one `changed` notification after the batch. Credentials remain per profile
and in the OS keychain under the existing rules.

All new errors have ES/EN messages and actionable limits (archive too large, too many entries,
unsafe path, ambiguous path, expired session, busy importer). Existing import refusal keys are
reused unchanged for candidate content.

## Consequences

- Good: the measured Nord archive fits; listing does not inflate thousands of secrets and only the
  selected profiles enter the normal importer.
- Good: one Go implementation serves native and browser flows and cannot write archive paths.
- Good: explicit per-item commit results avoid a false atomicity guarantee.
- Trade-off: a browser upload can occupy 128 MiB until selection finishes; the session count,
  lifetime and operation semaphore make that cost explicit.
- Trade-off: a client that lets a session expire must choose the archive again.
- The current 2 MiB single-file JSON route remains valid; container transport has its own ceilings.

## Confirmation

Implementation requires:

- Unit/fuzz tests for every path rule, duplicate/case collision, ZIP64, unsupported/encrypted
  methods, truncation, bad CRC, false declared size and nested archives.
- A synthetic Nord-shaped archive with 30,720 entries: enumeration respects the caps and does not
  read configuration bodies. Benchmark memory and elapsed time on Windows, macOS and Linux.
- Decompression-bomb, aggregate-budget, session expiration/eviction, cancellation and concurrent
  upload tests proving global memory and operation bounds.
- Two candidates with the same base names but different referenced keys; no cross-contamination.
- API/CLI tests for list/search/select/check, mixed valid candidates, duplicate names, all-validation
  before commit and injected I/O failure with accurate per-item results.
- Panel tests for search, pagination, selection, expired sessions and no secret content in errors.
- CLI help/generated docs, `docs/API.md`, `docs/SECURITY.md`, `AGENTS.md`, `configs/example.yaml`
  where applicable, and the landing guide in ES/EN describe the actual supported flow and limits.
- Manual import of a real Nord archive and smaller provider WireGuard/OpenVPN archives. Provider
  coverage beyond the measured Nord index is **no verificado** until those fixtures run.

The ADR can move to Accepted when the implementation and these checks pass.

## More Information

- [Research with primary sources and hostile-test inventory](../research/2026-12-27-provider-zip-import.md)
- [ADR-0105: referenced OpenVPN files](0105-import-ovpn-with-referenced-files.md)
- [ADR-0112: bounded outside-file discovery](0112-find-a-dropped-ovpns-files-automatically.md)
- [ADR-0151: Tunnelblick packages](0151-import-tunnelblick-tblk-packages.md)
