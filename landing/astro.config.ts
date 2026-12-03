import { defineConfig } from 'astro/config'
import react from '@astrojs/react'
import { resolve } from 'node:path'
import { latestRelease } from './scripts/latest-release'
import { githubStars } from './scripts/github-stars'

export default defineConfig({
  site: 'https://kongtrol.app',
  output: 'static',
  trailingSlash: 'ignore',
  integrations: [react()],
  build: { format: 'file', assets: 'assets', inlineStylesheets: 'always' },
  vite: {
    define: {
      __LATEST_RELEASE__: JSON.stringify(await latestRelease()),
      __GITHUB_STARS__: JSON.stringify(await githubStars()),
    },
    resolve: { alias: { '@brand': resolve(import.meta.dirname, '..', 'assets', 'brand') } },
  },
})
