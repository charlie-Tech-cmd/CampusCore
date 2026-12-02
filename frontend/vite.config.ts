import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    proxy: {
      '/api': {
        target: process.env.CAMPUSCORE_API_PROXY ?? 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})