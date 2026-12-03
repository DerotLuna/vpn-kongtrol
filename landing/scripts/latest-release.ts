import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'

const cache = resolve(import.meta.dirname, '..', 'node_modules', '.cache', 'kongtrol-latest-release.json')
const stable = /^v\d+\.\d+\.\d+$/

export async function latestRelease(): Promise<string | null> {
  if (process.env.KONGTROL_RELEASE && stable.test(process.env.KONGTROL_RELEASE)) return process.env.KONGTROL_RELEASE
  let cached: string | null = null
  try {
    const saved = JSON.parse(readFileSync(cache, 'utf8')) as { tag: string | null; at: number }
    if (saved.tag && stable.test(saved.tag)) cached = saved.tag
    if (Date.now() - saved.at < 3_600_000) return cached
  } catch { /* first build */ }
  let tag = cached
  try {
    const response = await fetch('https://api.github.com/repos/DerotLuna/vpn-kongtrol/releases/latest', {
      headers: { Accept: 'application/vnd.github+json', 'User-Agent': 'kongtrol-landing-build' },
      signal: AbortSignal.timeout(5000),
    })
    if (response.ok) {
      const release = await response.json() as { tag_name?: string }
      if (release.tag_name && stable.test(release.tag_name)) tag = release.tag_name
    }
  } catch { /* offline: use cache or git */ }
  if (!tag) {
    try {
      const gitTag = execFileSync('git', ['describe', '--tags', '--abbrev=0', '--exclude', '*-*'], {
        cwd: resolve(import.meta.dirname, '..'), stdio: ['ignore', 'pipe', 'ignore'],
      }).toString().trim()
      if (stable.test(gitTag)) tag = gitTag
    } catch { /* shallow checkout */ }
  }
  mkdirSync(dirname(cache), { recursive: true })
  writeFileSync(cache, JSON.stringify({ tag, at: Date.now() }))
  return tag
}
