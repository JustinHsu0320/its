<script setup lang="ts">
/**
 * 登入頁（技師端）— §10.1 安全登入；§8.1 錯誤訊息以 {{ }} 文字插值
 */
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores'

const router = useRouter()
const authStore = useAuthStore()
const useMock = import.meta.env.VITE_USE_MOCK !== 'false'

const username = ref(useMock ? 'eng_lin' : '')
const password = ref(useMock ? 'eng12345' : '')
const showPassword = ref(false)
const submitting = ref(false)

onMounted(() => { if (authStore.isAuthenticated) router.replace('/') })

async function handleLogin() {
  if (!username.value.trim() || !password.value.trim()) { authStore.setError('請輸入帳號和密碼'); return }
  submitting.value = true
  const r = await authStore.login(username.value.trim(), password.value)
  submitting.value = false
  if (r === 'session') router.replace('/')
}
</script>

<template>
  <div class="screen" style="background:linear-gradient(160deg,#0058b0,#0081ff 55%,#3b9bff);">
    <div style="padding: calc(64px + var(--safe-top)) 24px 24px; min-height:100%; display:flex; flex-direction:column;">
      <!-- 品牌 -->
      <div style="text-align:center; color:#fff; margin-bottom:32px;">
        <div style="width:72px;height:72px;border-radius:22px;margin:0 auto 16px;display:grid;place-items:center;background:rgba(255,255,255,.16);border:1px solid rgba(255,255,255,.3);">
          <iconify-icon icon="solar:wrench-bold" style="font-size:38px;color:#fff;"></iconify-icon>
        </div>
        <div style="font-size:24px;font-weight:800;">OSS 技師端</div>
        <div style="opacity:.9;margin-top:4px;font-size:14px;">接案 · 到場 · 完工回報，一手掌握</div>
      </div>

      <!-- 表單卡 -->
      <div class="card pad" style="padding:22px 18px;">
        <div style="font-size:18px;font-weight:800;margin-bottom:4px;">歡迎回來 👋</div>
        <div class="muted small" style="margin-bottom:18px;">請輸入帳號與密碼以登入</div>

        <form @submit.prevent="handleLogin">
          <label class="fg-l" style="display:block;margin-bottom:6px;">帳號</label>
          <div style="position:relative;margin-bottom:14px;">
            <iconify-icon icon="solar:user-linear" style="position:absolute;left:12px;top:50%;transform:translateY(-50%);color:var(--ink-400);font-size:18px;"></iconify-icon>
            <input v-model="username" class="input" style="padding-left:38px;" autocomplete="username" placeholder="請輸入帳號" :disabled="submitting" />
          </div>
          <label class="fg-l" style="display:block;margin-bottom:6px;">密碼</label>
          <div style="position:relative;margin-bottom:18px;">
            <iconify-icon icon="solar:lock-keyhole-linear" style="position:absolute;left:12px;top:50%;transform:translateY(-50%);color:var(--ink-400);font-size:18px;"></iconify-icon>
            <input v-model="password" :type="showPassword ? 'text' : 'password'" class="input" style="padding-left:38px;padding-right:42px;" autocomplete="current-password" placeholder="請輸入密碼" :disabled="submitting" />
            <button type="button" @click="showPassword = !showPassword" :aria-label="showPassword ? '隱藏密碼' : '顯示密碼'" style="position:absolute;right:10px;top:50%;transform:translateY(-50%);color:var(--ink-400);font-size:18px;">
              <iconify-icon :icon="showPassword ? 'solar:eye-linear' : 'solar:eye-closed-linear'"></iconify-icon>
            </button>
          </div>

          <div v-if="authStore.error" role="alert" class="note orange" style="margin-bottom:14px;display:flex;align-items:center;gap:8px;">
            <iconify-icon icon="solar:danger-triangle-linear"></iconify-icon>{{ authStore.error }}
          </div>

          <button type="submit" class="btn btn-primary block" :disabled="submitting">
            <iconify-icon v-if="submitting" icon="svg-spinners:ring-resize"></iconify-icon>
            <iconify-icon v-else icon="solar:login-2-linear"></iconify-icon>
            {{ submitting ? '登入中…' : '登入系統' }}
          </button>
        </form>
      </div>

      <p v-if="useMock" style="color:rgba(255,255,255,.85);font-size:12px;text-align:center;margin-top:18px;">
        離線示範模式：任意帳密即可登入，資料為內建模擬。
      </p>
      <div class="grow"></div>
      <p style="color:rgba(255,255,255,.7);font-size:12px;text-align:center;">© 2026 OSS — 聯合服務中心維修管理</p>
    </div>
  </div>
</template>
