# ADR-0143: Continuous brand motion with a global control

Status: Superseded by ADR-0144 · Date: 2026-12-02 · Decision-makers: project maintainer (owner)

## Context

The owner requested continuous, more varied brand motion, a larger guardian and
a shorter, less uniform download section. They selected one discrete control
for all page animations rather than separate controls.

## Decision

The guardian, download artwork and attach example loop. One localized control
stops CSS and GSAP motion and the decorative Three.js route field; it also
disables Lenis. The choice is stored locally. Reduced motion is respected and
the illustrations remain legible without JavaScript. GSAP and the 3D field
stop offscreen or in hidden tabs; data saver skips those enhancements.
The WebGL field is lazy and has a static CSS fallback. Its shapes are purely
decorative, never addresses or visitor traffic.

The larger guardian preserves its proportions but is displayed beyond the
335-pixel source: that adds no image detail. The download lead overlays the
wide banner, which fades into petroleum; alternatives and help sit on mineral,
and technical instructions remain available in native disclosures.

## Consequences

Three.js adds a separately loaded bundle and uses WebGL only when the field is
visible. GPU resources are disposed when the effect is removed. Browser tests
cover the loop, control and live reduced-motion change; they are not a full
accessibility audit. The original guardian's limited resolution remains visible
at large sizes until a higher-resolution source is available.

Research: [Continuous brand motion](../research/2026-12-02-continuous-brand-motion.md).
