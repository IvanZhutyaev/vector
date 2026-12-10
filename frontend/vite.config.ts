import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [vue()],
  envDir: '..',
  server: {
    host: true,
    port: 5173,
  },
})
