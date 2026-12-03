// Copy brand assets from the repo-wide single source (../assets/brand) into
// public/ before dev/build — version 1.6.0 · 2026-12-02.
//
// Why: the logo used to be committed three times (assets/, the old dashboard,
// landing/public/). assets/brand/ is now the only committed copy; the landing
// receives its files at build time and public/ copies are git-ignored.
//
// Cloudflare Workers Builds uses root directory `landing`: the build command
// runs inside landing/ of the cloned repository, so ../assets/brand resolves.
// If it is missing the build fails loudly instead of shipping a page without
// logos.

import { copyFile, mkdir, rm, stat } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const landing = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const brand = resolve(landing, '..', 'assets', 'brand')
const pub = resolve(landing, 'public')

// brand file -> path served by the landing
const FILES = {
  'logo-kong.png': 'logo-kong.png',
  'logo-kong-on-dark.png': 'logo-kong-on-dark.png',
  'logo-kong-32.png': 'logo-kong-32.png',
  'favicon-face-16.png': 'favicon-face-16.png',
  'favicon-face-32.png': 'favicon-face-32.png',
  'favicon-face-64.png': 'favicon-face-64.png',
  // App icon plate (ADR-0052): iOS home screen, no transparency.
  'app-icon-180.png': 'apple-touch-icon.png',
  'og-1200x630.jpg': 'og-1200x630.jpg',
  'og-1200x630.en.jpg': 'og-1200x630.en.jpg',
  // legacy URLs kept alive for old shares/hotlinks, now the optimized rasters
  'logo-512.png': 'logo.png',
}

try {
  await stat(brand)
} catch {
  console.error(`copy-brand: ${brand} not found — the landing needs the repo's assets/brand/ next to landing/`)
  process.exit(1)
}

await mkdir(pub, { recursive: true })
for (const name of ['logo.svg', 'logo-kong.svg', 'logo-kong-on-dark.svg', 'logo-kong-solid.svg', 'favicon.svg', 'favicon-64.png']) {
  await rm(resolve(pub, name), { force: true })
}
for (const [from, to] of Object.entries(FILES)) {
  await copyFile(resolve(brand, from), resolve(pub, to))
}
// Fonts are not copied: src/index.css bundles them from assets/brand (hashed,
// ADR-0031). Remove the public/fonts/ an older build left behind.
await rm(resolve(pub, 'fonts'), { recursive: true, force: true })
console.log(`copy-brand: ${Object.keys(FILES).length} files from assets/brand -> public/`)
