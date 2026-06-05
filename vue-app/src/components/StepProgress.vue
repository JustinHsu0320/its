<!-- StepProgress.vue — 工單步驟進度：待接受→已接受→處理中→已完工 -->
<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ state: string }>()
const ORDER = ['3', '4', '5', '6']
const LABELS: Record<string, string> = { '3': '待接受', '4': '已接受', '5': '處理中', '6': '已完工' }

const curIdx = computed(() => {
  const s = String(props.state)
  if (s === '8') return 2     // 駁回 → 退回處理中
  if (s === '8.5') return 3   // 費用確認 → 完工後
  return ORDER.indexOf(s)
})
</script>

<template>
  <div class="steps">
    <div v-for="(s, i) in ORDER" :key="s" class="step" :class="{ done: i < curIdx, cur: i === curIdx }">
      <div class="sdot">
        <iconify-icon v-if="i < curIdx" icon="solar:check-read-linear"></iconify-icon>
        <template v-else>{{ i + 1 }}</template>
      </div>
      <div class="slab">{{ LABELS[s] }}</div>
    </div>
  </div>
</template>
