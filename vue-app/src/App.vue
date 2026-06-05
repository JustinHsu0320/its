<script setup lang="ts">
/**
 * App 根元件 — 手機框（Web 置中、上限 430px ≈ 6.7 吋手機寬；原生/窄螢幕滿版）。
 * 所有畫面在框內以 appbar + 捲動內容 + tabbar/actionbar 組成。
 */
import { RouterView } from 'vue-router'
import { Toaster } from 'vue-sonner'
</script>

<template>
  <div class="app-frame">
    <RouterView v-slot="{ Component }">
      <component :is="Component" />
    </RouterView>
    <Toaster position="top-center" :duration="2600" :offset="64" />
  </div>
</template>
