# Preserving illustration glow through the color grade

Version 1.0.0 · Sources accessed 2026-12-02 · Used by ADR-0139.

## Finding

The old illustration grade classified pixels using hard RGB inequalities. Its green
branch derived all output channels from G alone: a source ramp with constant G and varying
B could become one flat color. Its blue branch also compressed highlights and shadows.
This explains a mechanism for the owner's observed blotchy aura; it is not a new artwork issue.

## Verified sources

- [MDN: OKLCH](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Values/color_value/oklch):
  L is perceived lightness, distinct from HSL lightness; C and hue can change independently.
- [CSS Color 4](https://www.w3.org/TR/css-color-4/#ok-lab): standardized Oklab/OKLCH
  terminology. This generator performs the conversion offline, not through browser CSS.
- [go-colorful](https://github.com/lucasb-eyer/go-colorful), checked against the resolved
  `go doc` API: `Color.OkLch`, `OkLch`, `IsValid` and `RGB255` are available in the version
  already in the module graph. No color-conversion implementation is copied or invented.
- [MDN: border-radius](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/border-radius):
  rounding belongs to the rendered element's border edge; baking a rounded white matte
  into the image makes it unsuitable for arbitrary backgrounds.

## Applied method and limits

Preserve source OKLCH L and alpha, interpolate hue continuously and reduce chroma until
the result fits sRGB. Final 8-bit encoding has quantization error: focused tests allow
0.004 L drift and reject large discontinuities or a collapsed synthetic bloom ramp.
The selected hue stops, crop and later fade are art direction, not a standardized gamut
mapping algorithm or a guarantee of identical physical luminance.

The measured native crop removes the supplied banner's white frame without clipping the
hair tips or six destination nodes. It is not a new drawing or an enlargement. The owner
confirmed that only these sources are available: the head is 307×260, guardian 335×187
and original banner 1229×340. Larger export dimensions cannot restore missing source detail.

No blur, sharpening, larger source or artificial bloom is introduced. Existing low-resolution
limitations remain. The primary head/logo processing is deliberately outside this change.
