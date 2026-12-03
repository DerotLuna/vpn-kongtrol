# ADR-0147: Header identity, original-face favicon and continuous download

Status: Accepted · Date: 2026-12-03 · Decision-makers: project maintainer (owner)

## Context

The owner requested the Kongtrol name and beta tag back in the header, more
professional controls, a recognizable favicon and no contrasting seam where
technical details meet the download artwork. They explicitly approved the
original face cropped only for the favicon.

## Decision

Keep the complete color symbol beside Kongtrol and beta at every viewport.
Use one filled download action, quiet GitHub and a destination-language link,
abbreviated only on phones. Retain contextual CTA visibility, mobile sharing,
build-time stars, section-preserving language links and scroll/focus behavior.
Use actual 44px targets without overlapping expanded pseudo-elements.

Generate dedicated 16/32/64px PNG favicons directly from a square crop of the
prepared original face. Do not redraw it, add a plate, or apply the crop to
native, tray, dashboard or application icons. Retire the old complete-mark
favicon and redirect its public URLs. Keep the source raster unchanged.

Give technical details and downloads the same petroleum background. Fade
the natural-proportion banner in at the top and out at the bottom, rather
than displaying its rectangular first row against a different background.
Keep the face free of controls and retain the light installation alternatives.
Do not add another animation or dependency.

This supersedes ADR-0142 only for the header and landing favicon, and ADR-0144
only for header presentation and the download artwork's entry.

## Verification and impact

Generator tests constrain the face crop to preserve original pixels and omit
the surrounding network. Landing checks cover static name/beta, all favicon
variants, responsive targets and layout, ES/EN and existing scroll/focus,
download, motion and no-JavaScript behavior. Inspect actual-size favicon,
header and section-boundary captures before publication.

Impact: brand_identity, landing_navigation, landing_astro and brand_motion.
README and SETUP: no aplica: product installation and feature descriptions
do not change. CLI, wizard, native tray, dashboard and configuration: no aplica:
their complete marks, generated outputs and behavior remain unchanged.

Research: [Header and micro-identity](../research/2026-12-03-header-micro-identity.md).
