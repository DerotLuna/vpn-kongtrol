# Provider diagram layout

Sources accessed 2026-12-03; cited by ADR-0146.

- Modern Web Guidance `css-layout` and `html`, retrieved with
  `npx.cmd -y modern-web-guidance@latest retrieve "css-layout,html"`:
  use Grid for a two-dimensional relationship, intrinsic tracks and
  `minmax(0, ...)` to prevent content overflow. Preserve DOM reading order
  when changing from side-by-side to stacked presentation.
- [MDN: CSS Grid layout](https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_grid_layout):
  the two input lanes and hub are a layout problem, not an interactive graph.
  Native CSS needs no diagram library or client-side measurement.
- [HTML Standard: details](https://html.spec.whatwg.org/multipage/interactive-elements.html#the-details-element):
  retain details/summary for optional compatibility information with native
  keyboard behavior and no JavaScript requirement.
- Local source `landing/src/components/sections/Providers.tsx`: preserve the
  ATTACH/DIRECT membership and per-OS table. The new presentation must not
  imply automatic reconnection for every provider.
- Owner-approved petroleum/jade roles: `assets/brand/palette.css`.
  Reuse semantic surface/text/signal tokens rather than inventing a palette.

The owner selected a visual input-to-hub diagram and rejected another
text-column treatment. The resulting static composition uses semantic text
for every relationship; connecting lines merely reinforce it visually.
