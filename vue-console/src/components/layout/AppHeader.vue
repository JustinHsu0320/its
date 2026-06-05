<!--
  AppHeader.vue — 頂部導覽列（OSS）
  §2.1 匯入順序；§17.1 aria-label / aria-expanded；§4.1 清理事件監聽
-->
<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const userInitial = computed(() => (authStore.displayName ? authStore.displayName.charAt(0).toUpperCase() : 'U'))
const userName = computed(() => authStore.displayName || 'User')
const userRole = computed(() => (authStore.hasRole('admin') ? '管理者 / 督導' : '內勤人員'))
const pageTitle = computed(() => (route.meta.title as string) || '首頁')

const currentDateTime = ref('')
const isUserMenuOpen = ref(false)

const toggleSidebar = () => {
  if (window.matchMedia('(min-width: 1280px)').matches) document.body.classList.toggle('sb-off')
  else document.body.classList.toggle('sb-open')
}
const toggleUserMenu = () => { isUserMenuOpen.value = !isUserMenuOpen.value }
const closeUserMenu = (e: MouseEvent) => {
  if (!(e.target as HTMLElement).closest('#user-menu-wrapper')) isUserMenuOpen.value = false
}
const logout = async () => { await authStore.logout(); router.push('/login') }

let timer: number
onMounted(() => {
  document.addEventListener('click', closeUserMenu)
  const tick = () => {
    const n = new Date()
    const z = (v: number) => String(v).padStart(2, '0')
    currentDateTime.value = `${n.getFullYear()}-${z(n.getMonth() + 1)}-${z(n.getDate())} ${z(n.getHours())}:${z(n.getMinutes())}`
  }
  tick(); timer = window.setInterval(tick, 10000)
})
onUnmounted(() => { document.removeEventListener('click', closeUserMenu); if (timer) clearInterval(timer) })
</script>

<template>
  <header class="bg-white border-b border-border sticky top-0 z-10" style="box-shadow:0 1px 3px rgba(13,27,42,.05);">
    <div class="flex items-center justify-between h-[58px] px-5 gap-4">
      <div class="flex items-center gap-2 min-w-0 flex-1">
        <button @click="toggleSidebar" id="sb-ico-open" type="button" aria-label="展開側邊欄"
                class="w-8 h-8 grid place-items-center rounded-lg text-bodytext hover:text-primary hover:bg-lightprimary transition-colors">
          <iconify-icon icon="solar:hamburger-menu-linear" class="text-xl"></iconify-icon>
        </button>
        <button @click="toggleSidebar" id="sb-ico-close" type="button" aria-label="收合側邊欄"
                class="w-8 h-8 grid place-items-center rounded-lg text-bodytext hover:text-primary hover:bg-lightprimary transition-colors">
          <iconify-icon icon="solar:siderbar-linear" class="text-xl"></iconify-icon>
        </button>
        <nav aria-label="breadcrumb" class="min-w-0 ml-2">
          <ol class="flex items-center gap-1.5 text-sm">
            <li class="text-bodytext/70 select-none">OSS</li>
            <li class="text-bodytext/40 select-none" aria-hidden="true">›</li>
            <li class="font-bold text-dark whitespace-nowrap" aria-current="page">{{ pageTitle }}</li>
          </ol>
        </nav>
      </div>

      <div class="flex items-center gap-3 flex-shrink-0">
        <div class="hidden sm:flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-lightprimary text-primaryemphasis text-xs font-medium select-none border border-primary/15"
             role="status" aria-label="目前時間">
          <iconify-icon icon="solar:clock-circle-linear" class="text-sm"></iconify-icon>
          <span class="tabular-nums font-semibold">{{ currentDateTime }}</span>
        </div>
        <div class="hidden sm:block w-px h-6 bg-border" aria-hidden="true"></div>

        <div class="relative" id="user-menu-wrapper">
          <button @click="toggleUserMenu" type="button" :aria-expanded="isUserMenuOpen" aria-haspopup="true" aria-label="使用者選單"
                  class="flex items-center gap-2 px-2.5 py-1.5 rounded-xl hover:bg-muted border border-transparent hover:border-border transition-all group">
            <span class="w-8 h-8 rounded-full bg-primary text-white grid place-items-center text-sm font-bold ring-2 ring-primary/20">{{ userInitial }}</span>
            <span class="hidden sm:flex flex-col items-start leading-tight">
              <span class="text-sm font-semibold text-dark">{{ userName }}</span>
              <span class="text-[10px] text-bodytext">{{ userRole }}</span>
            </span>
            <iconify-icon icon="solar:alt-arrow-down-linear" class="text-xs text-bodytext hidden sm:block transition-transform" :class="{ 'rotate-180': isUserMenuOpen }"></iconify-icon>
          </button>

          <div v-show="isUserMenuOpen" role="menu"
               class="absolute right-0 top-[calc(100%+6px)] w-52 bg-white rounded-xl shadow-dropdown border border-border overflow-hidden z-50">
            <div class="px-4 py-3 bg-lightprimary/60 border-b border-border">
              <p class="text-sm font-semibold text-dark truncate">{{ userName }}</p>
              <p class="text-[11px] text-bodytext truncate">{{ userRole }}</p>
            </div>
            <div class="py-1.5">
              <router-link to="/change-password" role="menuitem" @click="isUserMenuOpen = false"
                 class="flex items-center gap-3 px-4 py-2.5 text-sm font-medium text-bodytext hover:bg-muted transition-colors">
                <iconify-icon icon="solar:lock-password-linear" class="text-base"></iconify-icon>變更密碼
              </router-link>
              <a href="#" @click.prevent="logout" role="menuitem"
                 class="flex items-center gap-3 px-4 py-2.5 text-sm font-medium text-error hover:bg-lighterror transition-colors">
                <iconify-icon icon="solar:logout-2-linear" class="text-base"></iconify-icon>登出系統
              </a>
            </div>
          </div>
        </div>
      </div>
    </div>
  </header>
</template>
