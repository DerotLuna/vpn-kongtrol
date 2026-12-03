# Petroleum/jade brand evaluation

Date: 2026-12-02

Supports [ADR-0134](../adr/0134-petroleum-jade-brand-direction.md).

## Sources

Accessed 2026-12-02:

- W3C, text contrast: https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html
- W3C, non-text contrast: https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html
- W3C, use of color: https://www.w3.org/WAI/WCAG22/Understanding/use-of-color.html
- Repository baseline: `DESIGN.md`, `web/ui/src/theme/tokens.css`,
  `landing/src/index.css`, ADR-0066 and ADR-0069.
- Owner-supplied primary logo and brand exploration, reviewed in this session.

## Findings

Solid pairs calculated with the WCAG sRGB relative-luminance formula:

| Foreground | Background | Contrast |
|---|---|---|
| Petroleum `#0B2538` | Luminous jade `#42D6AC` | 8.57:1 |
| Deep jade `#006B57` | Mineral `#F4F7F5` | 6.01:1 |
| Brand jade `#009F82` | White `#FFFFFF` | 3.34:1 |
| Petroleum `#0B2538` | Mineral `#F4F7F5` | 14.57:1 |

Brand jade is unsuitable for normal text on white. These values do not validate
alpha washes, focus outlines, all controls, all semantic colors or full pages.

The previews use raster recoloring and exterior-background removal from the supplied
primary image. They preserve the source face, but have edge and optical limitations.
They are not vectors or approved production masters.

The owner accepted the petroleum/jade palette, panel examples and small-size examples;
they rejected the washed-out large dark logo and flat jade silhouette. A treatment
that looks acceptable as a small panel mark is not necessarily acceptable enlarged.

Color harmony is a design assessment endorsed by the owner, not a mathematical proof.
Distinctiveness against other brands and production vector fidelity remain unverified.
