<script setup lang="ts">
/**
 * App 根元件 — 手機框（Web 置中、上限 430px ≈ 6.7 吋手機寬；原生/窄螢幕滿版）。
 * 所有畫面在框內以 appbar + 捲動內容 + tabbar/actionbar 組成。
 */
import { RouterView, useRouter } from 'vue-router'
import { Toaster } from 'vue-sonner'
import { useIdleTimeout } from '@/composables/useIdleTimeout'
import { useAuthStore } from '@/stores'

// §10.2 閒置 30 分鐘自動登出（僅在已登入時動作；root 元件常駐，涵蓋所有頁面）。
const router = useRouter()
const auth = useAuthStore()
useIdleTimeout({
  timeoutMs: 30 * 60 * 1000,
  onTimeout: async () => {
    if (!auth.isAuthenticated) return
    await auth.logout()
    router.push({ name: 'Login' })
  },
})
</script>

<template>
  <div class="app-frame">
    <RouterView v-slot="{ Component }">
      <component :is="Component" />
    </RouterView>
    <Toaster position="top-center" :duration="2600" :offset="64" />
  </div>
</template>
