<script setup lang="ts">
/**
 * 工單詳情 — 步驟進度 / 基本資訊 / 派工資訊 / 流轉歷史 + 狀態相依動作
 * 動作端點：接單 accept(3→4)、請求轉派 reject(3→2)、開始作業 report(4→5)、
 *           完工回報 settle(5→6)、費用確認(8.5) §10.3。
 */
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { useTechStore } from '@/stores'
import { JOB_TYPE, JOB_FROM, HANDLE_TYPE, stateText, starCount } from '@/constants/dict'
import AppBar from '@/components/AppBar.vue'
import StatusTag from '@/components/StatusTag.vue'
import StepProgress from '@/components/StepProgress.vue'
import Timeline from '@/components/Timeline.vue'
import BottomSheet from '@/components/BottomSheet.vue'

const route = useRoute()
const router = useRouter()
const tech = useTechStore()
const id = route.params.id as string

const job = computed(() => tech.current)
const s = computed(() => job.value?.subjob)
const foldHistory = ref(true)

onMounted(() => { tech.openJob(id) })

const stars = (v: number) => '★'.repeat(starCount(v)) + '☆'.repeat(5 - starCount(v))

// 動作列（依狀態）
const actions = computed<Array<{ act: string; label: string; cls: string }>>(() => {
  const st = String(job.value?.state)
  if (st === '3') return [{ act: 'reassign', label: '請求轉派', cls: 'btn-ghost flex1' }, { act: 'accept', label: '接單', cls: 'btn-primary flex1' }]
  if (st === '4') return [{ act: 'start', label: '開始作業', cls: 'btn-primary block' }]
  if (st === '5') return [{ act: 'comment', label: '新增評論', cls: 'btn-ghost flex1' }, { act: 'report', label: '完工回報', cls: 'btn-success flex1' }]
  if (st === '8') return [{ act: 'report', label: '重新回報（補件）', cls: 'btn-warn block' }]
  if (st === '8.5') return [{ act: 'rejectFee', label: '拒絕修改費用', cls: 'btn-danger flex1' }, { act: 'confirmFee', label: '同意修改費用', cls: 'btn-success flex1' }]
  return []
})

// sheets
const commentOpen = ref(false)
const reassignOpen = ref(false)
const rejectFeeOpen = ref(false)
const commentText = ref('')
const reassignText = ref('')
const rejectFeeText = ref('')

async function onAction(act: string) {
  if (!job.value) return
  switch (act) {
    case 'accept': await tech.accept(id); toast.success('已接單', { description: `POST /its-biz-job/${id}/accept` }); break
    case 'start': await tech.start(id); toast.success('已開始作業', { description: `POST /its-biz-job/${id}/report（4→5）` }); break
    case 'confirmFee': await tech.confirmFee(id); toast.success('已同意修改費用', { description: `PUT /its-biz-job/${id}（8.5→6）` }); break
    case 'report': router.push({ name: 'Report', params: { id } }); break
    case 'comment': commentText.value = ''; commentOpen.value = true; break
    case 'reassign': reassignText.value = ''; reassignOpen.value = true; break
    case 'rejectFee': rejectFeeText.value = ''; rejectFeeOpen.value = true; break
  }
}
async function submitComment() {
  if (!commentText.value.trim()) { toast.warning('請填寫評論內容'); return }
  await tech.comment(id, commentText.value); commentOpen.value = false
  toast.success('評論已送出', { description: 'POST /its-biz-circulation' })
}
async function submitReassign() {
  if (!reassignText.value.trim()) { toast.warning('請填寫轉派原因'); return }
  await tech.reject(id, reassignText.value); reassignOpen.value = false
  toast.success('已請求轉派', { description: `POST /its-biz-job/${id}/reject` }); router.back()
}
async function submitRejectFee() {
  if (!rejectFeeText.value.trim()) { toast.warning('請填寫拒絕理由'); return }
  await tech.rejectFee(id, rejectFeeText.value); rejectFeeOpen.value = false
  toast.success('已拒絕修改費用', { description: `POST /its-biz-job/${id}/reject` }); router.back()
}
</script>

