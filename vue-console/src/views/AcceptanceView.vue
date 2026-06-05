<script setup lang="ts">
/**
 * 驗收簽核 — 完工工單(6)回執與費用審批：通過(→9) / 駁回(→8)；單筆 + 批量
 * 對應 POST /its-biz-job/:id/circulation {decision}。
 */
import { ref, onMounted, computed } from 'vue'
import { useJobStore } from '@/stores'
import WorkOrderTable from '@/components/work-order/WorkOrderTable.vue'

const jobStore = useJobStore()
const selection = ref<string[]>([])
const loading = ref(true)

onMounted(async () => { try { await jobStore.fetchAcceptance() } finally { loading.value = false } })

const list = computed(() => jobStore.acceptanceList)
function toggle(id: string) {
  const i = selection.value.indexOf(id)
  if (i >= 0) selection.value.splice(i, 1); else selection.value.push(id)
}
function toggleAll() {
  selection.value = selection.value.length === list.value.length ? [] : list.value.map((o) => o.id)
}
function onAction(p: { act: string; id: string }) { jobStore.openModal(p.act as 'approve' | 'reject', p.id) }
async function batchApprove() {
  if (!selection.value.length) return
  await jobStore.batchReview([...selection.value])
  selection.value = []
}
</script>

<template>
  <div class="page-container">
    <div>
      <h1 class="text-xl font-extrabold text-dark">驗收簽核</h1>
      <p class="text-sm text-bodytext mt-0.5">完工工單的回執與費用審批（通過 → 待結算 / 駁回 → 退回補件）</p>
    </div>

    <div class="card overflow-hidden">
      <div class="flex items-center gap-2.5 px-5 py-3.5 border-b border-border/70">
        <span class="card-accent bg-success"></span><span class="font-bold">待驗收工單</span>
        <span class="badge st-6">{{ list.length }}</span>
        <span class="flex-1"></span>
        <button class="btn btn-success btn-sm" :disabled="!selection.length || jobStore.actionLoading" @click="batchApprove">
          <iconify-icon icon="solar:check-read-linear"></iconify-icon>批量審批通過<span v-if="selection.length">（{{ selection.length }}）</span>
        </button>
      </div>
      <div v-if="loading" class="p-12 text-center"><div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto"></div></div>
      <WorkOrderTable v-else :jobs="list" mode="review" selectable show-charge :show-sla="false" :selection="selection"
                      @open="jobStore.openJob" @action="onAction" @toggle="toggle" @toggle-all="toggleAll" />
    </div>
  </div>
</template>
