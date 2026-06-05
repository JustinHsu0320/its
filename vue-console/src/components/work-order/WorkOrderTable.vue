<!--
  WorkOrderTable.vue — 工單清單表格（看板/工單管理/驗收/結算共用）
  §4.1 純展示元件：資料由父層 store 傳入，動作以事件向上拋。
  欄位呈現核心欄位（門市/類型/資產/問題/優先級/廠商/SLA/費用）；舊系統 40+ 欄 1:1 保留於後端。
-->
<script setup lang="ts">
import { computed } from 'vue'
import StatusTag from './StatusTag.vue'
import { JOB_TYPE, money, isOverdue } from '@/constants/dict'
import type { Job } from '@/types/oss'

const props = withDefaults(defineProps<{
  jobs: Job[]
  selectable?: boolean
  showCharge?: boolean
  showSla?: boolean
  selection?: string[]
  /** 操作模式：list=派工/驗收/結算+詳情；review=通過/駁回；settle=結算 */
  mode?: 'list' | 'review' | 'settle' | 'settled'
}>(), { selectable: false, showCharge: false, showSla: true, mode: 'list', selection: () => [] })

const emit = defineEmits<{
  (e: 'open', id: string): void
  (e: 'action', payload: { act: string; id: string }): void
  (e: 'toggle', id: string): void
  (e: 'toggle-all'): void
}>()

const ACTIVE = ['3', '4', '5']
function overdue(o: Job): boolean { return ACTIVE.includes(o.state) && isOverdue(o) }

const allSelected = computed(() => props.jobs.length > 0 && props.jobs.every((o) => props.selection.includes(o.id)))
function isSel(id: string): boolean { return props.selection.includes(id) }
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full text-left text-[13px] min-w-[900px]">
      <thead>
        <tr class="bg-muted text-bodytext text-[12px]">
          <th v-if="selectable" class="px-4 py-3 w-9">
            <button class="align-middle" aria-label="全選" @click="emit('toggle-all')">
              <iconify-icon :icon="allSelected ? 'solar:check-square-bold' : 'solar:stop-linear'"
                            class="text-lg" :class="allSelected ? 'text-primary' : 'text-bodytext/40'"></iconify-icon>
            </button>
          </th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">工單編號</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">門市</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">狀態</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">類型</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">資產</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">問題描述</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">優先級</th>
          <th class="px-4 py-3 font-semibold whitespace-nowrap">維護廠商</th>
          <th v-if="showCharge" class="px-4 py-3 font-semibold text-right whitespace-nowrap">費用合計</th>
          <th v-else class="px-4 py-3 font-semibold whitespace-nowrap">派單日期</th>
          <th v-if="showSla" class="px-4 py-3 font-semibold whitespace-nowrap">SLA</th>
          <th class="px-4 py-3 font-semibold w-[130px]">操作</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-border/60">
        <tr v-for="o in jobs" :key="o.id" class="hover:bg-lightprimary/40 transition-colors">
          <td v-if="selectable" class="px-4 py-3">
            <button :aria-label="`選取 ${o.jobcode}`" @click="emit('toggle', o.id)">
              <iconify-icon :icon="isSel(o.id) ? 'solar:check-square-bold' : 'solar:stop-linear'"
                            class="text-lg" :class="isSel(o.id) ? 'text-primary' : 'text-bodytext/40'"></iconify-icon>
            </button>
          </td>
          <td class="px-4 py-3 whitespace-nowrap">
            <div class="font-bold text-dark">{{ o.jobcode }}</div>
            <div v-if="o.subjobcode" class="text-[11px] text-bodytext/60">{{ o.subjobcode }}</div>
          </td>
          <td class="px-4 py-3 whitespace-nowrap">
            <div class="font-semibold text-dark">{{ o.storename }}</div>
            <div class="text-[11px] text-bodytext/60">{{ o.storegroup }}</div>
          </td>
          <td class="px-4 py-3"><StatusTag :value="o.state" /></td>
          <td class="px-4 py-3 text-bodytext">{{ JOB_TYPE[o.jobtype] }}</td>
          <td class="px-4 py-3">
            <div class="max-w-[160px] truncate text-dark" :title="o.assetsname">{{ o.assetsname }}</div>
            <div class="text-[11px] text-bodytext/60">{{ o.model }}</div>
          </td>
          <td class="px-4 py-3"><div class="max-w-[200px] truncate text-bodytext" :title="o.depict">{{ o.depict }}</div></td>
          <td class="px-4 py-3"><StatusTag kind="priority" :value="o.priority" /></td>
          <td class="px-4 py-3">
            <span v-if="o.makername" class="text-dark">{{ o.makername }}</span>
            <span v-else class="text-bodytext/50">未派</span>
          </td>
          <td v-if="showCharge" class="px-4 py-3 text-right font-semibold tabular-nums">{{ money(o.totalpay) }}</td>
          <td v-else class="px-4 py-3 text-[11px] text-bodytext/70">{{ o.subcreatetime || '—' }}</td>
          <td v-if="showSla" class="px-4 py-3">
            <span v-if="!['3','4','5'].includes(o.state)" class="text-bodytext/40 text-[11px]">—</span>
            <span v-else class="inline-flex items-center gap-2">
              <span class="w-16 h-1.5 rounded bg-muted overflow-hidden">
                <i class="block h-full rounded" :class="overdue(o) ? 'bg-error' : 'bg-success'" :style="{ width: overdue(o) ? '100%' : '55%' }"></i>
              </span>
              <span class="text-[11px] font-bold" :class="overdue(o) ? 'text-error' : 'text-success'">{{ overdue(o) ? '超時' : '時效內' }}</span>
            </span>
          </td>
          <td class="px-4 py-3">
            <div class="flex gap-2.5">
              <template v-if="mode === 'list'">
                <span v-if="o.state === '1'" class="lnk" @click="emit('action', { act: 'dispatch', id: o.id })">派工</span>
                <span v-if="o.state === '6'" class="lnk" @click="emit('action', { act: 'approve', id: o.id })">驗收</span>
                <span v-if="o.state === '9'" class="lnk" @click="emit('action', { act: 'settle', id: o.id })">結算</span>
              </template>
              <template v-else-if="mode === 'review'">
                <span class="lnk" @click="emit('action', { act: 'approve', id: o.id })">通過</span>
                <span class="lnk-danger" @click="emit('action', { act: 'reject', id: o.id })">駁回</span>
              </template>
              <template v-else-if="mode === 'settle'">
                <span class="lnk" @click="emit('action', { act: 'settle', id: o.id })">結算</span>
              </template>
              <template v-else-if="mode === 'settled'">
                <StatusTag value="10" />
              </template>
              <span class="lnk" @click="emit('open', o.id)">詳情</span>
            </div>
          </td>
        </tr>
        <tr v-if="!jobs.length">
          <td :colspan="12" class="px-4 py-14 text-center text-bodytext/50">
            <iconify-icon icon="solar:inbox-linear" class="text-3xl block mx-auto mb-2"></iconify-icon>查無工單
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
