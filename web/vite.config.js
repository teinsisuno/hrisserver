import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'
import fs from 'node:fs'

// Read APP_PORT from api/.env so the dev proxy follows the same port as the API.
function readAppPort() {
  const envPath = fileURLToPath(new URL('../api/.env', import.meta.url))
  if (!fs.existsSync(envPath)) return '8070'
  const line = fs
    .readFileSync(envPath, 'utf8')
    .split(/\r?\n/)
    .map((l) => l.trim())
    .find((l) => l.startsWith('APP_PORT='))
  if (!line) return '8070'
  const value = line.slice('APP_PORT='.length).trim().replace(/^["']|["']$/g, '')
  return value || '8070'
}

const apiTarget = `http://127.0.0.1:${readAppPort()}`

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    proxy: {
      '/api': apiTarget,
      '/storage': apiTarget,
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
})
