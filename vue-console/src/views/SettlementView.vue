<script setup lang="ts">
/**
 * 結算 — 已審批工單(9)財務結算（9→10）；單筆 + 批量 + 已結算清單
 * §10.3：工作流端點未含財務節點，暫以 Generic CRUD 更新 state（見 jobStore.financeSettle）。
 */
import { ref, onMounted, computed } from 'vue'
import { useJobStore } from '@/stores'
import { money } from '@/constants/dict'
import WorkOrderTable from '@/components/work-order/WorkOrderTable.vue'

const jobStore = useJobStore()
const selection = ref<string[]>([])
const loading = ref(true)

onMounted(async () => { try { await jobStore.fetchSettlement() } finally { loading.value = false } })

const list = computed(() => jobStore.settlementList)
const settled = computed(() => jobStore.settledList)
const total = computed(() => list.value.reduce((a, o) => a + (o.totalpay || 0), 0))

function toggle(id: string) {
  const i = selection.value.indexOf(id)
  if (i >= 0) selection.value.splice(i, 1); else selection.value.push(id)
}
function toggleAll() { selection.value = selection.value.length === list.value.length ? [] : list.value.map((o) => o.id) }
function onAction(p: { act: string; id: string }) { jobStore.openModal('settle', p.id) }
async function batchSettle() {
  if (!selection.value.length) return
  await jobStore.batchSettle([...selection.value])
  selection.value = []
}
</script>

<template>
  <div class="page-container">
    <div>
      <h1 class="text-xl font-extrabold text-dark">結算</h1>
      <p class="text-sm text-bodytext mt-0.5">已審批工單的財務結算（9 待結算 → 10 已結算）</p>
    </div>

    <div class="card overflow-hidden">
      <div class="flex items-center gap-2.5 px-5 py-3.5 border-b border-border/70">
        <span class="card-accent"></span><span class="font-bold">待結算</span>
        <span class="badge st-9">{{ list.length }}</span>
        <span class="text-xs text-bodytext/70 ml-1.5">合計 <b class="text-primaryemphasis">{{ money(total) }}</b></span>
        <span class="flex-1"></span>
        <button class="btn btn-primary btn-sm" :disabled="!selection.length || jobStore.actionLoading" @click="batchSettle">
          <iconify-icon icon="solar:dollar-minimalistic-linear"></iconify-icon>批量結算<span v-if="selection.length">（{{ selection.length }}）</span>
        </button>
      </div>
      <div v-if="loading" class="p-12 text-center"><div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto"></div></div>
      <WorkOrderTable v-else :jobs="list" mode="settle" selectable show-charge :show-sla="false" :selection="selection"
                      @open="jobStore.openJob" @action="onAction" @toggle="toggle" @toggle-all="toggleAll" />
    </div>

    <div class="card overflow-hidden">
      <div class="flex items-center gap-2.5 px-5 py-3.5 border-b border-border/70">
        <span class="card-accent bg-success"></span><span class="font-bold">已結算</span>
      </div>
      <WorkOrderTable :jobs="settled" mode="settled" show-charge :show-sla="false" @open="jobStore.openJob" />
    </div>
  </div>
</template>
