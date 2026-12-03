<img src="../assets/brand/logo-kong-64.png" alt="Kongtrol" width="48" align="left" />

# Deploying the landing to Cloudflare (Workers static assets)

Version 2.4.0 · 2026-12-02

How `landing/` is published at **https://kongtrol.app**, plus the free security settings for the
zone. Everything here is on the Cloudflare Free plan. Decision: ADR-0022 (Workers static assets;
Cloudflare labels the Pages Git flow "legacy").

## 1. Worker with Git integration (Workers Builds)

The serving config is in the repo: `landing/wrangler.jsonc` (assets only, `./dist`,
`html_handling: auto-trailing-slash`, `not_found_handling: 404-page`, custom domain
`kongtrol.app`). The Git connection is set once in the dashboard:

**Workers & Pages → Create application → Continue with GitHub** → install the Cloudflare GitHub
App with access to **only** `DerotLuna/vpn-kongtrol` → select it.
Docs: https://developers.cloudflare.com/workers/ci-cd/builds/

| Setting | Value |
|---|---|
| Project name | `kongtrol` (must match `name` in `wrangler.jsonc`) |
| Build command | `pnpm run build` |
| Deploy command | `npx wrangler deploy` |
| Root directory (Advanced) | `landing` |
| Production branch | `main` |
| Node version | `landing/.node-version` selects `24`, matching CI; keep any existing `NODE_VERSION` build variable at `24` too |
| API token | leave the default: Cloudflare creates it; nothing is stored in GitHub |

