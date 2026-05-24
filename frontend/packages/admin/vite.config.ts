/*
 * @Author: fukaidong
 * @Description: -
 * @Date: 2026-05-15
 * @LastEditTime: 2026-05-25
 */
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      '@shared': resolve(__dirname, '../shared/src')
    }
  },
  build: {
    outDir: '../../dist/admin'
  },
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:32767',
        changeOrigin: true,
        secure: false
      }
    }
  }
})
