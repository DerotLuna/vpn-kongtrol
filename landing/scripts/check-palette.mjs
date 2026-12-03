import { readFile } from 'node:fs/promises'
import assert from 'node:assert/strict'

const css = await readFile(new URL('../../assets/brand/palette.css', import.meta.url), 'utf8')
const blocks = [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].slice(1)
const names = ['petroleum', 'mineral', 'jade band']
const rgb = value => {
  if (value.startsWith('#')) return value.slice(1).match(/../g).map(n => parseInt(n, 16))
  return value.match(/[\d.]+/g).map(Number)
}
const luminance = color => color.slice(0, 3).map(n => {
  const v = n / 255
  return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
}).reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0)
const contrast = (a, b) => {
  const values = [luminance(a), luminance(b)].sort((a, b) => b - a)
  return (values[0] + 0.05) / (values[1] + 0.05)
}
let checks = 0
const failures = []
for (const [index, block] of blocks.entries()) {
  const tokens = Object.fromEntries([...block[2].matchAll(/--([\w-]+):\s*([^;]+);/g)].map(m => [m[1], m[2]]))
  const color = key => rgb(tokens[key].replace(/var\(--([\w-]+)\)/g, (_, key) => tokens[key]))
  const check = (foreground, background, minimum, label) => {
    const ratio = contrast(foreground, background)
    if (ratio < minimum) failures.push(`${names[index]}: ${label} ${ratio.toFixed(2)}:1, requires ${minimum}:1`)
    checks++
  }
  for (const surface of ['bg', 'surface', 'surface-2', 'surface-3']) {
    for (const text of ['text', 'text-muted', 'text-dim', 'signal', 'steel', 'live', 'caution', 'danger']) {
      check(color(text), color(surface), 4.5, `${text} on ${surface}`)
    }
    check(color('signal'), color(surface), 3, `focus on ${surface}`)
    check(color('border-2'), color(surface), 3, `control outline on ${surface}`)
    for (const soft of ['signal-soft', 'live-soft', 'caution-soft', 'steel-soft']) {
      const overlay = color(soft)
      const background = color(surface).map((n, i) => n * (1 - overlay[3]) + overlay[i] * overlay[3])
      for (const text of ['text', 'text-muted', 'text-dim']) {
        check(color(text), background, 4.5, `${text} on ${surface}/${soft}`)
      }
    }
  }
  for (const surface of ['surface', 'surface-2']) {
    const overlay = color('signal')
    const background = color(surface).map((n, i) => n * 0.8 + overlay[i] * 0.2)
    for (const text of ['text', 'text-muted', 'text-dim']) check(color(text), background, 4.5, `${text} on selected menu ${surface}`)
  }
  for (const icon of ['live-inverse', 'danger-inverse']) check(color(icon), color('text'), 3, `inverse notice ${icon}`)
  for (const fill of ['signal-fill', 'signal-hi']) check(color('on-signal'), color(fill), 4.5, `filled action ${fill}`)
}
for (const [foreground, background] of [
  ['#f4f7f5', '#103044'], ['#b6cbd1', '#103044'], ['#b6cbd1', '#0b2538'], ['#42d6ac', '#153b4f'],
]) {
  const ratio = contrast(rgb(foreground), rgb(background))
  if (ratio < 4.5) failures.push(`section menu: ${foreground} on ${background} ${ratio.toFixed(2)}:1`)
  checks++
}
assert.deepEqual(failures, [])
console.log(`palette: ${checks} WCAG contrast checks passed`)
