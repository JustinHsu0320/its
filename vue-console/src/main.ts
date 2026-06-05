/**
 * 應用程式入口
 *
 * 符合規範（AGENT_SKILL_FRONTEND）：
 * - §14.1 全域錯誤處理：Vue errorHandler + unhandledrejection
 * - §2.1  匯入順序：Vue → Plugin → 元件 → 樣式
 */
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './assets/css/main.css'
import VueApexCharts from 'vue3-apexcharts'
import 'vue-sonner/style.css'
import 'iconify-icon'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(VueApexCharts)

// §14.1：最後防線 — 元件內未捕獲的錯誤
app.config.errorHandler = (err, instance, info) => {
  if (import.meta.env.DEV) {
    console.error('[Vue Error]', err, '\nInfo:', info)
  }
  // TODO §14.3：生產環境改送遠端日誌（Sentry）
}

window.addEventListener('unhandledrejection', (event) => {
  if (import.meta.env.DEV) {
    console.error('[Unhandled Promise Rejection]', event.reason)
  }
})

app.mount('#app')
