# Landing mark visibility

Sources accessed 2026-12-02; cited by ADR-0142.

- [HTML icon relationship](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/rel#icon):
  icons can declare their type and dimensions; the browser selects how to use them.
- [Astro images](https://docs.astro.build/en/guides/images/): image sizing and
  optimization do not add detail that the original raster does not contain.

The supplied square mark has transparent margins. Tightening them retains the
full color artwork and makes it occupy more of the favicon canvas. The browser,
not the page, determines the actual size of its tab icon.
