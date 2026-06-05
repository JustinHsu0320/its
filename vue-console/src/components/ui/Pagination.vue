<!--
  Pagination.vue — 統一分頁列

  取代各頁面各自寫的「上頁／下頁」按鈕，提供：
    - 目前筆數區間 / 總筆數
    - 頁碼（含省略號）
    - 上一頁 / 下一頁

  用法：
    <Pagination :current-page="currentPage" :page-size="pageSize" :total="totalRecords"
                @change="handlePageChange" />
-->
<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  currentPage: number
  pageSize: number
  total: number
}>()

const emit = defineEmits<{ (e: 'change', page: number): void }>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

const rangeStart = computed(() => (props.total === 0 ? 0 : (props.currentPage - 1) * props.pageSize + 1))
const rangeEnd = computed(() => Math.min(props.currentPage * props.pageSize, props.total))

/** 產生頁碼陣列，過多時以 -1 代表省略號 */
const pages = computed<number[]>(() => {
  const total = totalPages.value
  const current = props.currentPage
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)

  const result: number[] = [1]
  const left = Math.max(2, current - 1)
  const right = Math.min(total - 1, current + 1)
  if (left > 2) result.push(-1)
  for (let i = left; i <= right; i++) result.push(i)
  if (right < total - 1) result.push(-1)
  result.push(total)
  return result
})

const go = (page: number) => {
  if (page < 1 || page > totalPages.value || page === props.currentPage) return
  emit('change', page)
}
</script>

<template>
  <nav
    v-if="total > 0"
    class="p-4 border-t border-border flex flex-wrap items-center justify-between gap-3"
    aria-label="分頁導覽"
  >
    <span class="text-sm text-bodytext">
      顯示第 <span class="font-semibold text-dark dark:text-white tabular-nums">{{ rangeStart }}–{{ rangeEnd }}</span>
      筆，共 <span class="font-semibold text-dark dark:text-white tabular-nums">{{ total }}</span> 筆
    </span>

    <div class="flex items-center gap-1">
      <button
        type="button"
        class="btn btn-sm btn-secondary"
        :disabled="currentPage === 1"
        @click="go(currentPage - 1)"
        aria-label="上一頁"
      >
        <iconify-icon icon="solar:alt-arrow-left-linear" class="text-base"></iconify-icon>
        上頁
      </button>

      <template v-for="(p, i) in pages" :key="i">
        <span v-if="p === -1" class="px-2 text-bodytext/50 select-none">…</span>
        <button
          v-else
          type="button"
          class="min-w-[34px] h-[34px] px-2 text-sm rounded-lg border transition-colors tabular-nums focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30"
          :class="p === currentPage
            ? 'border-primary bg-primary text-white font-semibold'
            : 'border-border text-bodytext hover:bg-muted hover:border-primary/30'"
          :aria-current="p === currentPage ? 'page' : undefined"
          @click="go(p)"
        >{{ p }}</button>
      </template>

      <button
        type="button"
        class="btn btn-sm btn-secondary"
        :disabled="currentPage >= totalPages"
        @click="go(currentPage + 1)"
        aria-label="下一頁"
      >
        下頁
        <iconify-icon icon="solar:alt-arrow-right-linear" class="text-base"></iconify-icon>
      </button>
    </div>
  </nav>
</template>
