<script setup lang="ts">
/**
 * 登入頁（OSS 維修管理後台）
 * §10.1 安全登入流程；§17.1 a11y；§8.1 錯誤訊息以 {{ }} 文字插值（非 v-html）
 */
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores'

const router = useRouter()
const authStore = useAuthStore()

const useMock = import.meta.env.VITE_USE_MOCK !== 'false'
const username = ref(useMock ? 'admin' : '')
const password = ref(useMock ? 'admin12345' : '')
const showPassword = ref(false)
const isSubmitting = ref(false)

onMounted(() => { if (authStore.isAuthenticated) router.replace('/') })

async function handleLogin() {
  if (!username.value.trim() || !password.value.trim()) {
    authStore.setError('請輸入帳號和密碼')
    return
  }
  isSubmitting.value = true
  const result = await authStore.login(username.value.trim(), password.value)
  isSubmitting.value = false
  if (result === 'failed') return
  if (authStore.passwordChangeRequired) { router.replace({ name: 'ChangePassword', query: { reason: 'expired' } }); return }
  router.replace('/')
}
</script>

<template>
  <div class="min-h-screen flex">
    <!-- 品牌側 -->
    <div class="hidden lg:flex lg:w-[52%] relative overflow-hidden items-center justify-center"
         style="background: linear-gradient(135deg,#0058b0 0%,#0081ff 50%,#3b9bff 100%);">
      <div class="absolute inset-0 opacity-10"
           style="background-image: radial-gradient(circle at 20% 50%, #fff 1px, transparent 1px), radial-gradient(circle at 80% 20%, #fff 1px, transparent 1px); background-size: 32px 32px;"></div>
      <div class="absolute -top-20 -left-20 w-80 h-80 rounded-full bg-white/5 animate-float"></div>
      <div class="absolute -bottom-32 -right-32 w-96 h-96 rounded-full bg-white/5 animate-float-rev"></div>

      <div class="relative z-10 text-center px-12 max-w-lg">
        <div class="mb-7 flex items-center justify-center gap-3">
          <span class="w-16 h-16 rounded-2xl grid place-items-center bg-white/15 border border-white/30 backdrop-blur">
            <iconify-icon icon="solar:wrench-bold" class="text-4xl text-white"></iconify-icon>
          </span>
        </div>
        <div class="inline-flex items-center justify-center px-5 py-2 rounded-xl text-white text-sm font-bold tracking-wider mb-7"
             style="background: rgba(255,255,255,0.2); backdrop-filter: blur(10px); border: 1px solid rgba(255,255,255,0.3);">
          OSS ‧ 聯合服務中心維修管理
        </div>
        <p class="text-white/85 text-base leading-relaxed">
          掌握全門市維修工單進度<br>派案 · 驗收 · 簽核 · 結算，一站完成
        </p>
        <div class="mt-12 grid grid-cols-3 gap-4">
          <div class="bg-white/10 backdrop-blur rounded-xl px-4 py-3 border border-white/15"><p class="text-2xl font-bold text-white">SLA</p><p class="text-white/70 text-xs mt-1">時效追蹤</p></div>
          <div class="bg-white/10 backdrop-blur rounded-xl px-4 py-3 border border-white/15"><p class="text-2xl font-bold text-white">1:1</p><p class="text-white/70 text-xs mt-1">舊系統欄位</p></div>
          <div class="bg-white/10 backdrop-blur rounded-xl px-4 py-3 border border-white/15"><p class="text-2xl font-bold text-white">Go</p><p class="text-white/70 text-xs mt-1">新系統 API</p></div>
        </div>
      </div>
    </div>

    <!-- 登入表單 -->
    <div class="flex-1 flex items-center justify-center bg-white px-6 py-12">
      <div class="w-full max-w-[420px]">
        <div class="lg:hidden flex items-center gap-2.5 mb-10">
          <span class="w-10 h-10 rounded-xl grid place-items-center text-white" style="background:linear-gradient(135deg,#3b9bff,#0066d6);"><iconify-icon icon="solar:wrench-bold" class="text-xl"></iconify-icon></span>
          <span class="font-extrabold text-dark">OSS 維修管理</span>
        </div>
        <div class="mb-8">
          <h1 class="text-2xl font-bold text-dark mb-2">歡迎回來 👋</h1>
          <p class="text-bodytext text-sm">請輸入您的帳號與密碼以登入系統</p>
        </div>

        <form @submit.prevent="handleLogin" class="space-y-5">
          <div>
            <label for="u" class="block text-sm font-semibold text-dark mb-2">帳號</label>
            <div class="relative">
              <span class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none"><iconify-icon icon="solar:user-linear" class="text-lg text-bodytext"></iconify-icon></span>
              <input id="u" v-model="username" type="text" autocomplete="username" placeholder="請輸入帳號" :disabled="isSubmitting"
                     class="w-full pl-11 pr-4 py-3 rounded-xl border border-border text-dark text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary placeholder:text-bodytext/40 transition-all" />
            </div>
          </div>
          <div>
            <label for="p" class="block text-sm font-semibold text-dark mb-2">密碼</label>
            <div class="relative">
              <span class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none"><iconify-icon icon="solar:lock-keyhole-linear" class="text-lg text-bodytext"></iconify-icon></span>
              <input id="p" v-model="password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" placeholder="請輸入密碼" :disabled="isSubmitting"
                     class="w-full pl-11 pr-12 py-3 rounded-xl border border-border text-dark text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary placeholder:text-bodytext/40 transition-all" />
              <button type="button" @click="showPassword = !showPassword" :aria-label="showPassword ? '隱藏密碼' : '顯示密碼'" tabindex="-1"
                      class="absolute inset-y-0 right-0 pr-4 flex items-center text-bodytext hover:text-primary transition-colors">
                <iconify-icon :icon="showPassword ? 'solar:eye-linear' : 'solar:eye-closed-linear'" class="text-lg"></iconify-icon>
              </button>
            </div>
          </div>

          <div v-if="authStore.error" role="alert" class="flex items-center gap-2 px-4 py-3 rounded-xl bg-lighterror text-error text-sm font-medium border border-error/15">
            <iconify-icon icon="solar:danger-triangle-linear" class="text-base"></iconify-icon>{{ authStore.error }}
          </div>

          <button type="submit" :disabled="isSubmitting" :aria-busy="isSubmitting"
                  class="w-full py-3.5 rounded-xl text-white text-sm font-bold tracking-wide transition-all duration-200 shadow-lg disabled:opacity-60 hover:shadow-xl hover:scale-[1.01] active:scale-[0.99]"
                  style="background: linear-gradient(135deg,#0081ff 0%,#0066d6 100%);">
            <span v-if="isSubmitting" class="inline-flex items-center gap-2"><iconify-icon icon="svg-spinners:ring-resize" class="text-lg"></iconify-icon>登入中...</span>
            <span v-else class="inline-flex items-center gap-2"><iconify-icon icon="solar:login-2-linear" class="text-lg"></iconify-icon>登入系統</span>
          </button>
        </form>

        <p v-if="useMock" class="text-center text-bodytext/70 text-xs mt-6">
          離線示範模式（VITE_USE_MOCK）：任意帳密即可登入，資料為內建模擬。
        </p>
        <p class="text-center text-bodytext/60 text-xs mt-4">© {{ new Date().getFullYear() }} OSS — 聯合服務中心維修管理</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
@keyframes float { 0%,100% { transform: translateY(0) rotate(0); } 50% { transform: translateY(-20px) rotate(3deg); } }
@keyframes float-rev { 0%,100% { transform: translateY(0) rotate(0); } 50% { transform: translateY(20px) rotate(-3deg); } }
.animate-float { animation: float 8s ease-in-out infinite; }
.animate-float-rev { animation: float-rev 10s ease-in-out infinite; }
</style>
