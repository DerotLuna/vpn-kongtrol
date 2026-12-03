# Color identity icons without changing the chosen face

Version 1.0.0 · Sources accessed 2026-12-02 · Used by ADR-0140.

## Verified sources and constraints

- [HTML icon link relationship](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/rel#icon):
  declare an icon's type and size explicitly. A 32px PNG is an honest raster favicon;
  an embedded PNG in an SVG would not gain vector detail.
- [fyne.io/systray API](https://pkg.go.dev/fyne.io/systray#SetIcon), checked using `go doc`
  against the pinned module: `SetIcon` accepts ICO on Windows and PNG on the other
  platforms. `SetTemplateIcon` specifically requests template treatment on macOS.
- The existing Windows implementation already requires a real ICO container, not
  PNG bytes renamed `.ico`; retain multiple native-size PNG frames inside it.
- The retained 307×260 head contains sufficient source pixels for native 16–64px
  downsampling. This does not resolve its lack of detail at large display sizes.

## Findings and implementation

The generated negative-space mark made the forehead/face a flat silhouette, losing
the shaded face chosen by the owner. Native-size color derivatives preserve those
features without introducing another tracing or reconstruction.

Keeping the former badge geometry initially failed the new regression at 16px:
the gap changed the light cheek at (9,11), reducing its alpha from 255 to 206.
A smaller badge moves the gap clear of the face; tests check every size and badge,
including the stopped ring and error state. Status words and shape remain necessary:
the badge's color is not the only signal.

The owner also selected the existing guardian for installer artwork. Both side and
small header exports now use that same raster at its native aspect ratio, rather
than putting the wide illustration into the primary head's square geometry.
Higher-DPI exports remain resamples of the supplied illustration, not recovered detail.

Inspect real-size previews on light and dark surfaces. Those previews are not a native
macOS runtime test; the Apple HIG page was unavailable during this investigation,
so no Apple visual-approval or native macOS verification is claimed.
