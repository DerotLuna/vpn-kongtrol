// Exercise the actual static HTML, island bundles, CSP and browser APIs.
import { chromium } from 'playwright'
import { createServer } from 'node:http'
import { readFile, mkdir, writeFile } from 'node:fs/promises'
import { resolve, extname, relative, isAbsolute } from 'node:path'
import assert from 'node:assert/strict'

const dist = resolve(import.meta.dirname, '..', 'dist')
const headers = await readFile(resolve(dist, '_headers'), 'utf8')
const csp = headers.match(/Content-Security-Policy: (.+)/)[1]
const mime = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.css': 'text/css',
  '.svg': 'image/svg+xml', '.png': 'image/png', '.jpg': 'image/jpeg', '.avif': 'image/avif', '.webp': 'image/webp',
  '.woff2': 'font/woff2', '.xml': 'application/xml' }
const server = createServer(async (req, res) => {
  const path = decodeURIComponent(new URL(req.url, 'http://localhost').pathname)
  const suffix = path.endsWith('/') ? `${path}index.html` : extname(path) ? path : `${path}.html`
  const target = resolve(dist, ...suffix.split('/').filter(Boolean))
  const local = relative(dist, target)
  if (local.startsWith('..') || isAbsolute(local)) { res.writeHead(400).end(); return }
  let file, status = 200
  try { file = await readFile(target) } catch { file = await readFile(resolve(dist, '404.html')); status = 404 }
  res.writeHead(status, { 'Content-Type': mime[extname(target)] ?? 'application/octet-stream',
    'Content-Security-Policy': csp, 'X-Content-Type-Options': 'nosniff' })
  res.end(file)
})
await new Promise(resolve => server.listen(0, '127.0.0.1', resolve))
const origin = `http://127.0.0.1:${server.address().port}`
let browser
let runs = 0
const measurements = []
const visuals = process.env.KONGTROL_VISUAL_DIR
if (visuals) await mkdir(visuals, { recursive: true })
try {
  browser = await chromium.launch(process.platform === 'win32' ? { channel: 'msedge', headless: true } : { headless: true })
  const entries = [
    ['/', 'es', 'home'], ['/en/', 'en', 'home'],
    ['/guia', 'es', 'guide'], ['/en/guide', 'en', 'guide'],
    ['/terminos', 'es', 'legal'], ['/en/terms', 'en', 'legal'],
    ['/privacidad', 'es', 'legal'], ['/en/privacy', 'en', 'legal'],
    ['/seguridad', 'es', 'legal'], ['/en/security', 'en', 'legal'],
  ]
  const visitors = [
    { name: 'default', ua: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)', os: 'Windows' },
    { name: 'stored', ua: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5)', os: 'Mac', dark: true, stored: true },
    { name: 'system', ua: 'Mozilla/5.0 (X11; Linux x86_64)', os: 'Linux', dark: true, otherLang: true },
    { name: 'mobile', ua: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1', mobile: true },
  ]
  for (const [path, lang, kind] of entries) {
    for (const visitor of visitors) {
      const problems = []
      const context = await browser.newContext({
        viewport: visitor.mobile ? { width: 390, height: 844 } : { width: 1365, height: 900 },
        userAgent: visitor.ua, hasTouch: !!visitor.mobile, isMobile: !!visitor.mobile,
        locale: visitor.otherLang ? (lang === 'es' ? 'en-US' : 'es-ES') : `${lang}-${lang === 'es' ? 'ES' : 'US'}`,
        colorScheme: visitor.dark ? 'dark' : 'light',
      })
      await context.route('**/*', route => {
        if (new URL(route.request().url()).origin !== origin) {
          problems.push(`external request: ${route.request().url()}`)
          return route.abort()
        }
        return route.continue()
      })
      await context.addInitScript(({ lang, stored }) => {
        if (stored) localStorage.setItem('kglang', lang)
        window.__ssrNodes = new Map()
        window.__metrics = { cls: 0, lcp: 0 }
        new PerformanceObserver(list => list.getEntries().forEach(entry => {
          if (!entry.hadRecentInput) window.__metrics.cls += entry.value
        })).observe({ type: 'layout-shift', buffered: true })
        new PerformanceObserver(list => { window.__metrics.lcp = list.getEntries().at(-1).startTime })
          .observe({ type: 'largest-contentful-paint', buffered: true })
        const record = () => document.querySelectorAll('astro-island[ssr]').forEach(island => {
          const child = island.firstElementChild
          if (child && child.tagName !== 'TEMPLATE' && !window.__ssrNodes.has(island)) window.__ssrNodes.set(island, child)
        })
        new MutationObserver(record).observe(document, { childList: true, subtree: true })
      }, { lang, stored: visitor.stored })
      const page = await context.newPage()
      page.on('pageerror', error => problems.push(error.message))
      page.on('console', msg => {
        if (msg.type() === 'error' || /hydration|did not match|Minified React error/.test(msg.text())) problems.push(msg.text())
      })
      page.on('response', response => { if (response.status() >= 400) problems.push(`${response.status()} ${response.url()}`) })
      try {
        assert.equal((await page.goto(origin + path)).status(), 200)
        await page.waitForFunction(() => document.documentElement.hasAttribute('data-ready'))
        assert.equal(await page.locator('html').getAttribute('data-theme'), null)
        assert.equal(await page.locator('html').getAttribute('data-device'), visitor.mobile ? 'mobile' : null)
        if (kind === 'home' && visitor.name === 'default') {
          await page.evaluate(() => document.fonts.ready)
          await page.waitForTimeout(100)
          const initial = await page.evaluate(() => ({
            ...window.__metrics,
            scripts: performance.getEntriesByType('resource').filter(entry => entry.initiatorType === 'script')
              .map(entry => ({ url: entry.name, bytes: entry.encodedBodySize })),
          }))
          assert.equal(initial.scripts.some(entry => /\/network[.-]/.test(entry.url)), false, 'Three.js entered initial loading')
          measurements.push({ path, ...initial })
        }
        if (visuals && kind === 'home' && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
          await page.screenshot({ path: resolve(visuals, `home-${visitor.name}.png`) })
        }
        const islands = await page.locator('astro-island').all()
        for (const island of islands) {
          if (await island.isVisible()) await island.scrollIntoViewIfNeeded()
          try {
            await page.waitForFunction(el => !el.hasAttribute('ssr'), await island.elementHandle(), { timeout: 10000 })
          } catch (error) {
            const state = await island.evaluate(el => ({
              html: el.outerHTML.slice(0, 500), rect: el.getBoundingClientRect().toJSON(),
              child: el.firstElementChild?.getBoundingClientRect().toJSON(), scroll: scrollY,
            }))
            throw new Error(`${path} [${visitor.name}] island: ${JSON.stringify(state)}; ${problems.join('; ')}; ${error.message}`)
          }
        }
        assert.equal(await page.evaluate(() => [...window.__ssrNodes].every(([island, node]) => !island.isConnected || island.contains(node))), true,
          'hydration replaced server-rendered DOM')
        if (kind === 'home') {
          if (!visitor.mobile) assert.match(await page.locator('#hero-cta .th-ctas-desktop a.primary').innerText(), new RegExp(visitor.os))
          else assert.equal(await page.locator('#hero-cta .th-ctas-mobile').isVisible(), true)
          const board = page.locator('#map .switchboard')
          assert.equal(await board.getAttribute('data-played'), null)
          const buttons = board.locator(visitor.mobile ? '.sb-chip.in' : '.sb-node.in')
          await buttons.nth(1).click()
          assert.equal(await buttons.nth(1).getAttribute('aria-pressed'), 'true')
          assert.notEqual(await board.getAttribute('data-played'), null)
          const stage = page.locator('.network-stage--download')
          await stage.scrollIntoViewIfNeeded()
          if (visitor.name === 'default') {
            await page.waitForFunction(() => !!document.querySelector('.network-canvas canvas'))
            if (lang === 'es') {
              const host = stage.locator('.network-canvas')
              const box = await host.boundingBox()
              let grabbed = false
              for (let x = box.x + box.width * .3; x < box.x + box.width * .75; x += 20) {
                await page.mouse.move(x, box.y + box.height / 2)
                if (await host.evaluate(el => el.style.cursor) === 'grab') { grabbed = true; break }
              }
              assert.equal(grabbed, true, 'network nodes cannot be reached by the pointer')
              await page.mouse.down()
              assert.equal(await host.getAttribute('data-dragging'), 'true')
              await page.mouse.move(box.x + box.width / 2, box.y + box.height * .4)
              await page.mouse.up()
              assert.equal(await host.getAttribute('data-dragging'), null)
            }
          }
          if (visuals && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
            await stage.screenshot({ path: resolve(visuals, `network-${visitor.name}.png`) })
            await page.locator('#guardian').screenshot({ path: resolve(visuals, `guardian-${visitor.name}.png`) })
          }
          await stage.locator('.network-pause').click()
          assert.equal(await stage.getAttribute('data-paused'), 'true')
          assert.equal(await stage.locator('canvas').count(), 0, 'paused scene must release WebGL resources')
        } else if (kind === 'guide') {
          const reference = page.locator('#daily .data-table')
          assert.ok(await reference.count() > 5)
          const tabs = page.locator('.guide-content .os-tab')
          if (await tabs.count()) await tabs.first().click()
          assert.ok(await reference.count() > 5, 'OS changes must preserve the static command reference')
          const copy = page.locator('.copy-btn').first()
          if (await copy.count()) { await context.grantPermissions(['clipboard-read', 'clipboard-write']); await copy.click() }
        }
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false, 'horizontal overflow')
        assert.deepEqual(problems, [])
        console.log(`ok ${path} [${visitor.name}]`)
        runs++
      } finally { await context.close() }
    }
  }
  // Reduced motion is a live preference, not just a CSS override.
  const context = await browser.newContext({ reducedMotion: 'reduce' })
  const page = await context.newPage()
  await page.goto(origin)
  await page.locator('.network-stage--download').scrollIntoViewIfNeeded()
  await page.waitForTimeout(400)
  assert.equal(await page.locator('.network-canvas canvas').count(), 0)
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.waitForFunction(() => !!document.querySelector('.network-canvas canvas'))
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.waitForFunction(() => !document.querySelector('.network-canvas canvas'))
  await context.close()
  const staticContext = await browser.newContext({ javaScriptEnabled: false })
  for (const [path, , kind] of entries) {
    const page = await staticContext.newPage()
    assert.equal((await page.goto(origin + path)).status(), 200)
    assert.equal(await page.locator('h1').count(), 1)
    assert.ok((await page.locator('main').innerText()).length > 300)
    if (kind === 'guide') assert.equal(await page.locator('#no-script-platforms').isVisible(), true)
    await page.close()
  }
  const notFound = await staticContext.newPage()
  assert.equal((await notFound.goto(origin + '/not-a-page')).status(), 404)
  assert.match(await notFound.locator('body').innerText(), /404/)
  await staticContext.close()
  if (visuals) await writeFile(resolve(visuals, 'browser-measurements.json'), JSON.stringify(measurements, null, 2))
  console.log(`hydration: ${runs} interactive + 11 no-JS/404 runs; CSP, drag, pause, mobile and live reduced motion passed`)
} finally {
  if (browser) await browser.close()
  await new Promise(resolve => server.close(resolve))
}
