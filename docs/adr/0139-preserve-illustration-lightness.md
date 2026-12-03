# ADR-0139: Preserve illustration lightness when grading petroleum and jade

Version 1.0.0 · 2026-12-02

Status: Accepted implementation direction · Date: 2026-12-02

## Context and Problem Statement

The owner found the recolored banner's aura blotchy compared with the original.
The old RGB threshold branches discarded channel information and changed lightness;
nearby source colors could collapse to one output or jump across a threshold.
The social-card fade also dimmed the lower network prematurely.

The owner additionally requested "Kongtrol" instead of "control" and clarified that
the headline is one sentence, not two sentences separated by a period.
The supplied banner also contains a rounded white frame. The owner requested straight
image corners and no pale rim, with any rounding applied only where the image is used.

## Decision Outcome

- Keep the original raster drawings and the primary logo unchanged. Correct only the
  banner/guardian color grade; do not blur, trace, redraw or add a new glow texture.
- Use the already-resolved `go-colorful` version's OKLCH conversions. Apply a continuous
  piecewise-linear hue mapping into the approved petroleum/jade family, retaining L.
  If the result is outside sRGB, reduce chroma at fixed L/hue with bounded bisection,
  rather than clipping its RGB channels and flattening highlights.
- Retain alpha and neutral whites. Keep bright node centers, luminous rims and the
  original separation between shadows, bloom and highlights.
- Delay the OG fade until below the main connections; finish it before the unchanged
  text-safe region. ES/EN use the same illustration treatment.
- Crop the supplied banner inside its rounded matte to a full-bleed, opaque rectangle
  at native resolution. Preserve the hair and all six destination nodes. Consumers
  may round their container with CSS; the image itself must not encode that decision.
  Remove the former OG frame-removal crop so the banner is not cropped twice, and
  retain its aspect ratio. Responsive derivatives stop at the cropped master width.
- Increase OG JPEG encoding quality without calling interpolation "high definition".
  The owner confirmed no larger original is available: genuine new detail would require
  a separately reviewed reconstruction, not another automatic trace or an enlarged PNG.
- Render "Todas tus VPN" / "bajo tu Kongtrol." and "All your VPNs" /
  "under your Kongtrol.", with one final period and no sentence restart on the second line.
  This follows the established brand wordplay; localized image alternatives match.

This refines ADR-0138; it does not introduce another face, palette, font or product claim.
The interpolation stops and fade placement are design judgments, not perceptual standards.
`go-colorful` was already a transitive dependency at the same version; it becomes direct
for this build-tagged generator, with no new module/version or checksum.

## Confirmation and Impact

Focused tests check perceived-lightness drift, retained alpha and a smooth glow ramp
that the former one-channel branch collapsed, plus opaque banner edges without pale matte.
Compare original/before/after images
and check ES/EN cards at full and thumbnail size. No increased source resolution is claimed.

Change impact: no aplica to README/setup operating instructions, CLI/config docs,
dashboard, native tray and installers: the primary logo, icons, UI roles and behavior
are unchanged. Landing responsive illustration formats and social exports regenerate.
No new outbound call or runtime feature is introduced.

## Sources

[Investigation and color-space sources](../research/2026-12-02-illustration-glow.md).
