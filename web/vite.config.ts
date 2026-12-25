import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [svelte()],
  build: { target: 'es2022' },
  // `npm run dev` expects the Go server on its default port.
  server: { proxy: { '/api': 'http://localhost:8080' } },
})
