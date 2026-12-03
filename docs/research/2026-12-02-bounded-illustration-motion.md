# Bounded illustration motion

Sources accessed 2026-12-02; cited by ADR-0141.

- [WCAG 2.2 Pause, Stop, Hide](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html):
  automatic moving content alongside other content needs a control when it lasts
  more than five seconds. This exception does not apply to auto-updating information.
- [Astro images](https://docs.astro.build/en/guides/images/): `Picture` can
  generate responsive image formats with a fallback.

The banner and guardian are decorative animations, not live traffic data. Short
sequences and reduced-motion fallbacks are a design choice; automated checks are
not an exhaustive accessibility audit.
