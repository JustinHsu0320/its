<!--
  ActionModal.vue — 共用「確認 + 備註」動作框
  涵蓋 approve / reject（驗收簽核）、settle（財務結算）、comment（評論）、cancel（作廢）。
  端點：approve|reject → POST /its-biz-job/:id/circulation；settle/cancel → 見 jobStore（§10.3 暫接）。
-->
<script setup lang="ts">
import { ref, computed } from 'vue'
import { toast } from 'vue-sonner'
import { useJobStore } from '@/stores'
import { money } from '@/constants/dict'
import type { Job } from '@/types/oss'

type Mode = 'approve' | 'reject' | 'settle' | 'comment' | 'cancel'
const props = defineProps<{ job: Job; mode: Mode }>()
const jobStore = useJobStore()
const text = ref('')

interface Cfg { title: string; icon: string; note: string; noteCls: string; label: string; required: boolean; btn: string; btnCls: string }
const CFG: Record<Mode, Cfg> = {
  approve: { title: '審批通過', icon: 'solar:check-read-linear', note: '通過後工單轉為「待結算」(9)，進入財務結算。', noteCls: 'bg-lightprimary text-primaryemphasis', label: '審批備註', required: false, btn: '確認通過', btnCls: 'btn-success' },
  reject: { title: '駁回', icon: 'solar:close-circle-linear', note: '駁回後工單退回廠商補件，狀態轉「已駁回」(8)。', noteCls: 'bg-lightwarning text-warning', label: '駁回理由', required: true, btn: '確認駁回', btnCls: 'btn-danger' },
  settle: { title: '財務結算', icon: 'solar:dollar-minimalistic-linear', note: '結算後工單轉為「已結算」(10)。', noteCls: 'bg-lightprimary text-primaryemphasis', label: '結算備註', required: false, btn: '確認結算', btnCls: 'btn-primary' },
  comment: { title: '新增評論', icon: 'solar:chat-round-line-linear', note: '評論將寫入流轉軌跡（circulation）。', noteCls: 'bg-muted text-bodytext', label: '評論內容', required: true, btn: '提交', btnCls: 'btn-primary' },
  cancel: { title: '作廢工單', icon: 'solar:trash-bin-trash-linear', note: '作廢後工單將結案，狀態轉「已作廢」(99)。', noteCls: 'bg-lightwarning text-warning', label: '作廢理由', required: true, btn: '確認作廢', btnCls: 'btn-danger' },
}
const cfg = computed<Cfg>(() => CFG[props.mode])

const showCharge = computed(() => props.mode === 'approve' || props.mode === 'reject' || props.mode === 'settle')

async function submit() {
  if (cfg.value.required && !text.value.trim()) { toast.warning(`請填寫${cfg.value.label}`); return }
  const id = props.job.id
  const endpointMsg: Record<string, string> = {
    approve: `POST /its-biz-job/${id}/circulation {decision:approve}`,
    reject: `POST /its-biz-job/${id}/circulation {decision:reject}`,
    settle: `PUT /its-biz-job/${id} (§10.3)`,
    comment: `POST /its-biz-circulation`,
    cancel: `PUT /its-biz-job/${id}`,
  }
  switch (props.mode) {
    case 'approve': await jobStore.review(id, 'approve', text.value); break
    case 'reject': await jobStore.review(id, 'reject', text.value); break
    case 'settle': await jobStore.financeSettle(id, text.value); break
    case 'comment': await jobStore.comment(id, text.value); break
    case 'cancel': await jobStore.cancel(id, text.value); break
  }
  toast.success(`已${cfg.value.title}`, { description: endpointMsg[props.mode] })
  jobStore.closeModal()
}
</script>

<template>
  <div class="card-title">
    <iconify-icon :icon="cfg.icon" class="text-primary text-xl"></iconify-icon>
    <span class="font-extrabold text-base">{{ cfg.title }} — {{ job.jobcode }}</span>
  </div>
  <div class="p-5 space-y-4">
    <div class="rounded-lg px-3.5 py-2.5 text-[13px] leading-relaxed" :class="cfg.noteCls">{{ cfg.note }}</div>
    <div v-if="showCharge" class="flex items-center justify-between">
      <span class="text-bodytext">本單合計</span>
      <b class="text-lg text-primaryemphasis tabular-nums">{{ money(job.totalpay) }}</b>
    </div>
    <div>
      <label class="form-label">{{ cfg.label }} <span v-if="cfg.required" class="text-error">*</span></label>
      <textarea v-model="text" class="form-textarea" :placeholder="cfg.required ? `請填寫${cfg.label}` : `可填寫${cfg.label}`"></textarea>
    </div>
  </div>
  <div class="flex justify-end gap-2.5 px-5 py-3.5 border-t border-border">
    <button class="btn btn-ghost" @click="jobStore.closeModal()">取消</button>
    <button class="btn" :class="cfg.btnCls" :disabled="jobStore.actionLoading" @click="submit">
      {{ jobStore.actionLoading ? '處理中…' : cfg.btn }}
    </button>
  </div>
</template>
