# Astro, brand formats and progressive motion

Sources accessed 2026-12-02; cited by ADR-0135/0136/0137.

- [Astro islands](https://docs.astro.build/en/concepts/islands/):
  static HTML by default, independent selective hydration.
- [Astro React integration](https://docs.astro.build/en/guides/integrations-guide/react/):
  reuse React for SSR and selected client islands.
- [Astro images](https://docs.astro.build/en/guides/images/):
  responsive image processing and modern-format picture fallbacks.
- [Cloudflare static-asset headers](https://developers.cloudflare.com/workers/static-assets/headers/):
  native `_headers`, content types, ETags and immutable hashed assets.
- [Workers Builds image](https://developers.cloudflare.com/workers/ci-cd/builds/build-image/):
  `.node-version` and `NODE_VERSION` select Node; the project selects major 24.
- [WCAG text contrast](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html)
  and [non-text contrast](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html):
  check final colors, including composited states, not palette names alone.
- [WCAG pause/stop/hide](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html):
  automatic continuous motion needs a user control.
- [Three.js WebGLRenderer](https://threejs.org/docs/pages/WebGLRenderer.html):
  low-power renderer configuration, pixel ratio and resource disposal.
- [GSAP context](https://gsap.com/docs/v3/GSAP/gsap.context()/):
  scoped animations and lifecycle reversion.
- [Lenis](https://github.com/darkroomengineering/lenis):
  optional controlled RAF and destroy lifecycle.
- [RFC 5737](https://www.rfc-editor.org/rfc/rfc5737) and
  [RFC 2606](https://www.rfc-editor.org/rfc/rfc2606):
  documentation-only IPs/domains, avoiding actual user destinations.

The original artwork is low-resolution. A path-based trace preserves its face;
it does not claim to recover an unavailable artist-authored vector.
The guardian is delivered at its source dimensions. Local browser measurements
are not production performance or search-ranking evidence.

## Verified implementation

`landing: pnpm run check` passed: ten localized routes, 294 contrast checks,
SEO/i18n/CSP, forty interactive browser runs and eleven no-JS/404 runs. These
exercise node dragging, pause/disposal, live reduced motion and mobile fallbacks.
Guardian AVIF is approximately 5 KiB; responsive network AVIF starts near 9 KiB.
The Three.js scene is absent from the initial browser script requests; its seven
label textures are reused across thirty falling sprites.

`web/ui: pnpm run lint`, `pnpm run test` and `pnpm run build` passed; 35 test files,
396 tests. Real-component browser fixtures verified both theme logos, buttons,
pills and inverse notices, with captures retained locally.

`go test ./cmd/kongtrol ./assets`, `go test -tags brandgen ./assets/brand`,
`go vet ./cmd/kongtrol ./assets`, Go language-server diagnostics, and generated
docs freshness passed. Both Windows executables contain the new eight ICO frames,
checked inside their PE resource section and through the icon-group references.

The worktree impact check covers new brand/Astro/motion surfaces; unrelated behavior
warnings have the no-aplica rationale in ADR-0135. No production deployment,
trademark clearance, Lighthouse score or exhaustive accessibility audit is claimed.
