<!--
  AppSidebar.vue — 側邊導覽（OSS 維修管理）
  品牌與導覽對齊 admin-redesign 原型：作業（看板/工單/驗收/結算）+ 主檔（派案規則/廠商費用）。
  驗收 / 結算徽章取自 jobStore.counts。
-->
<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore, useJobStore } from '@/stores'

const authStore = useAuthStore()
const jobStore = useJobStore()
const isAdmin = computed(() => authStore.hasRole('admin'))
/** 主檔（廠商/費用）需 masters:read；無權限者隱藏 */
const canSeeMasters = computed(() => authStore.hasPermission('masters:read'))

interface NavItem { to: string; label: string; icon: string; badge?: () => number; permission?: string }
// permission 對齊 router meta（§F6）；無對應權限的項目於側欄隱藏，點不到也避免死頁。
const allWork: NavItem[] = [
  { to: '/', label: '維修進度看板', icon: 'solar:chart-2-linear' },
  { to: '/work-orders', label: '工單管理', icon: 'solar:clipboard-list-linear', permission: 'jobs:read' },
  { to: '/acceptance', label: '驗收簽核', icon: 'solar:check-read-linear', badge: () => jobStore.counts.done, permission: 'jobs:write' },
  { to: '/settlement', label: '結算', icon: 'solar:dollar-minimalistic-linear', badge: () => jobStore.counts.settle, permission: 'jobs:write' },
]
const work = computed(() => allWork.filter((n) => !n.permission || authStore.hasPermission(n.permission)))
const itemClass =
  'flex items-center gap-3 px-3 py-2.5 rounded-xl transition-all duration-200 text-bodytext hover:bg-muted hover:text-primary'
const activeClass = 'bg-lightprimary text-primaryemphasis font-semibold'
</script>

<template>
  <aside
    id="application-sidebar-brand"
    class="hs-overlay -translate-x-full xl:translate-x-0 transform fixed top-0 left-0 h-screen z-30 flex-shrink-0 border-r w-[250px] border-border bg-white transition-all duration-300"
  >
    <!-- Brand -->
    <div class="py-4 px-5 border-b border-border">
      <router-link to="/" class="flex items-center gap-2.5 select-none" style="text-decoration:none;">
        <span class="w-9 h-9 rounded-xl grid place-items-center text-white shrink-0"
              style="background:linear-gradient(135deg,#3b9bff,#0066d6);">
          <iconify-icon icon="solar:wrench-linear" class="text-xl"></iconify-icon>
        </span>
        <span class="leading-tight">
          <span class="block text-[15px] font-extrabold text-dark tracking-wide">OSS 維修管理</span>
          <span class="block text-[11px] text-bodytext/70">聯合服務中心</span>
        </span>
      </router-link>
    </div>

    <div class="overflow-y-auto" style="height: calc(100vh - 70px);">
      <nav aria-label="主要導覽" class="px-4 mt-4">
        <ul class="space-y-1.5 pb-8">
          <li class="caption mt-2 mb-1"><span class="text-[11px] font-semibold uppercase text-bodytext/60 tracking-wider">作業</span></li>
          <li v-for="n in work" :key="n.to" class="sidebar-item">
            <router-link :to="n.to" :class="itemClass" active-class="bg-lightprimary text-primaryemphasis font-semibold" :exact="n.to === '/'">
              <iconify-icon :icon="n.icon" class="text-xl shrink-0"></iconify-icon>
              <span class="text-sm">{{ n.label }}</span>
              <span v-if="n.badge && n.badge()" class="ml-auto min-w-[18px] h-[18px] px-1.5 grid place-items-center rounded-full bg-error text-white text-[10px] font-bold">{{ n.badge() }}</span>
            </router-link>
          </li>

          <li class="caption mt-7 mb-1"><span class="text-[11px] font-semibold uppercase text-bodytext/60 tracking-wider">主檔</span></li>
          <li v-if="isAdmin" class="sidebar-item">
            <router-link to="/assign-rules" :class="itemClass" active-class="bg-lightprimary text-primaryemphasis font-semibold">
              <iconify-icon icon="solar:routing-2-linear" class="text-xl shrink-0"></iconify-icon>
              <span class="text-sm">派案規則</span>
            </router-link>
          </li>
          <li v-if="canSeeMasters" class="sidebar-item">
            <router-link to="/masters" :class="itemClass" active-class="bg-lightprimary text-primaryemphasis font-semibold">
              <iconify-icon icon="solar:layers-minimalistic-linear" class="text-xl shrink-0"></iconify-icon>
              <span class="text-sm">廠商 / 費用主檔</span>
            </router-link>
          </li>
        </ul>
      </nav>
    </div>

    <div class="absolute bottom-0 left-0 right-0 px-5 py-3 border-t border-border text-[11px] text-bodytext/60 bg-white">
      v1.0 · 改接新系統 API (Go)
    </div>
  </aside>
</template>
