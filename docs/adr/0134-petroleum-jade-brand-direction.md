# ADR-0134: Petroleum and jade brand direction, one primary Kong

Status: Accepted (direction); production migration pending

Date: 2026-12-02

Decision-makers: project maintainer (owner)

## Context

The owner supplied a new primary Kong logo and illustrative variations, then reviewed
green, gold, blue-action, and petroleum/jade visual proposals. The exploratory icon
sheet contains different faces: these must not become production icon variants.

Owner decision: "me encanta, nos quedamos con petróleo + jade."
The panel and small-size examples are approved. The large dark-background treatments
(washed-out multicolor and flat jade silhouette) are explicitly rejected.

## Decision

- Base petroleum: `#0B2538`.
- Brand jade: `#009F82`.
- Luminous jade on dark: `#42D6AC`.
- Deep jade for text and filled actions on light: `#006B57`.
- Mineral light background: `#F4F7F5`.
- Derive every icon from the primary Kong face: preserve expression, features, and
  proportions; do not reuse the different faces in the reference icon sheet.
- Keep the arc and three nodes in the primary mark. Any compact face-only version
  requires small-size legibility testing and owner approval.
- Remove the exterior white image rectangle, not automatically the light face details.
  A negative-space single-ink version may be derived for light backgrounds; do not
  assume that inverting it produces an acceptable dark-background mark.
- Do not ship the rejected flat jade silhouette or the washed-out large dark logo.
  The approved small panel example is not approval of that treatment at all sizes.
- SVG masters must contain real vector geometry, not embedded raster images. Generate
  ICO and PNG derivatives from the approved master through the existing brand pipeline.
  Optimize raster illustrations for their delivery surface; keep appropriate social
  image fallbacks, meaningful alternative text and explicit dimensions.
- States retain words or symbols; shared jade hues never imply that an action button
  is evidence of a connected VPN.

## Scope and consequences

This records the approved direction, not a completed product migration. Existing CSS
tokens, shipped icons, installer artwork and SEO images remain unchanged. The previous
ADRs remain historical records; a production change must identify which decisions it
supersedes and update their status without rewriting their content.

Production work must define the remaining surface, border, hover, focus and semantic
tokens, reconstruct and approve a faithful master, and validate all affected surfaces
at their real sizes. Exploratory raster conversions are not production assets.

## Evidence

The preview was rendered in Edge; the indicated solid color pairs were checked using
the WCAG relative-luminance formula. This does not establish complete accessibility,
small-size suitability, or brand uniqueness.

Research: [Petroleum/jade brand evaluation](../research/2026-12-02-petroleum-jade-brand.md).
