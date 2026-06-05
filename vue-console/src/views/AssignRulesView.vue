<script setup lang="ts">
/**
 * 派案規則 — 自動派工規則（門市 × 處理類型 → 維護廠商）
 * Generic CRUD：/its-biz-assign（GET/POST/PUT/DELETE）。
 * 以複用自 set-usc/vue 的 DataTable 呈現（TanStack Table）。
 */
import { ref, onMounted, h } from 'vue'
import { toast } from 'vue-sonner'
import DataTable from '@/components/ui/DataTable.vue'
import { masterApi } from '@/api/modules/master'
import { useAuthStore } from '@/stores'
import type { AssignRule } from '@/types/oss'

const authStore = useAuthStore()
const rows = ref<AssignRule[]>([])
const loaded = ref(false)

const columns = [
  { accessorKey: 'store', header: '門市', cell: ({ row }: any) => h('span', { class: 'font-semibold text-dark' }, row.original.store) },
  { accessorKey: 'handletype', header: '處理類型' },
  { accessorKey: 'vendor', header: '維護廠商' },
  { accessorKey: 'orderlevel', header: '優先度', cell: ({ row }: any) => h('span', { class: 'tabular-nums' }, String(row.original.orderlevel)) },
  { accessorKey: 'remarks', header: '備註', cell: ({ row }: any) => h('span', { class: 'text-bodytext' }, row.original.remarks) },
  {
    id: 'actions', header: '操作', enableSorting: false,
    cell: ({ row }: any) => h('div', { class: 'flex gap-1' }, [
      h('button', { class: 'btn-action btn-action-edit', title: '編輯', onClick: () => editRule(row.original) }, [h('iconify-icon', { icon: 'solar:pen-new-square-linear' })]),
      h('button', { class: 'btn-action btn-action-delete', title: '刪除', onClick: () => delRule(row.original) }, [h('iconify-icon', { icon: 'solar:trash-bin-trash-linear' })]),
    ]),
  },
]

async function fetchData() { try { rows.value = await masterApi.listAssignRules() } finally { loaded.value = true } }
function addRule() { toast.info('新增規則', { description: 'POST /its-biz-assign' }) }
function editRule(r: AssignRule) { toast.info(`編輯 ${r.store}`, { description: `PUT /its-biz-assign/${r.id}` }) }
function delRule(r: AssignRule) { toast.info(`刪除 ${r.store}`, { description: `DELETE /its-biz-assign/${r.id}` }) }

onMounted(fetchData)
</script>

<template>
  <div class="page-container">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h1 class="text-xl font-extrabold text-dark">派案規則</h1>
        <p class="text-sm text-bodytext mt-0.5">自動派工規則（門市 × 處理類型 → 維護廠商）· 資料表 its_biz_assign</p>
      </div>
      <button v-if="authStore.canWrite" class="btn btn-primary btn-sm" @click="addRule"><iconify-icon icon="solar:add-circle-linear"></iconify-icon>新增規則</button>
    </div>

    <div class="card overflow-hidden">
      <div v-if="!loaded" class="p-12 text-center"><div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto"></div></div>
      <DataTable v-else :data="rows" :columns="columns" aria-label="派案規則" :show-export="false"
                 global-filter-placeholder="搜尋門市 / 廠商…" />
    </div>
  </div>
</template>
