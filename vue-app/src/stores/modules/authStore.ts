/**
 * Auth Store — PASETO Token 認證（對應 OSS Go API /auth/*）
 *
 * §5.1 Setup Store；§5.2 Access Token 僅存記憶體（lib/api.ts 閉包）、Refresh Token 在 localStorage；
 * §5.2 組件只透過 actions 變更狀態；§10.1 安全登入。技師端較精簡（無 2FA）。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi, isOTPRequired, getAccessToken, setTokens, api } from '@/lib/api'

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
  roles: ['vendor', 'technician'], permissions: ['its:job:handle'],
  makercode: 'MK1023', makername: '宏達設備維護', org: '宏達設備維護有限公司',
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<AuthUser | null>(null)
  const authenticated = ref(false)
  const loading = ref(false)
  const error = ref<string | null>(null)

  const isAuthenticated = computed(() => authenticated.value)
  const displayName = computed(() => user.value?.display_name || user.value?.email || '')
  const makerName = computed(() => user.value?.makername || '')
  const org = computed(() => user.value?.org || '')

  async function login(username: string, password: string): Promise<'session' | 'failed'> {
    loading.value = true
    error.value = null
    try {
      if (USE_MOCK) {
        user.value = MOCK_USER; authenticated.value = true
        localStorage.setItem('refresh_token', 'mock')
        return 'session'
      }
      const email = username.includes('@') ? username : `${username}@${DEFAULT_DOMAIN}`
      const res = await authApi.login(email, password)
      if (isOTPRequired(res)) { error.value = '此帳號需二階段驗證，但本 App 未啟用'; return 'failed' }
      user.value = res.user as AuthUser
      authenticated.value = true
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
    try { await authApi.logout() } catch { /* silent */ }
    user.value = null; authenticated.value = false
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
  }
  function setError(message: string | null): void { error.value = message }

  return { user, loading, error, isAuthenticated, displayName, makerName, org, login, logout, initAuth, loadMe, changePassword, setError }
})
