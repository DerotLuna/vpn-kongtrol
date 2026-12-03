<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# ADR-0137: Progressive guardian and download network motion

Version 1.0.0 · 2026-12-02

Status: Superseded by ADR-0141 · Date: 2026-12-02 · Decision-makers: project maintainer (owner)

## Context and Problem Statement

The owner requested breathing guardian artwork and an animated download network
using GSAP, Lenis and Three.js, with falling numbers, IPs/URLs and movable nodes.

## Decision Drivers

Expressive approved artwork, explicit visitor control, accessibility and no traffic
collection or permanently running offscreen GPU work.

## Considered Options

1. Static illustrations only.
2. Always-on animation and full-page smooth scrolling.
3. Lazy local motion with pause, reduced-motion and static fallbacks.

## Decision Outcome

Choose option 3:

- Keep optimized static artwork and meaningful text in the HTML.
- Lazy GSAP provides breathing, attached node pulses and connection flow.
- Lazy Three.js enhances only the visible download island: fictional TEST-NET
  addresses, `.example` domains, falling digits, parallax and desktop node drag.
  This is not a representation or collection of visitor traffic.
- Bound rendering to 30fps and pixel ratio 1.5. Pause offscreen/hidden-tab work.
  Pausing or reducing motion disposes GPU resources; missing WebGL/import
  failures leave static content.
- Provide localized pause controls. Honor live reduced-motion changes and
  save-data. Lenis applies only to fine-pointer desktop wheel scrolling, with
  bounded RAF activity; native anchors and touch scrolling remain.
- Reuse geometry/materials where practical and dispose owned resources.
  Continuous animation belongs to illustrations, not product controls.

## Consequences

Expressive brand imagery is now permitted; product UI stays quiet.
No telemetry, external assets, visitor IP lookup or real connection data is added.
The CLI/config/wizard are unaffected; this is marketing presentation, not a new
VPN capability.

## Confirmation

Browser checks cover reachable draggable nodes, pause/disposal, live reduced-motion
changes, mobile, static no-JS reading and no third-party requests.

## More Information

Research: [Implementation sources](../research/2026-12-02-astro-brand-motion.md).
