<!--
  MainLayout.vue — 登入後共用外框（Sidebar + Header + Content + Footer）
  §2.2 SFC 順序；§17.1 語義化 <main>/<footer>
-->
<script setup lang="ts">
import { onMounted } from 'vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import WorkOrderPanels from '@/components/work-order/WorkOrderPanels.vue'
import { Toaster } from 'vue-sonner'
import { useJobStore } from '@/stores'

const jobStore = useJobStore()
// 登入後載入看板統計（側欄徽章用），失敗不阻斷畫面
onMounted(() => { jobStore.fetchCounts().catch(() => {}) })

const dismissMobileSidebar = () => document.body.classList.remove('sb-open')
</script>

<template>
  <div id="main-wrapper" class="flex min-h-screen">
    <AppSidebar />

    <div
      class="sb-backdrop fixed inset-0 bg-black/40 z-20 xl:hidden"
      aria-hidden="true"
      @click="dismissMobileSidebar"
    ></div>

    <div class="w-full page-wrapper xl:ms-[250px] flex flex-col min-w-0">
      <AppHeader />
      <main class="flex-1 bg-muted">
        <router-view v-slot="{ Component }">
          <component :is="Component" />
        </router-view>
      </main>
      <footer class="bg-muted">
        <p class="text-xs text-center text-bodytext/70 py-4">
          &copy; {{ new Date().getFullYear() }} OSS Operation Support System — 聯合服務中心維修管理｜改接新系統 API (Go)
        </p>
      </footer>
    </div>

    <!-- 全站工單抽屜 + 動作 Modal + Toast -->
    <WorkOrderPanels />
    <Toaster position="top-right" :duration="3000" rich-colors />
  </div>
</template>

<style>
#application-sidebar-brand { transition: transform .28s cubic-bezier(.4, 0, .2, 1) !important; }
.page-wrapper { transition: margin-left .28s cubic-bezier(.4, 0, .2, 1); }
.sb-backdrop { opacity: 0; pointer-events: none; transition: opacity .28s cubic-bezier(.4, 0, .2, 1); }
body.sb-open .sb-backdrop { opacity: 1; pointer-events: auto; }

@media (min-width: 1280px) {
  body.sb-off #application-sidebar-brand { transform: translateX(-100%) !important; }
  body.sb-off .page-wrapper { margin-left: 0 !important; }
  body.sb-off #sb-ico-close { display: none !important; }
  body:not(.sb-off) #sb-ico-open { display: none !important; }
  body.sb-off #sb-ico-open { display: flex !important; }
}
@media (max-width: 1279px) {
  body.sb-open #application-sidebar-brand { transform: translateX(0) !important; }
  body:not(.sb-open) #sb-ico-close { display: none !important; }
  body.sb-open #sb-ico-open { display: none !important; }
}
</style>
