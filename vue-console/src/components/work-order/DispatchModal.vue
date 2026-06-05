<!--
  DispatchModal.vue — 派案
  選處理類型 / 廠商 / 工程師 → 依廠商 SLA + 工單優先級「自動帶出」預計接單/開工/完工時間。
  送出 → POST /its-biz-job/:id/assign（SPEC §10.2，{新建,2,3,6}→3 待接受）。
-->
<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { toast } from 'vue-sonner'
import { useJobStore } from '@/stores'
import { HANDLE_TYPE, JOB_PRIORITY } from '@/constants/dict'
import StatusTag from './StatusTag.vue'
import type { Job, Engineer } from '@/types/oss'

const props = defineProps<{ job: Job }>()
const jobStore = useJobStore()

const handletype = ref(props.job.handletype || '1')
const makercode = ref('')
const engineer = ref('')
const remark = ref('')
const engineers = ref<Engineer[]>([])

onMounted(() => { jobStore.fetchVendors() })

const vendor = computed(() => jobStore.vendors.find((v) => v.makercode === makercode.value))
const sla = computed(() => (vendor.value ? vendor.value.sla[props.job.priority] : null))

watch(makercode, async (mk) => {
  engineer.value = ''
  engineers.value = mk ? await jobStore.listEngineers(mk) : []
})

const canSubmit = computed(() => !!makercode.value && !!handletype.value && !jobStore.actionLoading)

async function submit() {
  if (!canSubmit.value) return
  await jobStore.assign(props.job.id, { makercode: makercode.value, engineer: engineer.value, content: remark.value })
  toast.success(`已派工給 ${vendor.value?.name ?? ''}`, { description: `POST /its-biz-job/${props.job.id}/assign` })
  jobStore.closeModal()
}
</script>

<template>
  <div class="card-title">
    <iconify-icon icon="solar:posts-carousel-vertical-linear" class="text-primary text-xl"></iconify-icon>
    <span class="font-extrabold text-base">派工 — {{ job.jobcode }}</span>
  </div>
  <div class="p-5 space-y-4 overflow-y-auto">
    <div>
      <span class="form-label">問題描述</span>
      <div class="rounded-lg bg-lightsuccess/70 text-success px-3 py-2.5 text-[13px] leading-relaxed">{{ job.depict }}</div>
    </div>
    <div class="grid grid-cols-2 gap-4">
      <div>
        <label class="form-label">處理類型 <span class="text-error">*</span></label>
        <select v-model="handletype" class="form-select">
          <option v-for="(t, k) in HANDLE_TYPE" :key="k" :value="k">{{ t }}</option>
        </select>
      </div>
      <div>
        <span class="form-label">優先級</span>
        <div class="h-[38px] flex items-center"><StatusTag kind="priority" :value="job.priority" /></div>
      </div>
      <div>
        <label class="form-label">維護廠商 <span class="text-error">*</span></label>
        <select v-model="makercode" class="form-select">
          <option value="">請選擇廠商</option>
          <option v-for="v in jobStore.vendors" :key="v.makercode" :value="v.makercode">{{ v.name }}</option>
        </select>
      </div>
      <div>
        <label class="form-label">指派工程師</label>
        <select v-model="engineer" class="form-select" :disabled="!engineers.length">
          <option value="">未具體指派</option>
          <option v-for="e in engineers" :key="e.code" :value="e.code">{{ e.name }}</option>
        </select>
      </div>
    </div>

    <!-- 自動帶出 SLA -->
    <div v-if="vendor && sla" class="rounded-lg bg-lightprimary border border-primary/15 px-3.5 py-3">
      <div class="text-[12px] font-bold text-primaryemphasis mb-2 flex items-center gap-1.5">
        <iconify-icon icon="solar:clock-circle-linear"></iconify-icon>
        依廠商 SLA 與優先級「{{ JOB_PRIORITY[job.priority] }}」自動帶出
      </div>
      <div class="flex justify-between text-[12px] py-0.5"><span class="text-bodytext">預計接單</span><b>{{ vendor.respond }} 小時內</b></div>
      <div class="flex justify-between text-[12px] py-0.5"><span class="text-bodytext">預計開工</span><b>{{ sla.s }} 小時內</b></div>
      <div class="flex justify-between text-[12px] py-0.5"><span class="text-bodytext">預計完工</span><b>{{ sla.e }} 小時內</b></div>
    </div>

    <div>
      <label class="form-label">派工備註</label>
      <textarea v-model="remark" class="form-textarea" placeholder="給廠商的補充說明"></textarea>
    </div>
  </div>
  <div class="flex justify-end gap-2.5 px-5 py-3.5 border-t border-border">
    <button class="btn btn-ghost" @click="jobStore.closeModal()">取消</button>
    <button class="btn btn-primary" :disabled="!canSubmit" @click="submit">
      {{ jobStore.actionLoading ? '派工中…' : '確認派工' }}
    </button>
  </div>
</template>
