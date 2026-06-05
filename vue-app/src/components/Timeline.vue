<!-- Timeline.vue — 流轉歷史時間軸（最新在上） -->
<script setup lang="ts">
import type { Circulation } from '@/types/oss'

defineProps<{ items: Circulation[] }>()

const DOT: Record<string, [string, string]> = {
  派工: ['#0081ff', 'solar:posts-carousel-vertical-linear'], 接單: ['#0ea5a5', 'solar:check-circle-linear'],
  開始作業: ['#f08a24', 'solar:wrench-linear'], 完工回報: ['#16a36a', 'solar:clipboard-check-linear'],
  結算: ['#0081ff', 'solar:wallet-money-linear'], 駁回: ['#e5484d', 'solar:close-circle-linear'],
  費用調整: ['#8b5cf6', 'solar:dollar-minimalistic-linear'], 費用確認: ['#16a36a', 'solar:check-read-linear'],
  拒絕修改費用: ['#e5484d', 'solar:close-circle-linear'], 請求轉派: ['#e5484d', 'solar:undo-left-linear'],
  評論: ['#5b6b7b', 'solar:chat-round-line-linear'],
}
const dot = (t: string): [string, string] => DOT[t] ?? ['#8794a3', 'solar:info-circle-linear']
</script>

<template>
  <div class="timeline">
    <div v-for="(c, i) in [...items].reverse()" :key="i" class="tl-item">
      <div class="tl-dot" :style="{ background: dot(c.type)[0] }"><iconify-icon :icon="dot(c.type)[1]"></iconify-icon></div>
      <div class="tl-body">
        <div class="tl-h"><span class="t">{{ c.type }}</span><span class="time">{{ c.createTime }}</span></div>
        <div class="tl-meta">{{ c.createBy }}<span v-if="c.makercode"> · {{ c.makercode }}</span></div>
        <div class="tl-content">{{ c.content }}</div>
        <div v-if="c.appendix && c.appendix.length" class="tl-imgs">
          <img v-for="(src, j) in c.appendix" :key="j" class="up-tile" :src="src" alt="附件" />
        </div>
      </div>
    </div>
  </div>
</template>