- **Build watch paths** (Worker → Settings → Build → Build watch paths): include `landing/*`,
  `assets/brand/*`, `docs/cli.json`, so Go-only commits do not trigger a deploy
  (https://developers.cloudflare.com/workers/ci-cd/builds/build-watch-paths/).
- The build reads `../assets/brand` (copied by `scripts/copy-brand.mjs`); Workers Builds clones
  the whole repository and runs commands inside the root directory.
- Node version files and build-variable overrides are supported by
  https://developers.cloudflare.com/workers/ci-cd/builds/build-image/.
- Clean URLs: `/guia` → `guia.html`, `/guia.html` → 307 `/guia`, `/en/` → `en/index.html`;
  unknown paths → `dist/404.html` with status 404
  (https://developers.cloudflare.com/workers/static-assets/routing/advanced/html-handling/).
- Astro generates static HTML; `scripts/finalize.mjs` preserves `/en/` and writes exact
  executable-script hashes into `dist/_headers`. It is applied natively, see section 4.
- `dist/_redirects` (from `landing/public/_redirects`) sends `/install.sh` and `/install.ps1` with a
  302 to `releases/latest/download/…` on GitHub (ADR-0035;
  https://developers.cloudflare.com/workers/static-assets/redirects/).

## 2. Custom domain `kongtrol.app`

1. `kongtrol.app` is a zone in the same Cloudflare account (nameservers at Cloudflare).
2. `wrangler deploy` attaches it from `routes` in `wrangler.jsonc` (`custom_domain: true`):
   Cloudflare creates the DNS record and certificate
   (https://developers.cloudflare.com/workers/configuration/routing/custom-domains/).
3. `www.kongtrol.app`: proxied `AAAA www 100::` + a Single Redirect like section 3, with
   expression `concat("https://kongtrol.app", http.request.uri.path)`.
4. `workers_dev` is off, so there is no `*.workers.dev` copy to index.

## 3. `kongtrol.dev` → `kongtrol.app` (301)

1. Add `kongtrol.dev` as its own zone (nameservers to Cloudflare).
2. DNS: proxied (orange cloud) `A @ 192.0.2.1` and `AAAA @ 100::` (placeholder targets; the rule
   answers before any origin is contacted), plus the same for `www` if wanted.
3. **Rules → Redirect Rules → Create rule** (Single Redirect):
   - When: *All incoming requests*
   - Then: Dynamic, expression `concat("https://kongtrol.app", http.request.uri.path)`,
     status `301`, preserve query string: on.
   Docs: https://developers.cloudflare.com/rules/url-forwarding/single-redirects/

Path-preserving means `kongtrol.dev/guia` lands on `kongtrol.app/guia`. Never link to `kongtrol.dev`.

## 4. Security settings for the zone (free)

Apply on the `kongtrol.app` zone (and the HTTPS ones on `kongtrol.dev` too).

| Setting | Where | Value | Why |
|---|---|---|---|
| SSL/TLS mode | SSL/TLS → Overview | Full (strict) — a Workers custom domain is automatic | Encrypted and validated end to end. https://developers.cloudflare.com/ssl/origin-configuration/ssl-modes/ |
| Always Use HTTPS | SSL/TLS → Edge Certificates | On | Redirects every `http://` request to `https://`. https://developers.cloudflare.com/ssl/edge-certificates/additional-options/always-use-https/ |
| HSTS | SSL/TLS → Edge Certificates | On, max-age 12 months, include subdomains, preload on, No-Sniff on | Browsers refuse plain HTTP after the first visit. Note: `.app` and `.dev` are whole-TLD entries on the HSTS preload list, so browsers already force HTTPS for both domains before any visit; the header still covers non-browser clients and documents intent. https://developers.cloudflare.com/ssl/edge-certificates/additional-options/http-strict-transport-security/ |
| Minimum TLS version | SSL/TLS → Edge Certificates | TLS 1.2 | TLS 1.0/1.1 are deprecated (RFC 8996). https://developers.cloudflare.com/ssl/edge-certificates/additional-options/minimum-tls/ |
| TLS 1.3 | SSL/TLS → Edge Certificates | On | Faster handshake, only modern ciphers. https://developers.cloudflare.com/ssl/edge-certificates/additional-options/tls-13/ |
| Automatic HTTPS Rewrites | SSL/TLS → Edge Certificates | On | Rewrites `http://` subresource links to `https://` to avoid mixed content (safety net; the site loads only same-origin assets). https://developers.cloudflare.com/ssl/edge-certificates/additional-options/automatic-https-rewrites/ |
| Bot Fight Mode | Security → Bots | On | Challenges known bad bots for free. It does not block verified search crawlers. https://developers.cloudflare.com/bots/get-started/bot-fight-mode/ |
| DDoS protection | automatic | Nothing to do | L3/4 and HTTP DDoS mitigation is always on, on every plan. https://developers.cloudflare.com/ddos-protection/ |
| WAF managed rules (Free) | Security → WAF → Managed rules | Cloudflare Free Managed Ruleset: enabled (default) | Blocks high-impact, widely exploited vulnerabilities at the edge. https://developers.cloudflare.com/waf/managed-rules/ |

### Security and cache headers (`landing/public/_headers`)

Workers static assets apply `_headers` to every asset response (https://developers.cloudflare.com/workers/static-assets/headers/).
The file sets:

| Header | Value (summary) | Why |
|---|---|---|
| `Content-Security-Policy` | `default-src 'self'`; scripts from `'self'` + exact build-generated SHA-256 hashes; no script `unsafe-inline`; styles allow inline CSS; fonts/assets/connect same-origin; objects/forms/frames disabled | Matches static Astro HTML, local island bundles and fonts; no third parties. https://developer.mozilla.org/docs/Web/HTTP/CSP |
| `X-Content-Type-Options` | `nosniff` | Stops MIME sniffing. |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Sends only the origin to other sites. |
| `Permissions-Policy` | camera, microphone, geolocation, payment, usb off | The site uses none of them. `interest-cohort` (FLoC) was removed: Chrome no longer knows it and logs "Unrecognized feature" (ADR-0031). |
| `Cache-Control` (`/assets/*`) | `public, max-age=31536000, immutable` | Astro output (JS, fonts, pictures) is content-hashed: new content gets a new URL (RFC 8246). |
| `Cache-Control` (`/logo*`; `/favicon-face-*.png`; `/apple-touch-icon.png`; `/og-1200x630*.jpg`, ES+EN) | `public, max-age=86400` | Stable URLs linked from outside; one day fresh, then revalidated by ETag. Former favicon URLs redirect to the original-face PNGs (ADR-0147). HTML keeps Cloudflare's default `public, max-age=0, must-revalidate`. |
| `X-Frame-Options` | `DENY` | Clickjacking protection for old browsers (`frame-ancestors` covers modern ones). |
| `Cross-Origin-Opener-Policy` | `same-origin` | Isolates the browsing context from cross-origin popups. |

CSP details:

- `DEVICE_BOOT` sets the first-paint phone class. The 404 script and Astro island
  runtime also need inline hashes. `scripts/finalize.mjs` computes hashes from all
  emitted executable scripts; do not paste hashes by hand. `check:seo` verifies
  the output, and `check:hydration` serves it with the actual CSP in a browser.
- JSON-LD blocks (`type="application/ld+json"`) are data, not executed, so CSP does not apply.
- `style-src` keeps `'unsafe-inline'`: React `style={{}}` props are prerendered as `style=""`
  attributes, every page inlines its CSS in a `<style>` block (ADR-0031), and `404.html` has
  one too. Inline styles cannot execute code.
- Adding any third-party resource (analytics, CDN, embed) requires updating the CSP first.

Verification command: `pnpm run check` builds and checks palette/SEO/translations,
then serves `dist/` with its CSP for forty browser cases plus motion/no-JS fallbacks.
Windows uses installed Edge; Linux CI installs Playwright Chromium. This is a local
output check, not evidence that a deployment or Cloudflare setting has been changed.

## 5. Web Analytics (optional, not enabled)

Cloudflare Web Analytics is cookieless and does not fingerprint visitors
(https://developers.cloudflare.com/web-analytics/about/). It is **not** enabled in the code.
If you enable it:

1. Add the site under Analytics & Logs → Web Analytics and include the JS beacon in the pages
   (https://developers.cloudflare.com/web-analytics/get-started/).
2. Allow it in the CSP: `script-src` + `https://static.cloudflareinsights.com`, `connect-src` +
   `https://cloudflareinsights.com`.
3. Update the privacy policy at `/privacidad` and `/en/privacy` (`landing/src/content/legal/privacidad.tsx`):
   today it says "no analytics", which would no longer be true.
