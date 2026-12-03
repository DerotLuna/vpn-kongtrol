<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# ADR-0135: One primary Kong and shared petroleum/jade roles

Version 1.0.0 · 2026-12-02

Status: Partially superseded by [ADR-0138](0138-raster-fidelity-and-banner-social-cards.md) (full-color artwork/formats and social cards) and ADR-0140 (compact color icons) · Date: 2026-12-02 · Decision-makers: project maintainer (owner)

## Context and Problem Statement

ADR-0134 records the owner's approved direction and rejected dark treatments.
The product previously used gold and separate line-art/solid artwork.

## Decision Drivers

Preserve the approved face, harmonize product surfaces and keep readable semantic
states. Formats must suit their consumer without separate artwork drifting.

## Considered Options

1. Keep gold and the former artwork.
2. Recolor independent icon faces.
3. Derive all variants from the approved primary and share color roles.

## Decision Outcome

Choose option 3:

- `assets/brand/source/logo-kong.svg` is a layered, path-based trace of the
  approved primary reference, retained beside it as provenance. Every icon keeps
  that face, expression, arc and three nodes. It is not an embedded bitmap.
- Light/dark web marks use the same paths; dark adds a restrained perimeter,
  never a washed-out recoloring or flat jade face.
- Negative-space tray/favicons derive from the same master. Platform tint,
  badges and plate margins remain. App icons and installer images now use the
  full-color primary on petroleum; small ICO frames remain plateless.
- `assets/brand/palette.css` defines shared landing/dashboard/flyout roles.
  Petroleum `#0B2538`, decorative jade `#009F82`, luminous `#42D6AC`,
  deep `#006B57` and mineral `#F4F7F5` anchor the palette.
- Accessible text/fill, hover, outline, soft-state and inverse-notice derivatives
  replace the former gold roles. Connected uses jade with a word/icon; jade
  decoration or a connect button never implies a live tunnel.
- SVG is preferred for logos; generated PNG/ICO for OS consumers and JPEG for
  social cards. Supplied marketing illustrations stay raster, with Astro
  AVIF/WebP/PNG delivery and no guardian upscaling.

## Consequences

Supersedes ADR-0051's separate size-dependent artwork and the gold palette in
ADR-0066/0069. Refines artwork/size/color portions of ADR-0047, ADR-0052,
ADR-0060 and ADR-0070. Product name, platform geometry, terminal layout,
one landing theme, dashboard themes and native tray behavior remain.
ADR-0134's approved direction remains valid; this implements it.

## Confirmation

Tagged generator tests validate layered rendering and transparent exterior.
`go test ./assets` verifies native icon/badge encoding. `check:palette` verifies
WCAG text, controls, composite states and inverse-notice contrast. CLI/wizard use
the same dark roles, retain amber caution and preserve plain/no-color output.
Real dashboard
component fixtures inspect both themes; they are not daemon integration tests.

No trademark search or claim of exclusive brand uniqueness is made.

## More Information

Change impact: no aplica to API/configuration, provider automation, diagnostic behavior,
or historical tray lifecycle ADRs: this work changes their artwork/colors, not operations.
Installer/helper lifecycle edits already present in the worktree are outside this work.

Research: [Implementation sources](../research/2026-12-02-astro-brand-motion.md).
