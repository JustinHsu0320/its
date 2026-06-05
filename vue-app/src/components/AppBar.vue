<!-- AppBar.vue — 頂部列（漸層或扁平），可含返回鍵；#below 放搜尋/分頁/hero -->
<script setup lang="ts">
import { useRouter } from 'vue-router'

withDefaults(defineProps<{ title?: string; back?: boolean; flat?: boolean }>(), { back: false, flat: false })
const router = useRouter()
const goBack = () => (window.history.length > 1 ? router.back() : router.push('/'))
</script>

<template>
  <div class="appbar" :class="{ flat }">
    <div class="appbar-row">
      <button v-if="back" class="iconbtn" aria-label="返回" @click="goBack">
        <iconify-icon icon="solar:alt-arrow-left-linear"></iconify-icon>
      </button>
      <div v-if="title" class="title">{{ title }}</div>
      <slot v-else name="title" />
      <slot name="right" />
    </div>
    <slot name="below" />
  </div>
</template>
