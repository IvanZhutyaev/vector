import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  // .env лежит в корне монорепо (envDir: '..'), читаем его и для proxy-target.
  const env = loadEnv(mode, '..', '')
  const proxyTarget =
    env.VITE_API_PROXY_TARGET || process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'
  return {
    plugins: [vue()],
    envDir: '..',
    server: {
      host: true,
      port: 5173,
      proxy: {
        // Same-origin API: фронт ходит на /api/v1/*, vite проксирует в backend.
        // Так работает с любого устройства в LAN и без CORS-настроек.
        '/api': {
          target: proxyTarget,
          changeOrigin: true,
          // X-Forwarded-For с реальным IP клиента — backend rate-limit
          // считает лимиты по нему, а не по IP прокси.
          xfwd: true,
        },
      },
    },
  }
})
