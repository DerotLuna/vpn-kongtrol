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
async function checkHeader(page, lang) {
  await page.evaluate(() => document.fonts.ready)
  assert.match(await page.locator('.nav-brand').innerText(), /Kongtrol\s*beta/i)
  assert.equal(await page.locator('.nav-lang-name').innerText(), lang === 'es' ? 'English' : 'Español')
  assert.equal(await page.locator('.nav-lang-toggle').getAttribute('hreflang'), lang === 'es' ? 'en' : 'es')
  const layout = await page.locator('.nav-inner').evaluate(el => {
    const brand = el.querySelector('.nav-logo').getBoundingClientRect()
    const actions = el.querySelector('.nav-right').getBoundingClientRect()
    const controls = [...el.querySelectorAll('.nav-logo, .nav-right a, .stc-icon-btn')]
      .filter(control => getComputedStyle(control).visibility !== 'hidden')
    return {
      fits: brand.left >= 0 && brand.right <= actions.left && actions.right <= innerWidth,
      targets: controls.every(control => {
        const box = control.getBoundingClientRect()
        return box.width >= 44 && box.height >= 44
      }),
    }
  })
  assert.equal(layout.fits, true, 'brand, beta and all header controls must fit without overlapping')
  assert.equal(layout.targets, true, 'header actions need actual 44px targets, not overlapping pseudo-elements')
}
async function switchLanguageAtProviders(page, path) {
  await page.evaluate(async () => {
    const section = document.querySelector('#vpns')
    window.scrollTo(0, section.getBoundingClientRect().top + scrollY + 100)
    await new Promise(requestAnimationFrame)
    await new Promise(requestAnimationFrame)
    window.scrollBy(0, -24)
    await new Promise(requestAnimationFrame)
    await new Promise(requestAnimationFrame)
  })
  await page.waitForFunction(() => {
    const nav = document.querySelector('.nav')
    return !nav.classList.contains('is-away') && nav.getBoundingClientRect().top === 0
  })
  const box = await page.locator('.nav-lang-toggle').boundingBox()
  // Locator clicks can scroll sticky controls to the viewport center first,
  // changing the section under test. Click the already-visible control instead.
  await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2)
  await page.waitForURL(origin + path + '#vpns')
  await page.waitForFunction(() => document.documentElement.hasAttribute('data-ready'))
}
async function checkProviderDiagram(page) {
  await page.evaluate(() => document.fonts.ready)
  const layout = await page.evaluate(() => {
    const diagram = document.querySelector('.providers-diagram').getBoundingClientRect()
    const inputs = document.querySelector('.providers-inputs').getBoundingClientRect()
    const hub = document.querySelector('.providers-hub').getBoundingClientRect()
    const map = document.querySelector('#map').getBoundingClientRect()
    const section = document.querySelector('#vpns').getBoundingClientRect()
    return {
      stacked: innerWidth <= 700 ? hub.top >= inputs.bottom : hub.left > inputs.right,
      contained: [...document.querySelectorAll('.providers-path, .providers-hub, .providers-roster li')].every(el => {
        const box = el.getBoundingClientRect()
        return box.left >= diagram.left && box.right <= diagram.right
      }) && [...document.querySelectorAll('.providers-diagram p, .providers-diagram h3, .providers-diagram h4, .providers-roster li')].every(el =>
        el.scrollWidth <= el.clientWidth + 1),
      sectionGap: map.top - section.bottom,
      topPadding: parseFloat(getComputedStyle(document.querySelector('#map')).paddingTop),
    }
  })
  assert.equal(layout.stacked, true, 'connection inputs must lead into the hub horizontally or stack on phones')
  assert.equal(layout.contained, true, 'diagram and provider names must fit without clipping')
  assert.ok(Math.abs(layout.sectionGap) < 1 && layout.topPadding <= 88,
    `the diagram must continue into the rules section without an empty spacer: ${JSON.stringify(layout)}`)
}
async function checkArtworkLayout(page) {
  await page.locator('.dl-featured, .dl-mobile').waitFor({ state: 'visible' })
  const layout = await page.evaluate(() => {
    const section = document.querySelector('#guardian').getBoundingClientRect()
    const guardian = document.querySelector('.network-stage--guardian').getBoundingClientRect()
    const art = document.querySelector('.guardian-art').getBoundingClientRect()
    const terminal = document.querySelector('.security-terminal .terminal').getBoundingClientRect()
    const banner = document.querySelector('.network-stage--download').getBoundingClientRect()
    const hood = document.querySelector('#hood')
    const download = document.querySelector('#install')
    const scale = banner.width / 1132
    const face = { left: banner.left + 500 * scale, right: banner.left + 635 * scale,
      top: banner.top + 65 * scale, bottom: banner.top + 170 * scale }
    const heading = document.querySelector('.dl-lead-text').getBoundingClientRect()
    const controls = document.querySelector('.dl-featured, .dl-mobile')?.getBoundingClientRect()
    const overlaps = r => r && r.left < face.right && r.right > face.left && r.top < face.bottom && r.bottom > face.top
    const gap = !controls ? 0 : controls.left >= heading.right ? controls.left - heading.right : controls.top - heading.bottom
    return { artWidth: art.width, baseline: guardian.bottom - section.bottom, terminalGap: terminal.top - section.bottom,
      aligned: art.left >= terminal.left - 1 && art.right <= terminal.right + 1,
      overlaps: overlaps(controls), gap,
      joinGap: download.getBoundingClientRect().top - hood.getBoundingClientRect().bottom,
      sameBackground: getComputedStyle(hood).backgroundColor === getComputedStyle(download).backgroundColor }
  })
  assert.ok(layout.artWidth <= 340, 'guardian must stay close to its native 335px width')
  assert.ok(Math.abs(layout.baseline - 18) < 1, 'guardian torso must meet the section boundary')
  assert.ok(Math.abs(layout.terminalGap) < 2 && layout.aligned, 'guardian must rest directly on the terminal')
  assert.equal(layout.overlaps, false, 'download controls must leave the illustrated face clear')
  assert.ok(layout.gap >= 32, 'download title and controls need a clear gap')
  assert.ok(layout.joinGap >= -1.1 && layout.joinGap <= .1 && layout.sameBackground,
    'technical details and download artwork must share an uninterrupted petroleum background')
  const control = page.locator('.tmux-bar').getByRole('button', { name: /Pausar animaciones|Pause animations/ })
  await control.waitFor({ state: 'visible' })
  assert.equal(await control.isVisible(), true, 'motion control must remain accessible at every width')
  assert.equal(await control.evaluate(el => !!el.closest('.tmux-right') && !el.closest('[aria-hidden="true"]')), true,
    'motion control belongs in the accessible status bar')
  assert.equal(await page.locator('.tmux-windows').evaluate(el => [...el.querySelectorAll('a')].every(link => {
    const text = document.createRange()
    text.selectNodeContents(link)
    const content = text.getBoundingClientRect()
    const box = link.getBoundingClientRect()
    return content.left >= box.left && content.right <= box.right
  })), true, 'terminal navigation labels must not wrap or overlap')
  assert.equal(await page.locator('.tmux-bar').evaluate(el => el.getBoundingClientRect().height), 32,
    'bottom navigation must retain the original slim terminal bar')
  const lastLink = page.locator('.tmux-windows a').last()
  await lastLink.focus()
  assert.equal(await lastLink.evaluate(link => {
    const box = link.getBoundingClientRect()
    const viewport = link.closest('.tmux-windows').getBoundingClientRect()
    return box.left >= viewport.left - 1 && box.right <= viewport.right + 1
  }), true, 'all global links must be reachable inside the narrow terminal strip')
  await page.locator('.tmux-windows a').first().focus()
}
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
        await checkHeader(page, lang)
        assert.equal(await page.locator('.tmux-windows a').count(), 5)
        assert.equal(await page.locator('.tmux-windows a[aria-current="page"]').count(), 1)
        for (const link of await page.locator('.tmux-windows a').all()) assert.equal(await link.isVisible(), true)
        assert.equal(await page.locator('.footer nav a[data-site-page]').count(), 5)
        assert.equal(await page.locator('.footer nav a[aria-current="page"]').count(), 1)
        assert.equal(await page.locator('.tmux-bar .motion-control').count(), 1)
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
          measurements.push({ path, ...initial })
        }
        if (visuals && kind === 'home' && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
          await page.screenshot({ path: resolve(visuals, `home-${visitor.name}.png`) })
        }
        if (visuals && kind !== 'home' && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
          await page.evaluate(() => document.fonts.ready)
          await page.screenshot({ path: resolve(visuals, `navigation-${kind}-${visitor.name}.png`) })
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
          assert.equal(await page.locator('.guide-mobile-nav, .guide-sidebar, .home-jump').count(), 0,
            'Inicio must not contain a section navigation menu')
          assert.equal(await page.locator('.providers-roster li').count(), 15)
          assert.equal(await page.locator('.providers-more').getAttribute('open'), null)
          if (visuals && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
            await page.locator('#vpns').screenshot({ path: resolve(visuals, `providers-${visitor.name}.png`) })
          }
          await page.locator('.providers-more > summary').focus()
          await page.keyboard.press('Enter')
          assert.equal(await page.locator('.providers-table tbody tr').count(), 15)
          await page.locator('.providers-table').waitFor({ state: 'visible' })
          if (visuals && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
            await page.locator('.providers-more').screenshot({ path: resolve(visuals, `compatibility-${visitor.name}.png`) })
          }
          await page.locator('.providers-more > summary').click()
          assert.equal(await page.locator('.security-terminal #guardian').count(), 1)
          assert.equal(await page.locator('#map h2').count(), 1)
          assert.equal(await page.locator('#hood a').getAttribute('href'),
            lang === 'es' ? '/guia#technical-details' : '/en/guide#technical-details')
          if (!visitor.mobile) assert.match(await page.locator('#hero-cta .th-ctas-desktop a.primary').innerText(), new RegExp(visitor.os))
          else assert.equal(await page.locator('#hero-cta .th-ctas-mobile').isVisible(), true)
          const board = page.locator('#map .switchboard')
          assert.equal(await board.getAttribute('data-played'), null)
          const buttons = board.locator(visitor.mobile ? '.sb-chip.in' : '.sb-node.in')
          await buttons.nth(1).click()
          assert.equal(await buttons.nth(1).getAttribute('aria-pressed'), 'true')
          assert.notEqual(await board.getAttribute('data-played'), null)
          if (visuals && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
            await page.locator('#map').screenshot({ path: resolve(visuals, `map-${visitor.name}.png`) })
          }
          const stage = page.locator('.network-stage--download')
          await stage.scrollIntoViewIfNeeded()
          assert.equal(await page.locator('.network-pause, .network-caption, .network-canvas').count(), 0)
          assert.equal(await stage.locator('.banner-digits text').count(), 6)
          await checkArtworkLayout(page)
          const sizes = await page.evaluate(() => {
            const stage = document.querySelector('.network-stage--download').getBoundingClientRect()
            const section = document.querySelector('#install').getBoundingClientRect()
            return { stage: { width: stage.width, height: stage.height }, section: { width: section.width, height: section.height } }
          })
          assert.ok(Math.abs(sizes.stage.width - sizes.section.width) < 1 && Math.abs(sizes.stage.height - sizes.section.height) < 1,
            'banner must cover the entire download section')
          if (visuals && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
            await stage.screenshot({ path: resolve(visuals, `network-${visitor.name}.png`) })
            await page.locator('#guardian').screenshot({ path: resolve(visuals, `guardian-${visitor.name}.png`) })
          }
          const downloadLink = page.locator('.dl-ways a[download]').first()
          if (await downloadLink.count()) {
            await downloadLink.scrollIntoViewIfNeeded()
            assert.equal(await downloadLink.evaluate(el => {
              const r = el.getBoundingClientRect()
              return el.contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2))
            }), true, 'background must not intercept download controls')
          }
        } else if (kind === 'guide') {
          assert.equal(await page.locator('#technical-details dt').count(), 9)
          assert.equal(await page.locator('.guide-return').getAttribute('href'), lang === 'es' ? '/#hood' : '/en/#hood')
          const reference = page.locator('#daily .data-table')
          assert.ok(await reference.count() > 5)
          const tabs = page.locator('.guide-content .os-tab')
          if (await tabs.count()) await tabs.first().click()
          assert.ok(await reference.count() > 5, 'OS changes must preserve the static command reference')
          const copy = page.locator('.copy-btn').first()
          if (await copy.count()) { await context.grantPermissions(['clipboard-read', 'clipboard-write']); await copy.click() }
        }
        if (kind !== 'home' && !visitor.mobile) {
          const sidebar = page.locator('.guide-sidebar')
          assert.equal(await sidebar.isVisible(), true)
          assert.equal(await sidebar.evaluate(el =>
            el.getBoundingClientRect().right < document.querySelector('.guide-content').getBoundingClientRect().left), true,
          'document navigation must remain in the existing left column')
          const sectionLink = sidebar.locator('a').nth(1)
          const href = await sectionLink.getAttribute('href')
          await sectionLink.click()
          await page.waitForFunction(href =>
            document.querySelector('.guide-sidebar a[aria-current="location"]')?.getAttribute('href') === href, href)
        }
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false, 'horizontal overflow')
        const footerFit = await page.locator('.footer').evaluate(el => {
          const footer = el.getBoundingClientRect()
          const meta = el.querySelector('.footer-meta').getBoundingClientRect()
          return meta.bottom <= footer.bottom
        })
        assert.ok(footerFit, 'footer content must not be clipped by the larger logo')
        if (visuals && kind === 'home' && lang === 'es' && ['default', 'mobile'].includes(visitor.name)) {
          await page.locator('.footer').screenshot({ path: resolve(visuals, `footer-${visitor.name}.png`) })
        }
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
  await page.locator('.attach-radar img').scrollIntoViewIfNeeded()
  assert.equal(await page.locator('.attach-radar img').evaluate(el => getComputedStyle(el).opacity), '1')
  assert.equal(await page.locator('.attach-taskbar .tb-kong img').evaluate(el => getComputedStyle(el).filter), 'none')
  await page.locator('.network-stage--download').scrollIntoViewIfNeeded()
  await page.waitForTimeout(400)
  assert.equal(await page.locator('.banner-connections [data-pulse]').first().evaluate(el => el.style.strokeDashoffset), '')
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await page.waitForFunction(() => !!document.querySelector('.banner-connections [data-pulse]')?.style.strokeDashoffset)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.waitForFunction(() => !document.querySelector('.banner-connections [data-pulse]')?.style.strokeDashoffset)
  await context.close()
  const motionContext = await browser.newContext({ reducedMotion: 'no-preference' })
  await motionContext.addInitScript(() => {
    window.__networkDraws = 0
    const original = WebGL2RenderingContext.prototype.drawArrays
    WebGL2RenderingContext.prototype.drawArrays = function (...args) {
      window.__networkDraws++
      return original.apply(this, args)
    }
  })
  const motionPage = await motionContext.newPage()
  await motionPage.goto(origin + '#install')
  const motionStage = motionPage.locator('.network-stage--download')
  await motionStage.waitFor()
  await motionPage.waitForFunction(() => !!document.querySelector('.banner-connections [data-pulse]')?.style.strokeDashoffset)
  await motionPage.waitForTimeout(5100)
  assert.notEqual(await motionStage.locator('[data-pulse]').first().evaluate(el => el.style.strokeDashoffset), '', 'illustration must continue beyond five seconds')
  const motionButton = motionPage.locator('.tmux-bar').getByRole('button', { name: 'Pausar animaciones' })
  await motionButton.click()
  await motionPage.waitForFunction(() => !document.querySelector('.banner-connections [data-pulse]')?.style.strokeDashoffset)
  assert.equal(await motionPage.locator('html').getAttribute('data-motion-paused'), '')
  await motionPage.locator('#start').scrollIntoViewIfNeeded()
  assert.equal(await motionPage.locator('.attach-radar img').evaluate(el => getComputedStyle(el).opacity), '1', 'paused demo must show its connected frame')
  await motionPage.reload()
  await motionPage.locator('.tmux-bar').getByRole('button', { name: 'Reanudar animaciones' }).click()
  assert.equal(await motionPage.locator('html').getAttribute('data-motion-paused'), null)
  await motionPage.locator('#install').scrollIntoViewIfNeeded()
  await motionPage.waitForFunction(() => !!document.querySelector('.banner-connections [data-pulse]')?.style.strokeDashoffset)
  await motionPage.locator('#map').scrollIntoViewIfNeeded()
  await motionPage.waitForFunction(() => document.querySelector('.network-field')?.width > 300)
  await motionPage.waitForFunction(() => window.__networkDraws > 0)
  await motionPage.locator('.tmux-bar').getByRole('button', { name: 'Pausar animaciones' }).click()
  await motionPage.waitForTimeout(300)
  const draws = await motionPage.evaluate(() => window.__networkDraws)
  await motionPage.waitForTimeout(250)
  assert.equal(await motionPage.evaluate(() => window.__networkDraws), draws, 'pause must stop WebGL rendering')
  assert.equal(await motionPage.locator('.hero-contour').evaluate(el => getComputedStyle(el, '::before').animationName), 'none')
  await motionContext.close()
  const noWebGLContext = await browser.newContext()
  await noWebGLContext.addInitScript(() => {
    const original = HTMLCanvasElement.prototype.getContext
    HTMLCanvasElement.prototype.getContext = function (type, ...args) {
      if (type === 'webgl' || type === 'webgl2') return null
      return original.call(this, type, ...args)
    }
  })
  const noWebGLPage = await noWebGLContext.newPage()
  await noWebGLPage.goto(origin + '#map')
  assert.equal(await noWebGLPage.locator('#map h2').isVisible(), true, 'map remains readable without WebGL')
  assert.ok(await noWebGLPage.locator('#map .switchboard').count())
  await noWebGLContext.close()
  const attachContext = await browser.newContext({ reducedMotion: 'no-preference' })
  const attachPage = await attachContext.newPage()
  await attachPage.goto(origin + '#start')
  await attachPage.locator('.attach.is-live .attach-radar img').waitFor()
  const attachFrames = await attachPage.locator('.attach-radar img').evaluate(el => {
    const animation = el.getAnimations().find(a => a.animationName === 'atKong')
    if (!animation) return null
    animation.pause()
    animation.currentTime = 200
    const before = Number(getComputedStyle(el).opacity)
    animation.currentTime = 2800
    const after = Number(getComputedStyle(el).opacity)
    return { before, after, iterations: animation.effect.getTiming().iterations }
  })
  assert.ok(attachFrames && attachFrames.before === 0 && attachFrames.after > .95 && attachFrames.iterations === Infinity,
    'Kong must appear after the connection starts in an infinite loop')
  await attachContext.close()
  const narrowContext = await browser.newContext({ viewport: { width: 320, height: 800 } })
  const narrowPage = await narrowContext.newPage()
  await narrowPage.goto(origin)
  assert.equal(await narrowPage.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false,
    'larger header and footer must fit narrow phones')
  assert.ok(await narrowPage.locator('.footer').evaluate(el =>
    el.querySelector('.footer-meta').getBoundingClientRect().bottom <= el.getBoundingClientRect().bottom),
  'footer content must fit narrow phones')
  await narrowContext.close()
  const layoutContext = await browser.newContext({ reducedMotion: 'reduce' })
  const layoutPage = await layoutContext.newPage()
  await layoutPage.goto(origin)
  await layoutPage.locator('.tmux-bar').getByRole('button', { name: 'Pausar animaciones' }).waitFor()
  await layoutPage.locator('#install').scrollIntoViewIfNeeded()
  await layoutPage.locator('.dl-featured, .dl-mobile').waitFor({ state: 'visible' })
  for (const width of [320, 768, 960, 1080, 1440, 1920]) {
    await layoutPage.setViewportSize({ width, height: 900 })
    await layoutPage.locator('#vpns').scrollIntoViewIfNeeded()
    await layoutPage.waitForFunction(() => !document.querySelector('.tmux-bar').classList.contains('is-footer-visible'))
    await checkArtworkLayout(layoutPage)
    await checkProviderDiagram(layoutPage)
    await checkHeader(layoutPage, 'es')
    if (visuals && [320, 768, 1440].includes(width)) {
      const chrome = await layoutPage.addStyleTag({
        content: '.nav,.skip-link,.tmux-bar,.lang-suggest,.back-to-top,.to-top{visibility:hidden!important}',
      })
      await layoutPage.locator('.providers-diagram').screenshot({ path: resolve(visuals, `provider-diagram-${width}.png`) })
      await layoutPage.locator('#map').screenshot({ path: resolve(visuals, `combined-map-${width}.png`) })
      await layoutPage.locator('#check').screenshot({ path: resolve(visuals, `security-guardian-${width}.png`) })
      await layoutPage.locator('.providers-more > summary').click()
      await layoutPage.locator('.providers-more').screenshot({ path: resolve(visuals, `compatibility-${width}.png`) })
      await layoutPage.locator('.providers-more > summary').click()
      await layoutPage.locator('.footer').screenshot({ path: resolve(visuals, `footer-${width}.png`) })
      await chrome.evaluate(el => el.remove())
      await layoutPage.locator('#vpns').scrollIntoViewIfNeeded()
      await layoutPage.waitForFunction(() => !document.querySelector('.tmux-bar').classList.contains('is-footer-visible'))
    }
    if (visuals && width === 320) await layoutPage.locator('.tmux-bar').screenshot({ path: resolve(visuals, 'terminal-bar-320.png') })
    if (visuals && [320, 768, 1440].includes(width)) {
      await layoutPage.locator('.nav-logo').focus()
      await layoutPage.locator('.nav').screenshot({ path: resolve(visuals, `header-${width}.png`) })
      await layoutPage.locator('.nav-logo').blur()
      await layoutPage.evaluate(() => window.scrollTo(0,
        document.querySelector('#install').getBoundingClientRect().top + scrollY - 140))
      const chrome = await layoutPage.addStyleTag({
        content: '.nav,.skip-link,.tmux-bar,.lang-suggest,.back-to-top{visibility:hidden!important}',
      })
      await layoutPage.evaluate(async () => {
        await new Promise(requestAnimationFrame)
        await new Promise(requestAnimationFrame)
      })
      await layoutPage.screenshot({ path: resolve(visuals, `download-join-${width}.png`) })
      await chrome.evaluate(el => el.remove())
      await layoutPage.evaluate(async () => {
        await new Promise(requestAnimationFrame)
        await new Promise(requestAnimationFrame)
      })
    }
    assert.equal(await layoutPage.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false)
  }
  await layoutPage.setViewportSize({ width: 1440, height: 700 })
  const anchor = async (delta) => layoutPage.evaluate(async delta => {
    const grid = document.querySelector('.security-grid')
    window.scrollTo(0, grid.getBoundingClientRect().top + scrollY + delta)
    await new Promise(requestAnimationFrame)
    await new Promise(requestAnimationFrame)
    const guardian = document.querySelector('#guardian').getBoundingClientRect()
    const terminal = document.querySelector('.security-terminal .terminal').getBoundingClientRect()
    return { gap: terminal.top - guardian.bottom, top: guardian.top,
      position: getComputedStyle(document.querySelector('.security-terminal')).position }
  }, delta)
  const beforeScroll = await anchor(-150)
  const afterScroll = await anchor(50)
  assert.equal(afterScroll.position, 'sticky')
  assert.ok(Math.abs(beforeScroll.gap - afterScroll.gap) < 1 && Math.abs(afterScroll.gap) < 2,
    'guardian must remain attached to the terminal as it scrolls')
  for (const viewport of [{ width: 320, height: 600 }, { width: 1440, height: 700 }]) {
    await layoutPage.setViewportSize(viewport)
    assert.equal(await layoutPage.locator('.footer-inner').evaluate(el => {
      const footer = el.closest('.footer').getBoundingClientRect()
      return [...el.querySelectorAll('a,button')].every(control => {
        const box = control.getBoundingClientRect()
        return box.left >= footer.left && box.right <= footer.right && box.bottom <= footer.bottom
      })
    }), true, 'footer controls must fit on narrow and short screens')
  }
  // Directional hiding must not remove the header from keyboard navigation.
  await layoutPage.setViewportSize({ width: 1365, height: 900 })
  await layoutPage.evaluate(async () => {
    window.scrollTo(0, 0)
    await new Promise(requestAnimationFrame)
    await new Promise(requestAnimationFrame)
  })
  await layoutPage.waitForFunction(() => !document.querySelector('.nav').classList.contains('is-away'))
  await layoutPage.evaluate(() => window.scrollTo(0, 900))
  await layoutPage.waitForFunction(() => document.querySelector('.nav').classList.contains('is-away'))
  await layoutPage.evaluate(() => window.scrollTo(0, 800))
  await layoutPage.waitForFunction(() => !document.querySelector('.nav').classList.contains('is-away'))
  await layoutPage.evaluate(() => window.scrollTo(0, 1000))
  await layoutPage.waitForFunction(() => document.querySelector('.nav').classList.contains('is-away'))
  await layoutPage.locator('.nav-logo').focus()
  await layoutPage.waitForFunction(() => document.querySelector('.nav').getBoundingClientRect().top >= 0)
  assert.equal(await layoutPage.locator('.nav-logo').evaluate(el => el === document.activeElement), true)
  await layoutPage.locator('.nav-logo').blur()
  await switchLanguageAtProviders(layoutPage, '/en/')
  assert.equal(await layoutPage.evaluate(() => localStorage.getItem('kglang')), 'en')
  for (const width of [320, 768, 1440]) {
    await layoutPage.setViewportSize({ width, height: 900 })
    await checkHeader(layoutPage, 'en')
    if (visuals) {
      await layoutPage.locator('.nav-logo').focus()
      await layoutPage.locator('.nav').screenshot({ path: resolve(visuals, `header-en-${width}.png`) })
    }
  }
  await layoutPage.locator('.nav-logo').blur()
  await switchLanguageAtProviders(layoutPage, '/')
  await layoutContext.close()
  for (const [home, guide] of [['/', '/guia'], ['/en/', '/en/guide']]) {
    const navigationContext = await browser.newContext({ viewport: { width: 320, height: 800 }, reducedMotion: 'reduce' })
    const navigationPage = await navigationContext.newPage()
    await navigationPage.goto(origin + home)
    await navigationPage.locator('#hood a').click()
    await navigationPage.waitForURL(origin + guide + '#technical-details')
    await navigationPage.waitForFunction(() => {
      const top = document.querySelector('#technical-details').getBoundingClientRect().top
      return top >= 0 && top < innerHeight / 2
    })
    assert.equal(await navigationPage.locator('#technical-details dt').count(), 9)
    await navigationPage.locator('.guide-return').click()
    await navigationPage.waitForURL(origin + home + '#hood')
    await navigationPage.waitForFunction(() => {
      const top = document.querySelector('#hood').getBoundingClientRect().top
      return top > -innerHeight / 2 && top < innerHeight / 2
    })
    await navigationPage.locator('.providers-more > summary').click()
    const scrollRegion = navigationPage.locator('.providers-table-scroll')
    await scrollRegion.focus()
    await navigationPage.keyboard.press('ArrowRight')
    await navigationPage.waitForFunction(() => document.querySelector('.providers-table-scroll').scrollLeft > 0)
    const bar = navigationPage.locator('.tmux-bar')
    await bar.locator('a').first().focus()
    await navigationPage.locator('.footer').scrollIntoViewIfNeeded()
    await navigationPage.waitForFunction(() => document.querySelector('.tmux-bar').classList.contains('is-footer-visible'))
    assert.equal(await bar.isVisible(), true, 'focused navigation stays visible')
    await bar.locator('a').first().blur()
    await navigationPage.waitForFunction(() => getComputedStyle(document.querySelector('.tmux-bar')).visibility === 'hidden')
    assert.equal(await navigationPage.locator('.footer nav a[data-site-page]').count(), 5)
    const footerMotion = navigationPage.locator('.footer .motion-control')
    await footerMotion.click()
    assert.equal(await navigationPage.locator('html').getAttribute('data-motion-paused'), '')
    assert.match(await footerMotion.getAttribute('aria-label'), /Reanudar|Resume/)
    await navigationPage.evaluate(() => window.scrollTo(0, 0))
    await navigationPage.waitForFunction(() => !document.querySelector('.tmux-bar').classList.contains('is-footer-visible'))
    assert.match(await bar.locator('.motion-control').getAttribute('aria-label'), /Reanudar|Resume/)
    assert.equal(await bar.isVisible(), true, 'navigation returns after scrolling up')
    await navigationContext.close()
  }
  if (visuals) {
    const icons = await browser.newPage({ viewport: { width: 640, height: 220 } })
    await icons.setContent(`<body style="margin:0;font:14px system-ui;display:flex">
      ${['#f4f7f5', '#0b2538'].map(background => `<div style="background:${background};color:${background === '#0b2538' ? '#f4f7f5' : '#0b2538'};padding:24px;width:50%">
        <p>16 / 20 / 32 / 64 px</p><div style="display:flex;align-items:center;gap:24px">
        ${[16, 20, 32, 64].map(px => `<img src="${origin}/favicon-face-${px === 20 ? 32 : px}.png" width="${px}" height="${px}">`).join('')}
        </div></div>`).join('')}</body>`)
    await icons.locator('img').evaluateAll(imgs => Promise.all(imgs.map(img => img.decode())))
    await icons.screenshot({ path: resolve(visuals, 'favicon-native-sizes.png') })
    await icons.close()
  }
  const staticContext = await browser.newContext({ javaScriptEnabled: false })
  for (const [path, lang, kind] of entries) {
    const page = await staticContext.newPage()
    assert.equal((await page.goto(origin + path)).status(), 200)
    assert.equal(await page.locator('h1').count(), 1)
    assert.ok((await page.locator('main').innerText()).length > 300)
    if (kind === 'guide') {
      assert.equal(await page.locator('#no-script-platforms').isVisible(), true)
      assert.equal(await page.locator('#technical-details dt').count(), 9)
      assert.equal(await page.locator('.guide-return').getAttribute('href'), lang === 'es' ? '/#hood' : '/en/#hood')
    }
    if (kind === 'home') {
      assert.equal(await page.locator('.attach-radar img').evaluate(el => getComputedStyle(el).opacity), '1')
      assert.equal(await page.locator('.hero-contour').evaluate(el => getComputedStyle(el, '::before').animationName), 'none')
      await page.locator('.providers-more > summary').click()
      await page.locator('.providers-table').waitFor({ state: 'visible' })
      assert.equal(await page.locator('.security-terminal #guardian').count(), 1)
      assert.equal(await page.locator('#hood a').getAttribute('href'), lang === 'es' ? '/guia#technical-details' : '/en/guide#technical-details')
    }
    await page.close()
  }
  const notFound = await staticContext.newPage()
  assert.equal((await notFound.goto(origin + '/not-a-page')).status(), 404)
  assert.match(await notFound.locator('body').innerText(), /404/)
  await staticContext.close()
  if (visuals) await writeFile(resolve(visuals, 'browser-measurements.json'), JSON.stringify(measurements, null, 2))
  console.log(`hydration: ${runs} interactive + 11 no-JS/404 runs; CSP, looping motion, pause and live reduced motion passed`)
} finally {
  if (browser) await browser.close()
  await new Promise(resolve => server.close(resolve))
}
