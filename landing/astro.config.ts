import { defineConfig } from 'astro/config'
import react from '@astrojs/react'
import { resolve } from 'node:path'
import { latestRelease } from './scripts/latest-release'

export default defineConfig({
  site: 'https://kongtrol.app',
  output: 'static',
  trailingSlash: 'ignore',
  integrations: [react()],
  build: { format: 'file', assets: 'assets', inlineStylesheets: 'always' },
  vite: {
    define: { __LATEST_RELEASE__: JSON.stringify(await latestRelease()) },
    resolve: { alias: { '@brand': resolve(import.meta.dirname, '..', 'assets', 'brand') } },
  },
})
