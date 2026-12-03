# ADR-0141: Light guardian and bounded illustrated download section

Status: Superseded by ADR-0143 · Date: 2026-12-02 · Decision-makers: project maintainer (owner)

## Context

The owner requested a light guardian section, the network banner behind the
download section, no pause buttons or illustrative-network label, and a distinct
attach example where Kong appears after the VPN connects.

## Decision

The guardian keeps its own light background. The dark download section uses the
banner at its original proportions with a dark backing and gradient behind the
controls. Connection pulses and binary digits are decorative, not visitor data.
The attach demo is a separate short connection sequence, not a second guardian.

Lazy GSAP illustration motion ends within 4.5 seconds and pauses offscreen or
in hidden tabs; reduced motion and save-data retain the static artwork. The CSS
attach sequence finishes in four seconds and has a static reduced-motion/no-JS
state. The automatic decoration does not require the former pause controls.
Three.js and its floating address labels, parallax and dragging are removed.
Lenis remains for desktop scrolling.

## Consequences and confirmation

The banner is a wide source image: it remains intact at the top and the dark
background continues below rather than stretching or inventing detail.
Browser checks exercise desktop and mobile, static and reduced-motion fallbacks,
bounded motion and the timing of Kong's appearance. No production deployment or
exhaustive accessibility audit is implied.

Research: [Bounded illustration motion](../research/2026-12-02-bounded-illustration-motion.md).
