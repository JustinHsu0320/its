/**
 * §10.2 閒置登出 Composable
 *
 * 符合規範：
 * - §10.2 閒置超時：使用者超過指定時間無操作，自動登出並導向登入頁
 * - §5.2  安全控制：登出時清除所有 Token
 *
 * 說明：
 * 「閒置超時」是資安常見要求：如果使用者離開電腦卻沒登出，
 * 系統會在一定時間後自動登出，避免別人直接操作已登入的畫面。
 *
 * 偵測方式：監聽 mousemove、keydown、click、scroll、touchstart 等事件，
 * 只要有任何一個觸發就代表使用者仍在操作，重設計時器。
 *
 * 使用方式（在 App.vue 或 Layout 元件中）：
 *   import { useIdleTimeout } from '@/composables/useIdleTimeout'
 *   useIdleTimeout({
 *     timeoutMs: 30 * 60 * 1000,  // 30 分鐘
 *     onTimeout: () => authStore.logout(),
 *   })
 */
import { onMounted, onUnmounted } from 'vue'

/** §10.2 閒置超時設定介面 */
export interface IdleTimeoutOptions {
  /** 閒置多少毫秒後觸發（預設 30 分鐘 = 1,800,000 ms） */
  timeoutMs?: number
  /** 超時後要執行的動作（通常是登出 + 導向登入頁） */
  onTimeout: () => void
  /** 是否在 mount 時立即啟動（預設 true） */
  immediate?: boolean
}

/** §10.2：需要監聽的使用者互動事件 */
const ACTIVITY_EVENTS: (keyof DocumentEventMap)[] = [
  'mousemove',
  'keydown',
  'click',
  'scroll',
  'touchstart',
]

/**
 * §10.2 閒置超時 Composable。
 *
 * 在元件掛載時開始計時，使用者有任何操作就重設計時器。
 * 元件卸載時自動清理事件監聽和計時器（防止記憶體洩漏）。
 */
export function useIdleTimeout(options: IdleTimeoutOptions) {
  const {
    timeoutMs = 30 * 60 * 1000,  // §10.2：預設 30 分鐘
    onTimeout,
    immediate = true,
  } = options

  let timer: ReturnType<typeof setTimeout> | null = null

  /** 重設計時器 — 每次使用者操作時呼叫 */
  function resetTimer() {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => {
      onTimeout()
    }, timeoutMs)
  }

  /** 開始監聽使用者活動 */
  function start() {
    // 說明：
    // { passive: true } 表示這些監聽器不會呼叫 preventDefault()，
    // 瀏覽器可以優化滾動效能（尤其在行動裝置上）。
    ACTIVITY_EVENTS.forEach((event) => {
      document.addEventListener(event, resetTimer, { passive: true })
    })
    resetTimer() // 立即開始第一次計時
  }

  /** 停止監聽並清理資源 */
  function stop() {
    ACTIVITY_EVENTS.forEach((event) => {
      document.removeEventListener(event, resetTimer)
    })
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  }

  // §4.1：元件生命週期管理 — mount 時啟動，unmount 時清理
  onMounted(() => {
    if (immediate) start()
  })

  onUnmounted(() => {
    stop()
  })

  return { start, stop, resetTimer }
}
