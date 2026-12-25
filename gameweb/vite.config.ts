import path from 'node:path'
import { fileURLToPath } from 'node:url'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

const rootDir = path.dirname(fileURLToPath(import.meta.url))

export default defineConfig({
  resolve: {
    alias: {
      '@': path.resolve(rootDir, 'src'),
    },
  },
  plugins: [react()],
  server: {
    port: 5175,
    strictPort: true,
    proxy: {
      '/uploads': { target: 'http://127.0.0.1:8090', changeOrigin: true },
      '/media': { target: 'http://127.0.0.1:8091', changeOrigin: true },
      '/api': { target: 'http://127.0.0.1:8091', changeOrigin: true },
      '/ws': {
        target: 'http://127.0.0.1:8091',
        changeOrigin: true,
        ws: true,
        timeout: 0,
        proxyTimeout: 0,
      },
      '/health': { target: 'http://127.0.0.1:8091', changeOrigin: true },
    },
  },
})
