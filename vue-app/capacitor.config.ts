import type { CapacitorConfig } from '@capacitor/cli'

/**
 * Capacitor 設定 — OSS 技師端 App
 *
 * webDir 指向 Vite 的建置輸出（`npm run build` → dist/）。
 * 打包步驟見 README.md「打包成 iOS / Android」。
 *
 * 註：原生 App 內沒有 Vite dev proxy，正式連線請把 .env(.production) 的
 *     VITE_API_BASE_URL 設成「絕對網址」（例：https://api.oss.example/api/v1），
 *     並確保後端 CORS 允許 capacitor://localhost 與 https://localhost。
 */
const config: CapacitorConfig = {
  appId: 'example.oss.tech',
  appName: 'OSS 技師端',
  webDir: 'dist',
  backgroundColor: '#0081ff',
  ios: {
    contentInset: 'always',
  },
  android: {
    allowMixedContent: false,
  },
  // 本地開發時可改用即時重載（手機與電腦同網段）：
  // server: { url: 'http://192.168.x.x:5173', cleartext: true },
}

export default config
