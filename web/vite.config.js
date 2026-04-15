import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(() => {
  const devProxyTarget = process.env.VITE_DEV_API_PROXY_TARGET || 'http://localhost:10030'

  return {
    plugins: [react()],
    build: {
      chunkSizeWarningLimit: 2000,
    },
    server: {
      port: 3000,
      historyApiFallback: true,
      proxy: {
        '/v1/api': {
          target: devProxyTarget,
          changeOrigin: true,
        }
      }
    },
    preview: {
      port: 3000,
      host: '0.0.0.0',
      historyApiFallback: true,
    },
  }
})
