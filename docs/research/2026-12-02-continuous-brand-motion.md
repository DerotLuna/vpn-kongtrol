# Continuous brand motion

Sources accessed 2026-12-02; cited by ADR-0143.

- [WCAG 2.2 Pause, Stop, Hide](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html):
  automatically moving content lasting over five seconds alongside other content
  needs a mechanism to pause, stop or hide it.
- [Three.js resource disposal](https://threejs.org/manual/pages/how-to-dispose-of-objects.html):
  geometries and materials require explicit disposal; renderers also need cleanup.
- [GSAP context](https://gsap.com/docs/v3/GSAP/gsap.context/): `revert()`
  cleans up animations in the context.

The control supplements, rather than replaces, the operating-system motion
preference. Tests and visual inspection do not constitute a complete audit.
