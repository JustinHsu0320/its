/**
 * 應用程式入口（OSS 技師端 App）
 * §14.1 全域錯誤處理；§2.1 匯入順序
 */
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './assets/css/main.css'
import 'vue-sonner/style.css'
import 'iconify-icon'

const app = createApp(App)
app.use(createPinia())
app.use(router)

app.config.errorHandler = (err, _instance, info) => {
  if (import.meta.env.DEV) console.error('[Vue Error]', err, '\nInfo:', info)
}
window.addEventListener('unhandledrejection', (e) => {
  if (import.meta.env.DEV) console.error('[Unhandled Rejection]', e.reason)
})

app.mount('#app')
