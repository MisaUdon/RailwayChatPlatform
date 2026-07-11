import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    // 开发时将接口转发给 Go，前端代码始终使用同源的 /api 地址。
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  build: {
    // 构建产物进入 Go 的嵌入目录，随后由 go:embed 打入可执行文件。
    outDir: '../backend/internal/app/web',
    emptyOutDir: true,
  },
})
