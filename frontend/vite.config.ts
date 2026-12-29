import { readFileSync, writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv, type Plugin } from 'vite'

const HAXBALL_HOST_PERMISSION = '*://*.haxball.com/*'

function toApiHostPermission(apiBaseUrl: string): string {
  let url: URL
  try {
    url = new URL(apiBaseUrl)
  } catch {
    throw new Error('VITE_API_BASE_URL must be an absolute http(s) URL.')
  }
  if (
    (url.protocol !== 'http:' && url.protocol !== 'https:') ||
    url.username !== '' ||
    url.password !== '' ||
    url.search !== '' ||
    url.hash !== ''
  ) {
    throw new Error('VITE_API_BASE_URL must be an absolute http(s) URL without credentials, query or hash.')
  }
  return `${url.origin}/*`
}

function extensionManifestPlugin(apiHostPermission: string | null): Plugin {
  let manifestPath = ''
  return {
    name: 'haxball-kits-extension-manifest',
    apply: 'build',
    configResolved(config) {
      manifestPath = resolve(config.root, config.build.outDir, 'manifest.json')
    },
    closeBundle() {
      const manifest = JSON.parse(readFileSync(manifestPath, 'utf8')) as { host_permissions?: string[] }
      manifest.host_permissions = Array.from(new Set([
        ...(manifest.host_permissions ?? []),
        HAXBALL_HOST_PERMISSION,
        ...(apiHostPermission ? [apiHostPermission] : []),
      ]))
      writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`)
    },
  }
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  const backend = env.VITE_COMMUNITY_BACKEND?.trim() || 'mock'
  if (backend !== 'mock' && backend !== 'http') {
    throw new Error('VITE_COMMUNITY_BACKEND must be "mock" or "http".')
  }

  let apiHostPermission: string | null = null
  if (backend === 'http') {
    const apiBaseUrl = env.VITE_API_BASE_URL?.trim()
    if (!apiBaseUrl) {
      throw new Error('VITE_API_BASE_URL is required when VITE_COMMUNITY_BACKEND=http.')
    }
    apiHostPermission = toApiHostPermission(apiBaseUrl)
  }

  return {
    plugins: [react(), extensionManifestPlugin(apiHostPermission)],
  }
})