<template>
  <AppBar title="工單詳情" back>
    <template #right><button class="iconbtn" aria-label="派工詳情" @click="router.push({ name: 'Dispatch', params: { id } })"><iconify-icon icon="solar:document-text-linear"></iconify-icon></button></template>
  </AppBar>

  <div class="screen" :class="{ 'has-actionbar': actions.length }">
    <template v-if="job && s">
      <div class="card" style="margin:14px 14px 0">
        <div class="row between" style="padding:14px 16px 0"><div class="wo-code">{{ job.jobcode }}</div><StatusTag :value="job.state" lg /></div>
        <StepProgress :state="job.state" />
      </div>

      <div class="pad section-gap">
        <!-- 基本資訊 -->
        <div class="card">
          <div class="card-head"><span class="accent"></span><span class="ct">基本資訊</span><StatusTag kind="priority" :value="job.priority" /></div>
          <div class="fields">
            <div class="field"><span class="lbl">資產</span><span class="val link" @click="router.push({ name: 'Maker' })">{{ job.assetsname }} <span class="muted">{{ job.assetscode }}</span></span></div>
            <div class="field"><span class="lbl">報修時間</span><span class="val">{{ job.createTime }}</span></div>
            <div class="field"><span class="lbl">類型</span><span class="val">{{ JOB_TYPE[job.jobtype] }}</span></div>
            <div class="field"><span class="lbl">門市</span><span class="val">{{ job.storename }}</span></div>
            <div class="field"><span class="lbl">地址</span><span class="val">{{ job.address }}</span></div>
            <div class="field"><span class="lbl">報修人</span><span class="val">{{ job.repair }} · <span style="color:var(--brand-600)">{{ job.repaircontact }}</span></span></div>
            <div class="field"><span class="lbl">報修途徑</span><span class="val">{{ JOB_FROM[job.jobfrom] }}</span></div>
          </div>
          <div class="fields" style="padding-top:0">
            <div class="field-block"><div class="lbl"><iconify-icon icon="solar:info-circle-linear" style="color:var(--ok-500)"></iconify-icon>問題描述</div><div class="note green">{{ job.depict }}</div></div>
            <div v-if="job.appendix.length" class="field-block" style="border:0"><div class="lbl"><iconify-icon icon="solar:camera-linear"></iconify-icon>附件</div>
              <div class="uploader"><img v-for="(src, i) in job.appendix" :key="i" class="up-tile" :src="src" alt="附件" /></div></div>
          </div>
        </div>

        <!-- 派工資訊 -->
        <div class="card" @click="router.push({ name: 'Dispatch', params: { id } })">
          <div class="card-head"><span class="accent"></span><span class="ct">派工資訊</span><span class="small" style="color:var(--brand-600)">派工詳情 <iconify-icon icon="solar:alt-arrow-right-linear"></iconify-icon></span></div>
          <div class="fields">
            <div class="field"><span class="lbl">派工單號</span><span class="val">{{ s.subjobcode }}</span></div>
            <div class="field"><span class="lbl">維護廠商</span><span class="val">{{ s.makername }} · {{ s.engineer || '林志明' }}</span></div>
            <div class="field"><span class="lbl">狀態</span><span class="val"><StatusTag :value="s.state" /></span></div>
            <div v-if="s.completestate_dictText" class="field"><span class="lbl">完工狀態</span><span class="val">{{ s.completestate_dictText }}</span></div>
            <div class="field"><span class="lbl">處理類型</span><span class="val">{{ HANDLE_TYPE[s.handletype] }}</span></div>
            <div class="field"><span class="lbl">催修次數</span><span class="val">{{ s.repaircount }} 次</span></div>
            <div v-if="s.satisfaction" class="field"><span class="lbl">滿意度</span><span class="val"><span class="stars">{{ stars(s.satisfaction) }}</span> <span class="muted small">{{ s.satisfactiontiptext }}</span></span></div>
          </div>
          <div v-if="s.svrcptcmfm === '01'" style="padding:0 16px 14px"><div class="note green">✓ 客服已確認回執</div></div>
          <div v-if="s.svrcptcmfm === '03'" style="padding:0 16px 14px"><div class="note orange">✕ 客服已駁回回執，請補件後重新提交</div></div>
        </div>

        <!-- 流轉歷史 -->
        <div class="card">
          <div class="card-head" @click="foldHistory = !foldHistory"><span class="accent" style="background:var(--ink-400)"></span><span class="ct">流轉歷史</span>
            <span class="small muted">{{ job.circulations.length }} 筆</span>
            <iconify-icon icon="solar:alt-arrow-down-linear" style="color:var(--ink-300);transition:transform .2s" :style="foldHistory ? '' : 'transform:rotate(180deg)'"></iconify-icon>
          </div>
          <div v-show="!foldHistory">
            <Timeline :items="job.circulations" />
            <div style="padding:0 16px 16px"><button class="btn btn-outline block sm" @click="onAction('comment')"><iconify-icon icon="solar:chat-round-line-linear"></iconify-icon> 新增評論</button></div>
          </div>
        </div>
      </div>
    </template>
    <div v-else class="empty"><iconify-icon class="ei" icon="svg-spinners:ring-resize"></iconify-icon><div class="et">載入中…</div></div>
  </div>

  <div v-if="actions.length" class="actionbar">
    <button v-for="a in actions" :key="a.act" class="btn" :class="a.cls" :disabled="tech.actionLoading" @click="onAction(a.act)">{{ a.label }}</button>
  </div>

  <!-- sheets -->
  <BottomSheet v-model:open="commentOpen" title="新增評論">
    <textarea v-model="commentText" class="textarea" placeholder="填寫評論內容"></textarea>
    <template #footer><button class="btn btn-primary block" @click="submitComment">提交</button></template>
  </BottomSheet>
  <BottomSheet v-model:open="reassignOpen" title="請求轉派 / 拒接">
    <div class="note orange" style="margin-bottom:12px">送出後工單將退回服務台（狀態轉「已拒絕」2），由內勤重新派案。</div>
    <textarea v-model="reassignText" class="textarea" placeholder="請說明無法接單 / 需轉派的原因"></textarea>
    <template #footer><button class="btn btn-danger block" @click="submitReassign">確認送出</button></template>
  </BottomSheet>
  <BottomSheet v-model:open="rejectFeeOpen" title="拒絕修改費用">
    <div class="note orange" style="margin-bottom:12px">拒絕後工單退回審批（待總部重新處理）。</div>
    <textarea v-model="rejectFeeText" class="textarea" placeholder="請說明拒絕調整費用的理由"></textarea>
    <template #footer><button class="btn btn-danger block" @click="submitRejectFee">確認送出</button></template>
  </BottomSheet>
</template>
