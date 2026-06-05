/**
 * Vite 建置設定
 *
 * 符合規範：
 * - §7.2  生產環境安全：關閉 source map、移除 console/debugger
 * - §7.6  資料外洩防護：Vue DevTools 僅在開發環境啟用
 * - §15.3 建置優化：vendor 分塊、chunk 大小警告
 *
 * 說明：
 * 為什麼生產環境要關閉 source map？
 * → Source map 會暴露完整原始碼，攻擊者可以輕鬆找到安全漏洞。
 *
 * 為什麼要移除 console.log？
 * → console.log 可能輸出敏感資訊（Token、使用者資料），
 *   生產環境下這些資訊會在使用者的瀏覽器 DevTools 中被看到。
 */
import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'
// Vite 7 不自動讀取外部 postcss.config.js，需明確 import 並內嵌設定
import tailwindcss from 'tailwindcss'
import autoprefixer from 'autoprefixer'

export default defineConfig(({ mode }) => ({
  css: {
    postcss: {
      plugins: [
        tailwindcss({ config: './tailwind.config.js' }),
        autoprefixer(),
      ],
    },
  },
  plugins: [
    vue(),
    // §7.6：Vue DevTools 僅在開發環境啟用，生產環境禁用
    // 說明：DevTools 讓人可以查看和修改 Pinia store 的狀態，
    // 生產環境開著會讓使用者看到所有內部狀態。
    ...(mode === 'development' ? [vueDevTools()] : []),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    // §7.2：生產環境不生成 source map（防止暴露原始碼）
    sourcemap: false,

    // §7.2：移除 console 和 debugger（防止敏感資訊洩漏）
    // 說明：
    // esbuild 是 Vite 預設的壓縮器（比 terser 快），
    // drop 選項會在壓縮時移除指定的函式呼叫。
    esbuild: {
      drop: mode === 'production' ? ['console', 'debugger'] : [],
    },

    // §15.3：chunk 大小超過 500KB 時警告（鼓勵拆分）
    chunkSizeWarningLimit: 500,
  },
}))
