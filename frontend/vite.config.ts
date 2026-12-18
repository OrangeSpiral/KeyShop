import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    // Same-origin in development too: the browser calls /api/... on the Vite
    // server, which forwards to the Go API. In production, Vercel rewrites do the same.
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
