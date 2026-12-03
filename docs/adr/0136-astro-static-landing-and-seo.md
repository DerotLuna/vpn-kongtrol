<img src="../../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# ADR-0136: Astro static pages, selective React islands and SEO checks

Version 1.0.0 · 2026-12-02

Status: Accepted · Date: 2026-12-02 · Decision-makers: project maintainer (owner)

## Context and Problem Statement

The owner requested an Astro migration with SEO/performance improvements.
The former Vite MPA hydrated whole React pages after a custom prerender pass.

## Decision Drivers

Static indexable content, unchanged localized URLs, bounded browser work and
preserved interaction/auth-free hosting.

## Considered Options

1. Retain the Vite MPA plus custom prerender.
2. Replace it with a client-rendered SPA.
3. Astro static pages and selectively hydrated existing React components.

## Decision Outcome

Choose option 3:

Node 24 is selected by `landing/.node-version` and CI; an existing Workers Builds
`NODE_VERSION` override must stay compatible.

- Astro generates all ten existing ES/EN URLs as static HTML. Cloudflare Workers
  remains static-assets-only; there is no visitor-side server or release API call.
- Astro layouts own semantic HTML and metadata. React is retained only where
  interaction is needed, loaded immediately or when approaching the viewport.
  Legal bodies and the complete guide command reference stay static.
- Keep canonical, reciprocal hreflang, x-default, Open Graph/Twitter,
  JSON-LD, sitemap, robots, local fonts and explicit image dimensions.
- Preserve `/en/` through the postbuild file-layout adjustment. Keep the first
  paint device script and browser/server preference snapshots.
- `finalize.mjs` hashes emitted executable inline scripts into built `_headers`,
  including Astro's runtime. Never add script `unsafe-inline`; JSON-LD is inert.
- Real Playwright browser checks replace the jsdom hydration proxy: all ten
  URLs with default, stored, system and mobile visitors; CSP, retained SSR DOM,
  interactions, overflow, no-JS reading, reduced motion and motion cleanup.
- SEO, translation and palette checks run in scoped landing CI. No Go-only
  change rebuilds the landing.

## Consequences

Retains ADR-0022 hosting and ADR-0026's hydration consistency requirement, but
replaces whole-page hydration and custom prerender tooling. Self-hosted assets
and caching principles remain. Deferred Three.js is deliberately substantial;
it must not enter the initial page payload. No Lighthouse score, search ranking
or production Core Web Vitals guarantee is implied by a local build.

## Confirmation

`pnpm run check` verifies static output, palette, SEO, translations and real-browser
hydration/interactions/fallbacks. Initial browser requests exclude the Three.js scene.

## More Information

Research: [Implementation sources](../research/2026-12-02-astro-brand-motion.md).
