<!--
  PageHeader.vue — 頁面標題列（統一各頁標題與操作鈕位置）

  版位約定：
    左：標題（h1）+ 選填副標 / 自訂 subtitle slot
    右：操作鈕（actions slot）—— 所有列表頁的「篩選 / 新增」等主要動作一律放這裡，
        確保不同頁面的相同按鈕落在相同位置。

  用法：
    <PageHeader title="門市管理" subtitle="資料表: sys_store_basis">
      <template #actions>
        <button class="btn btn-secondary">篩選條件</button>
        <button class="btn btn-primary">新增門市</button>
      </template>
    </PageHeader>
-->
<script setup lang="ts">
defineProps<{
  title: string
  subtitle?: string
}>()
</script>

<template>
  <header class="flex items-start justify-between gap-4">
    <div class="min-w-0">
      <h1 class="text-2xl font-bold text-dark dark:text-white tracking-tight">{{ title }}</h1>
      <p v-if="subtitle" class="text-sm text-bodytext mt-1">{{ subtitle }}</p>
      <slot name="subtitle" />
    </div>
    <div class="flex items-center gap-2 flex-shrink-0">
      <slot name="actions" />
    </div>
  </header>
</template>
