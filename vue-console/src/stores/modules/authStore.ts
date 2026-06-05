/**
 * Auth Store — PASETO Token 認證（對應 OSS Go API /auth/*）
 *
 * 符合規範（AGENT_SKILL_FRONTEND）：
 * - §5.1  Setup Store（Composition 風格）
 * - §5.2  Token 安全：Access Token 僅存記憶體（lib/api.ts 閉包），Refresh Token 在 localStorage
 * - §5.2  狀態變更唯一途徑：組件只能透過 actions 修改 store
 * - §10.1 安全登入流程；§10.2 閒置 30 分鐘自動登出
 *
 * 註：OSS 後端僅 login / refresh / me / change-password / logout（無 2FA），
 *     故此 store 較 set-usc 精簡，移除 OTP / Magic Link 流程。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi, isOTPRequired, getAccessToken, setTokens, api } from '@/lib/api'
import router from '@/router'

/** 後端回傳的使用者資訊（對應 dto.UserInfo） */
export interface AuthUser {
  user_id: string
  email: string
  display_name?: string
  roles: string[]
  permissions: string[]
}

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'
/** 帳號簡寫展開網域（admin → admin@oss.example） */
const DEFAULT_DOMAIN = 'oss.example'
/** 離線示範模式（無後端時，任意帳密即可登入） */
const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'
const MOCK_USER: AuthUser = {
  user_id: 'mock-admin', email: 'admin@oss.example', display_name: '周雅婷',
  roles: ['admin'], permissions: ['its:read', 'its:write'],
}

export const useAuthStore = defineStore('auth', () => {
  // ─── State ─────────────────────────────────────────────────
  const user = ref<AuthUser | null>(null)
  const authenticated = ref(false)
  const loading = ref(false)
  const error = ref<string | null>(null)
  const passwordChangeRequired = ref(false)

  // ─── Getters ──────────────────────────────────────────────
  const isAuthenticated = computed(() => authenticated.value)
  const displayName = computed(() => user.value?.display_name || user.value?.email || '')
  const roles = computed<string[]>(() => user.value?.roles ?? [])
  const permissions = computed<string[]>(() => user.value?.permissions ?? [])

  function hasRole(role: string | string[]): boolean {
    if (!user.value) return false
    const targets = Array.isArray(role) ? role : [role]
    return targets.some((r) => roles.value.includes(r) || (r === 'admin' && roles.value.includes('super_admin')))
  }
  function hasPermission(perm: string | string[]): boolean {
    if (!user.value) return false
    const targets = Array.isArray(perm) ? perm : [perm]
    return targets.some((p) => permissions.value.includes(p))
  }
  /** 是否能執行寫入動作（派案 / 驗收 / 結算）。預設放寬，後端 RBAC 為最終把關 */
  const canWrite = computed(() => {
    if (hasRole(['super_admin', 'admin', 'manager'])) return true
    if (hasRole('viewer')) return false
    return true
  })

  // ─── Idle timer ───────────────────────────────────────────
  let idleStop: (() => void) | null = null
  function startIdleTimer(): void {
    stopIdleTimer()
    let timer: ReturnType<typeof setTimeout> | null = null
    const reset = () => {
      if (timer) clearTimeout(timer)
      timer = setTimeout(async () => {
        await logout()
        router.push({ name: 'Login', query: { reason: 'idle' } })
      }, 30 * 60 * 1000)
    }
    const events = ['mousemove', 'keydown', 'click', 'scroll', 'touchstart']
    events.forEach((e) => document.addEventListener(e, reset, { passive: true }))
    reset()
    idleStop = () => { events.forEach((e) => document.removeEventListener(e, reset)); if (timer) clearTimeout(timer) }
  }
  function stopIdleTimer(): void { if (idleStop) { idleStop(); idleStop = null } }

  // ─── Actions ──────────────────────────────────────────────
  async function login(username: string, password: string): Promise<'session' | 'failed'> {
    loading.value = true
    error.value = null
    passwordChangeRequired.value = false
    try {
      // 離線示範：任意帳密皆可進入，不打真實 /auth/login
      if (USE_MOCK) {
        user.value = MOCK_USER
        authenticated.value = true
        localStorage.setItem('refresh_token', 'mock')
        startIdleTimer()
        return 'session'
      }
      const email = username.includes('@') ? username : `${username}@${DEFAULT_DOMAIN}`
      const res = await authApi.login(email, password)
      if (isOTPRequired(res)) {
        // OSS 後端未啟用 2FA；若收到此回應視為設定異常
        error.value = '此帳號需二階段驗證，但本系統未啟用，請聯絡管理員'
        return 'failed'
      }
      user.value = res.user
      authenticated.value = true
      passwordChangeRequired.value = !!res.change_password_required
      startIdleTimer()
      return 'session'
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : String(e)
      error.value = /invalid credentials|unauthorized|401/i.test(msg) ? '帳號或密碼錯誤' : msg || '登入失敗，請稍後再試'
      return 'failed'
    } finally {
      loading.value = false
    }
  }

  async function logout(): Promise<void> {
    try { await authApi.logout() } catch { /* silent：即使 API 失敗也清前端狀態 */ }
    user.value = null
    authenticated.value = false
    passwordChangeRequired.value = false
    stopIdleTimer()
  }

  /** 重整後用 Refresh Token 靜默續期，再補 /auth/me */
  async function initAuth(): Promise<boolean> {
    loading.value = true
    try {
      if (USE_MOCK) {
        if (localStorage.getItem('refresh_token') === 'mock') {
          user.value = MOCK_USER; authenticated.value = true; startIdleTimer(); return true
        }
        return false
      }
      if (getAccessToken()) {
        await loadMe(); authenticated.value = true; startIdleTimer(); return true
      }
      const refreshToken = localStorage.getItem('refresh_token')
      if (refreshToken) {
        try {
          const res = await fetch(`${API_BASE}/auth/refresh`, {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ refresh_token: refreshToken }),
          })
          const json = await res.json()
          if (json.success && json.data?.access_token) {
            setTokens(json.data.access_token, refreshToken)
            await loadMe(); authenticated.value = true; startIdleTimer(); return true
          }
        } catch { /* 續期失敗視為未登入 */ }
      }
      return false
    } finally { loading.value = false }
  }

  async function loadMe(): Promise<void> {
    try { user.value = await api.get<AuthUser>('/auth', 'me') } catch { /* silent */ }
  }

  async function changePassword(oldPassword: string, newPassword: string): Promise<void> {
    await api.request('PUT', '/auth/change-password', { old_password: oldPassword, new_password: newPassword })
    passwordChangeRequired.value = false
  }

  function setError(message: string | null): void { error.value = message }

  return {
    user, loading, error, passwordChangeRequired,
    isAuthenticated, displayName, roles, permissions, hasRole, hasPermission, canWrite,
    login, logout, initAuth, loadMe, changePassword, setError,
  }
})
