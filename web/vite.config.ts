import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    react(),
    // Go a besoin de dist/ pour compiler : la construction le vide, ceci y remet son fichier.
    { name: 'garder-dist', generateBundle() { this.emitFile({ type: 'asset', fileName: '.gitkeep', source: '' }) } },
  ],
  build: { chunkSizeWarningLimit: 900 }, // three.js dépasse à lui seul la limite par défaut
  server: { proxy: { '/api': 'http://127.0.0.1:8080' } },
})
