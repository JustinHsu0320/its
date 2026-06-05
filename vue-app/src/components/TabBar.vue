<!-- TabBar.vue — 底部主導覽（首頁 / 工單 / 我的），工單顯示待辦徽章 -->
<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useTechStore } from '@/stores'

const route = useRoute()
const techStore = useTechStore()
// 待接受 + 已駁回 + 費用確認 = 需技師處理的待辦
const todoBadge = computed(() => techStore.counts['3'] + techStore.counts['8'] + techStore.counts['8.5'])

const tabs = [
  { name: 'Home', label: '首頁', icon: 'solar:home-2-linear', activeIcon: 'solar:home-2-bold' },
  { name: 'JobList', label: '工單', icon: 'solar:clipboard-list-linear', activeIcon: 'solar:clipboard-list-bold', badge: true },
  { name: 'Profile', label: '我的', icon: 'solar:user-linear', activeIcon: 'solar:user-bold' },
]
const isActive = (n: string) => route.name === n
</script>

<template>
  <nav class="tabbar">
    <router-link v-for="t in tabs" :key="t.name" :to="{ name: t.name }" class="tab" :class="{ active: isActive(t.name) }">
      <iconify-icon class="ic" :icon="isActive(t.name) ? t.activeIcon : t.icon"></iconify-icon>
      <span>{{ t.label }}</span>
      <span v-if="t.badge && todoBadge" class="tb-badge">{{ todoBadge }}</span>
    </router-link>
  </nav>
</template>
