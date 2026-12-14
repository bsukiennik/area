import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    // Listen on all interfaces so the dev server is reachable from the host
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    // Accept hostnames other than localhost (e.g. a custom domain or service name)
    allowedHosts: true,
  },
})
