# ADR-0138: Preserve the raster Kong and use banner-based social cards

Version 1.0.0 · 2026-12-02

Status: Accepted direction · Date: 2026-12-02 · Decision-maker: project maintainer

## Context and Problem Statement

The owner rejected the full-color automatic trace, then the manual SVG proposal:
neither preserved the intended Kong satisfactorily. The provided head is a
307 × 260 PNG; the supplied "SVG" files embed raster images rather than path geometry.
The owner explicitly asked to keep the current logo/mascot, and replace the floating-logo
social card with the existing network banner or similar artwork and large readable copy.

## Decision Drivers

Preserve the chosen face rather than prioritize a filename extension. Keep the existing
petroleum/jade palette, product behavior and artwork. Explain Kongtrol in a social preview
without forcing readers to infer the product from a logo.

## Considered Options

1. Apply another automatic or manual reconstruction.
2. Label embedded PNGs as vector artwork.
3. Keep the current raster art and build localized banner-based social cards.

## Decision Outcome

Choose option 3:

- Keep `source/logo-head.png` unchanged. The generator recolors and removes only
  the exterior background; enclosed facial details stay opaque. Full-color web
  outputs are honestly PNG. Native large frames are resamples, not recovered detail.
- Reject both vector proposals; no new face, hand drawing or illustration replaces
  the existing logo, guardian or network banner. Monochrome masks and wordmark may
  use real path geometry. Remove the obsolete rejected full-color SVG outputs.
- Generate 1200 × 630 JPEG social cards from the existing recolored network banner,
  cropping its panel gutter and fading into petroleum before the large headline.
  Use the shared Space Grotesk and Inter outlines retained in `source/social-es.svg`
  and `source/social-en.svg`. Retain copy in their group labels. No system font or
  browser is needed by the normal Go generator.
- Show the product promise, reconnection, destination rules, kill switch, free/open-source
  status and supported desktop platforms. Copy describes existing features, not a new
  privacy or routing guarantee.
- ES keeps `/og-1200x630.jpg`; EN gets `/og-1200x630.en.jpg`. Open Graph,
  Twitter and the home application's JSON-LD choose the page's language. Add
  localized image alternatives and explicit JPEG type.

The owner chose this direction; that is not a claim of visual approval of the new export.

## Consequences

Partially supersedes ADR-0135's full-color SVG/master and previous social-card implementation.
Its palette, semantic roles, native margins, platform formats and other decisions remain.
The full-color mark cannot become resolution-independent without a new, approved vector
original. This limitation must not be hidden with an SVG wrapper.

## Confirmation

Tagged generator tests check facial-detail preservation and the banner/text composition.
Generator regeneration compared logo, mascot and network-banner hashes before/after:
unchanged. Landing SEO checks assert the correct image, type, alternative and copied asset
for all ten ES/EN pages. Visual exports are reviewed at full size and thumbnail size.

Change impact: no aplica to README and setup instructions: the current logo artwork, palette
and operating steps are unchanged by this follow-up. No aplica to CLI help/config, tray/wizard
behavior and dashboard operations: this follow-up only changes source-format documentation
and social cards/metadata. Generated command/configuration docs do not change.

## More Information

[Sources and format investigation](../research/2026-12-02-raster-fidelity-and-social-cards.md).
