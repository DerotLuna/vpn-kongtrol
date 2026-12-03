# Artwork layout

Sources accessed 2026-12-03; cited by ADR-0144.

- Modern Web Guidance `responsive-design` and `css-layout`, retrieved with
  `npx modern-web-guidance`: use intrinsic image proportions, explicit grid
  tracks for reserved areas, and responsive layouts that avoid collisions.
- [CSS Grid](https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_grid_layout):
  separate text and controls into tracks around the illustration's safe area.
- [WCAG Target Size (Minimum)](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html):
  the status-bar icon has a 28px target, exceeding the 24px minimum.
- Modern Web Guidance `navbar` and `content-first-noise-reduction`: distinguish
  global links from local section links; use a semantic navigation landmark and
  `aria-current` rather than application-menu roles. Directional header hiding
  must preserve keyboard access; do not make hover the only reveal path.
- [GitHub REST repository metadata](https://docs.github.com/en/rest/repos/repos#get-a-repository):
  public repository metadata is available without a browser integration. The
  `stargazers_count` field is used only during the static build, with a bounded
  timeout and no invented fallback count.

The source guardian is 335 by 187 pixels; keeping that layout width avoids the
previous large enlargement but cannot create extra detail for high-DPI screens.
Its torso ends above the source canvas bottom, so the existing section clips
the lower margin to make the torso meet the boundary.
