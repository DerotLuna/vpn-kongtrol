# Terminal guardian and footer layout

Accessed 2026-12-03.

- [MDN position](https://developer.mozilla.org/en-US/docs/Web/CSS/position)
  documents sticky positioning within its scrolling container. Keeping the
  guardian and terminal in the same sticky wrapper preserves their alignment.
- [MDN linear-gradient](https://developer.mozilla.org/en-US/docs/Web/CSS/gradient/linear-gradient)
  describes color stops for gradual transitions. The transition remains
  decorative and needs no JavaScript.
- The previous footer in commit `79c265c` provides the original Kongtrol and
  Legal columns requested by the owner. Its natural-flow mobile layout is
  retained instead of clipping the footer to a fixed height.
