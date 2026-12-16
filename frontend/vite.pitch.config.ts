import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [vue()],
  envDir: false,
  envPrefix: 'PITCH_PUBLIC_',
  define: {
    __PITCH_CATALOG__: process.env.PITCH_CATALOG,
    'import.meta.env.VITE_PITCH': '"1"',
  },
  worker: { format: 'es' },
  build: {
    outDir: 'dist/pitch',
    copyPublicDir: false,
    assetsInlineLimit: 10_000_000,
    cssCodeSplit: false,
    modulePreload: false,
    rolldownOptions: { input: 'pitch.html', output: { codeSplitting: false } },
  },
})
