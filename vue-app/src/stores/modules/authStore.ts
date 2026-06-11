/**
 * Auth Store — PASETO Token 認證（對應 OSS Go API /auth/*）
 *
 * §5.1 Setup Store；§5.2 Access Token 僅存記憶體（lib/api.ts 閉包）、Refresh Token 在 localStorage；
 * §5.2 組件只透過 actions 變更狀態；§10.1 安全登入。技師端較精簡（無 2FA）。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi, getAccessToken, setTokens, api, refreshAccessToken, setAuthErrorHandler } from '@/lib/api'
import router from '@/router'

export interface AuthUser {
  user_id: string
  email: string
  display_name?: string
  roles: string[]
  permissions: string[]
  makercode?: string
  makername?: string
  org?: string
}

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'
const DEFAULT_DOMAIN = 'oss.example'
const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'
/** 離線示範使用者：技師（廠商工程師，itsPost='3'） */
const MOCK_USER: AuthUser = {
  user_id: 'mock-eng', email: 'eng_lin@oss.example', display_name: '林志明',
  // 對齊後端角色 / 權限命名（技師：technician + jobs:* / masters:read）。
  roles: ['technician'], permissions: ['jobs:read', 'jobs:write', 'masters:read'],
  makercode: 'MK1023', makername: '宏達設備維護', org: '宏達設備維護有限公司',
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<AuthUser | null>(null)
  const authenticated = ref(false)
  const loading = ref(false)
  const error = ref<string | null>(null)
  const passwordChangeRequired = ref(false)

  const isAuthenticated = computed(() => authenticated.value)
  const displayName = computed(() => user.value?.display_name || user.value?.email || '')
  const makerName = computed(() => user.value?.makername || '')
  const org = computed(() => user.value?.org || '')

  async function login(username: string, password: string): Promise<'session' | 'failed'> {
    loading.value = true
    error.value = null
    passwordChangeRequired.value = false
    try {
      if (USE_MOCK) {
        user.value = MOCK_USER; authenticated.value = true
        localStorage.setItem('refresh_token', 'mock')
        return 'session'
      }
      const email = username.includes('@') ? username : `${username}@${DEFAULT_DOMAIN}`
      const res = await authApi.login(email, password)
      passwordChangeRequired.value = !!res.change_password_required
      // login 回的 user 為後端 model.AuthUser（缺 user_id / permissions）；以 /auth/me 取回標準形狀。
      await loadMe()
      authenticated.value = true
      return 'session'
    } catch (e: unknown) {
      const msg = e instanceof Error ? e.message : String(e)
      if (/locked|too many|429/i.test(msg)) error.value = '登入失敗次數過多，帳號已暫時鎖定，請稍後再試'
      else error.value = /invalid credentials|unauthorized|401/i.test(msg) ? '帳號或密碼錯誤' : msg || '登入失敗，請稍後再試'
      return 'failed'
    } finally {
      loading.value = false
    }
  }

  async function logout(): Promise<void> {
    try { await authApi.logout() } catch { /* silent */ }
    user.value = null; authenticated.value = false; passwordChangeRequired.value = false
    if (USE_MOCK) localStorage.removeItem('refresh_token')
  }

  async function initAuth(): Promise<boolean> {
    loading.value = true
    try {
      if (USE_MOCK) {
        if (localStorage.getItem('refresh_token') === 'mock') { user.value = MOCK_USER; authenticated.value = true; return true }
        return false
      }
      if (getAccessToken()) { await loadMe(); authenticated.value = true; return true }
      const refreshToken = localStorage.getItem('refresh_token')
      if (refreshToken) {
        try {
          const res = await fetch(`${API_BASE}/auth/refresh`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ refresh_token: refreshToken }) })
          const json = await res.json()
          if (json.success && json.data?.access_token) { setTokens(json.data.access_token, refreshToken); await loadMe(); authenticated.value = true; return true }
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
    // 改密後手上的 Access Token 仍帶 must_change=true，後端會以 403 擋住其餘 API；
    // 主動換發新 token（後端依 DB 最新狀態回 must_change=false）以解除限制，再同步身分。
    if (!USE_MOCK) {
      await refreshAccessToken()
      await loadMe()
    }
  }
  function setError(message: string | null): void { error.value = message }

  // lib/api.ts 偵測 session 失效 / 必須改密時回呼此處，由 store 清狀態並用 router 導頁
  // （取代過去 window.location.href 硬導頁；原生 webview 上尤其重要）。
  setAuthErrorHandler((reason) => {
    if (reason === 'expired') {
      user.value = null; authenticated.value = false; passwordChangeRequired.value = false
      if (router.currentRoute.value.name !== 'Login') router.push({ name: 'Login' })
    } else if (reason === 'must_change') {
      passwordChangeRequired.value = true
      if (router.currentRoute.value.name !== 'ChangePassword') router.push({ name: 'ChangePassword' })
    }
  })

  return { user, loading, error, passwordChangeRequired, isAuthenticated, displayName, makerName, org, login, logout, initAuth, loadMe, changePassword, setError }
})
