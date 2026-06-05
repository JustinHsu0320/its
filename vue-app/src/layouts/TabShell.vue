<!-- TabShell.vue — 三個 Tab 頁（首頁/工單/我的）共用：內容 + 底部 TabBar -->
<script setup lang="ts">
import { onMounted } from 'vue'
import TabBar from '@/components/TabBar.vue'
import { useTechStore } from '@/stores'

const techStore = useTechStore()
// 載入工單供首頁待辦 / 列表 / TabBar 徽章使用（失敗不阻斷）
onMounted(() => { if (!techStore.allJobs.length) techStore.fetchJobs().catch(() => {}) })
</script>

<template>
  <router-view v-slot="{ Component }">
    <component :is="Component" />
  </router-view>
  <TabBar />
</template>
