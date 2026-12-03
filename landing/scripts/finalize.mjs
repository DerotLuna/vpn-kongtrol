import { createHash } from 'node:crypto'
import { readFile, writeFile, readdir, rename, mkdir } from 'node:fs/promises'
import { resolve } from 'node:path'

const dist = resolve(import.meta.dirname, '..', 'dist')
await mkdir(resolve(dist, 'en'), { recursive: true })
await rename(resolve(dist, 'en.html'), resolve(dist, 'en', 'index.html'))
export async function htmlFiles(dir) {
  const files = []
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = resolve(dir, entry.name)
    if (entry.isDirectory()) files.push(...await htmlFiles(path))
    else if (entry.name.endsWith('.html')) files.push(path)
  }
  return files
}

const scripts = new Set()
const files = await htmlFiles(dist)
const fontCSS = (await readFile(resolve(dist, 'index.html'), 'utf8'))
  .match(/<style[^>]*>([\s\S]*?)<\/style>/g)?.join('\n').match(/@font-face\{[^}]*\}/g)?.join('\n') ?? ''
const notFound = resolve(dist, '404.html')
const palette = await readFile(resolve(import.meta.dirname, '..', '..', 'assets', 'brand', 'palette.css'), 'utf8')
if (!fontCSS) throw new Error('The 404 must use the bundled font faces')
await writeFile(notFound, (await readFile(notFound, 'utf8'))
  .replace('/* FONT_FACES */', fontCSS).replace('/* PALETTE */', palette))

for (const path of files) {
  const html = await readFile(path, 'utf8')
  for (const match of html.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/g)) {
    if (/\bsrc=/.test(match[1]) || /\btype=["']application\/ld\+json["']/.test(match[1])) continue
    scripts.add(`'sha256-${createHash('sha256').update(match[2]).digest('base64')}'`)
  }
}
let headers = await readFile(resolve(dist, '_headers'), 'utf8')
headers = headers.replace(/script-src [^;]+;/, `script-src 'self' ${[...scripts].sort().join(' ')};`)
await writeFile(resolve(dist, '_headers'), headers)
console.log(`finalize: ${files.length} static HTML files; ${scripts.size} exact CSP script hashes`)
