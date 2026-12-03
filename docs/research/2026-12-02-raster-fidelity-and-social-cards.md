# Raster fidelity and localized banner-based social cards

Version 1.0.0 · Sources accessed 2026-12-02 · Used by ADR-0138.

## Verified inputs

The supplied head PNG is 307 × 260. The two supplied SVG wrappers contain embedded
PNG `<image>` elements and no paths: they are not resolution-independent originals.
The owner rejected automatic and manual vector reconstructions, then requested keeping
the current artwork and using the existing network banner with large social-card copy.
The current 335px guardian and 1229 × 340 network banner remain unchanged.

## Sources

- [MDN: SVG image](https://developer.mozilla.org/en-US/docs/Web/SVG/Reference/Element/image):
  an SVG image element can contain raster images. The outer extension does not convert them
  into paths or recover source resolution.
- [Open Graph protocol](https://ogp.me/): image URL, MIME type, dimensions and descriptive
  `og:image:alt` are explicit structured metadata. The 1200 × 630 composition is the
  project's retained distribution size, not a claim that the protocol mandates it.
- [Fontkit documentation](https://github.com/foliojs/fontkit): WOFF2 support, variable-font
  instances, glyph layout and path extraction. Text outlines were generated locally from
  the repository's existing Space Grotesk/Inter files. Cubic paths are retained as source
  assets; normal Go regeneration needs neither Fontkit nor an external font service.

## Design and verification

Keep the recognizable banner above a petroleum fade. Put the promise in large
Space Grotesk and the short feature/platform lines in Inter. ES and EN exports use
the same artwork/layout rather than showing Spanish words on an English share.
The cropped composition is a design judgment, not a measured conversion improvement.
Neither trademark distinctiveness nor social-platform cache refresh has been verified.

The rejected SVG studies were never applied. Logo/guardian/banner hashes were identical
before and after generation. Existing artwork still has its raster-resolution limitations;
the social-card work does not claim to repair them.
