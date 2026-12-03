import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { createHash } from 'node:crypto'
import { JSDOM } from 'jsdom'
import assert from 'node:assert/strict'
import { githubStars } from './github-stars.ts'

for (const value of [0, 42, 12345]) {
  assert.equal(await githubStars(async () => Response.json({ stargazers_count: value })), value)
}
for (const value of [null, {}, { stargazers_count: '42' }, { stargazers_count: -1 }, { stargazers_count: 1.5 }]) {
  assert.equal(await githubStars(async () => Response.json(value)), null)
}
assert.equal(await githubStars(async () => new Response('', { status: 403 })), null)
assert.equal(await githubStars(async () => { throw new Error('offline') }), null)

const dist = resolve(import.meta.dirname, '..', 'dist')
const pages = [
  ['home', '', '', 'index.html', 'en/index.html'],
  ['guide', 'guia', 'guide', 'guia.html', 'en/guide.html'],
  ['terms', 'terminos', 'terms', 'terminos.html', 'en/terms.html'],
  ['privacy', 'privacidad', 'privacy', 'privacidad.html', 'en/privacy.html'],
  ['security', 'seguridad', 'security', 'seguridad.html', 'en/security.html'],
]
const headers = await readFile(resolve(dist, '_headers'), 'utf8')
const titles = new Set()
for (const [, es, en, esFile, enFile] of pages) {
  const urls = { es: `https://kongtrol.app/${es}`, en: `https://kongtrol.app/en/${en}` }
  for (const [lang, file] of [['es', esFile], ['en', enFile]]) {
    const html = await readFile(resolve(dist, ...file.split('/')), 'utf8')
    const dom = new JSDOM(html)
    const doc = dom.window.document
    assert.equal(doc.documentElement.lang, lang)
    assert.equal(doc.querySelectorAll('h1').length, 1, `${file}: one h1`)
    const navigation = [...doc.querySelectorAll('.tmux-windows a')]
    assert.equal(navigation.length, 5, `${file}: persistent global navigation`)
    assert.equal(navigation.filter(a => a.getAttribute('aria-current') === 'page').length, 1)
    assert.equal(new URL(navigation.find(a => a.getAttribute('aria-current') === 'page').href, urls[lang]).href, urls[lang])
    const footerNavigation = [...doc.querySelectorAll('.footer nav a[data-site-page]')]
    assert.deepEqual(footerNavigation.map(a => a.getAttribute('href')), navigation.map(a => a.getAttribute('href')),
      `${file}: footer provides the same localized destinations`)
    assert.equal(footerNavigation.filter(a => a.getAttribute('aria-current') === 'page').length, 1)
    assert.match(doc.querySelector('.nav-brand').textContent, /Kongtrol\s*beta/i, `${file}: static name and beta`)
    if (file === 'index.html' || file === 'en/index.html') {
      assert.equal(doc.querySelectorAll('.guide-mobile-nav,.guide-sidebar,.home-jump').length, 0,
        `${file}: no homepage section menu, including without JavaScript`)
    }
    assert.ok(doc.querySelector('main').textContent.trim().length > 2000, `${file}: static content`)
    assert.equal(doc.querySelector('link[rel=canonical]').href, urls[lang])
    for (const alternate of ['es', 'en', 'x-default']) assert.equal(
      doc.querySelector(`link[hreflang="${alternate}"]`).href, urls[alternate === 'x-default' ? 'en' : alternate])
    assert.ok(doc.querySelector('meta[name=description]').content.length > 50)
    assert.equal(doc.querySelectorAll('link[rel=icon]').length, 3, `${file}: dedicated small-size face favicons`)
    for (const px of [16, 32, 64]) {
      const favicon = doc.querySelector(`link[rel=icon][sizes="${px}x${px}"]`)
      assert.equal(favicon?.type, 'image/png', `${file}: original-color face favicon`)
      assert.equal(favicon.getAttribute('href'), `/favicon-face-${px}.png`)
      const image = await readFile(resolve(dist, `favicon-face-${px}.png`))
      assert.equal(image.readUInt32BE(16), px, `${file}: favicon pixel width matches its declaration`)
      assert.equal(image.readUInt32BE(20), px, `${file}: favicon pixel height matches its declaration`)
    }
    assert.ok(!titles.has(doc.title), `${file}: unique title`)
    titles.add(doc.title)
    assert.equal(doc.querySelector('meta[property="og:image:width"]').content, '1200')
    assert.equal(doc.querySelector('meta[property="og:image:height"]').content, '630')
    const socialImage = `https://kongtrol.app/og-1200x630${lang === 'en' ? '.en' : ''}.jpg`
    assert.equal(doc.querySelector('meta[property="og:image"]').content, socialImage, `${file}: localized OG`)
    assert.equal(doc.querySelector('meta[name="twitter:image"]').content, socialImage, `${file}: localized Twitter image`)
    assert.equal(doc.querySelector('meta[property="og:image:type"]').content, 'image/jpeg')
    const imageAlt = doc.querySelector('meta[property="og:image:alt"]').content
    assert.ok(imageAlt.includes(lang === 'es' ? 'todas tus VPN' : 'all your VPNs'), `${file}: localized image alternative`)
    assert.ok(imageAlt.includes(lang === 'es' ? 'bajo tu Kongtrol' : 'under your Kongtrol'), `${file}: branded social promise`)
    assert.equal(doc.querySelector('meta[name="twitter:image:alt"]').content, imageAlt)
    await readFile(resolve(dist, new URL(socialImage).pathname.slice(1)))
    JSON.parse(doc.querySelector('script[type="application/ld+json"]').textContent)
    assert.equal(doc.querySelectorAll('link[rel=preload][as=font]').length, 2)
    for (const image of doc.querySelectorAll('img')) {
      assert.ok(image.hasAttribute('alt') && image.width && image.height, `${file}: image dimensions and alternative`)
    }
    for (const script of doc.querySelectorAll('script:not([src]):not([type="application/ld+json"])')) {
      const hash = createHash('sha256').update(script.textContent).digest('base64')
      assert.ok(headers.includes(`'sha256-${hash}'`), `${file}: CSP script hash`)
    }
    for (const asset of doc.querySelectorAll('script[src],img[src],link[rel=preload]')) {
      const href = asset.getAttribute('src') ?? asset.getAttribute('href')
      assert.ok(href.startsWith('/'), `${file}: same-origin asset ${href}`)
      await readFile(resolve(dist, ...href.slice(1).split('/')))
    }
    assert.equal(doc.querySelector('#root'), null, `${file}: no whole-page React root`)
    dom.window.close()
  }
}
const sitemap = await readFile(resolve(dist, 'sitemap.xml'), 'utf8')
assert.ok(sitemap.includes('https://kongtrol.app/en/guide'))
assert.ok(!sitemap.includes('.html'))
assert.ok(!headers.match(/script-src[^;]*unsafe-inline/))
console.log('seo: 10 static localized pages; canonical, hreflang, schema, images, fonts, sitemap and CSP passed')
