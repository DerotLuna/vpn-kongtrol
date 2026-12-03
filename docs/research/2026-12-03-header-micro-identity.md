# Header and micro-identity

Access date: 2026-12-03. Decision: ADR-0147.

- [HTML Living Standard, icon link type](https://html.spec.whatwg.org/multipage/links.html#rel-icon):
  declare PNG resources with their actual sizes; the browser selects the icon.
  Dedicated 16/32/64px exports avoid first reducing a complete network symbol
  before shrinking it again in browser chrome.
- [MDN, mask-image](https://developer.mozilla.org/en-US/docs/Web/CSS/mask-image):
  alpha gradients can reveal and conceal an image progressively. Use this
  existing CSS capability against the same petroleum backing, rather than
  adding a painted divider or modifying the supplied banner.
- Modern Web Guidance, `navbar` guide (retrieved 2026-12-03):
  keep ordinary navigation as links, visible focus and a single responsive
  tree. With two languages, a destination-language link needs no menu widget.

Owner approval: original face cropped only for favicon, without redrawing;
the header retains the full symbol. Visual recognition at 16–20px is a design
judgment to inspect at actual size, not a claim that cropping adds detail.
All existing product/native marks remain unchanged.
