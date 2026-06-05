<script setup lang="ts">
/**
 * 完工回報 — 回執（服務類型/故障原因/處理分類/完工狀態/處理內容/附件/簽名）+ 費用明細
 * 提交 = settle（5→6）：建 its_biz_job_report / its_biz_receipt + its_biz_partscharge。
 */
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { useTechStore } from '@/stores'
import { DICT, money } from '@/constants/dict'
import AppBar from '@/components/AppBar.vue'
import BottomSheet from '@/components/BottomSheet.vue'

const route = useRoute()
const router = useRouter()
const tech = useTechStore()
const id = route.params.id as string

const job = computed(() => tech.current)
const draft = computed(() => tech.reportDraft!)
const totals = computed(() => tech.reportTotals())
const isLogistics = computed(() => job.value?.jobtype === '5')
const needSign = computed(() => draft.value?.handleclass === '1')

onMounted(async () => {
  if (!job.value || job.value.id !== id) await tech.openJob(id)
  tech.ensureDraft(id)
  tech.fetchCharges()
})

const valid = computed(() => {
  const d = draft.value
  return !!(d && d.servicetype && d.reason && d.handleclass && d.completestate && d.content && (d.completestate !== '3' || d.visitDate))
})

// ── 字典選擇 sheet ──
const pickerOpen = ref(false)
const pickerField = ref<'servicetype' | 'reason' | 'handleclass' | 'completestate'>('servicetype')
const pickerDict = ref('RECEIPT_SERVICE')
const pickerTitle = ref('')
function openPicker(field: typeof pickerField.value, dict: string, title: string) {
  pickerField.value = field; pickerDict.value = dict; pickerTitle.value = title; pickerOpen.value = true
}
function pickValue(v: string) { draft.value[pickerField.value] = v; pickerOpen.value = false }
const fieldDefs = computed(() => [
  { field: 'servicetype' as const, label: isLogistics.value ? '處理意見' : '服務類型', dict: 'RECEIPT_SERVICE' },
  { field: 'reason' as const, label: isLogistics.value ? '異常類型' : '故障原因', dict: 'RECEIPT_BREAK' },
  { field: 'handleclass' as const, label: '處理分類', dict: 'RECEIPT_HANDLE' },
  { field: 'completestate' as const, label: '完工狀態', dict: 'COMPLETE_STATE' },
])

// ── 費用選擇 sheet ──
const chargeOpen = ref(false)
function addCharge(code: string) {
  const c = tech.charges.find((x) => x.chargecode === code); if (c) tech.addChargeLine(c)
  chargeOpen.value = false
}

// ── 附件（File → dataURL，Web 與原生 WebView 皆可開相機/相簿）──
const fileInput = ref<HTMLInputElement | null>(null)
function pickPhoto() { fileInput.value?.click() }
function onFile(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]; if (!f) return
  const r = new FileReader(); r.onload = () => draft.value.photos.push(String(r.result)); r.readAsDataURL(f)
  ;(e.target as HTMLInputElement).value = ''
}

// ── 簽名 canvas ──
const canvas = ref<HTMLCanvasElement | null>(null)
let drawing = false
function startSignature() { void nextTick() }
function pos(e: PointerEvent) { const r = canvas.value!.getBoundingClientRect(); return { x: e.clientX - r.left, y: e.clientY - r.top } }
function down(e: PointerEvent) {
  const cv = canvas.value!; cv.width = cv.clientWidth; cv.height = cv.clientHeight
  const ctx = cv.getContext('2d')!; ctx.strokeStyle = '#0d1b2a'; ctx.lineWidth = 2.4; ctx.lineCap = 'round'
  drawing = true; const p = pos(e); ctx.beginPath(); ctx.moveTo(p.x, p.y)
}
function move(e: PointerEvent) { if (!drawing) return; const ctx = canvas.value!.getContext('2d')!; const p = pos(e); ctx.lineTo(p.x, p.y); ctx.stroke(); draft.value.sign = true }
function up() { drawing = false }
function clearSign() { const cv = canvas.value; if (cv) cv.getContext('2d')!.clearRect(0, 0, cv.width, cv.height); draft.value.sign = false }

async function submit() {
  if (!valid.value) { toast.warning('請完成必填欄位'); return }
  await tech.submitReport(id)
  toast.success('回執已提交，工單完工', { description: `POST /its-biz-job/${id}/settle（5→6）` })
  router.replace({ name: 'JobDetail', params: { id } })
}
</script>

<template>
  <AppBar title="完工回報" back />
  <div class="screen has-actionbar">
    <div v-if="job && draft" class="pad section-gap">
      <div class="helper-banner"><iconify-icon icon="solar:info-circle-linear" style="color:#c98a20;font-size:18px"></iconify-icon>
        <div>填寫回執並完成派工：提交後寫入 <b>its_biz_job_report</b>，費用明細串接 <b>settle</b> 建立結算單與配件費用，狀態轉 5 → 6 已完工。</div></div>

      <div class="form-group">
        <div v-for="f in fieldDefs" :key="f.field" class="fg-row">
          <div class="fg-l req">{{ f.label }}</div>
          <div class="select" :class="{ placeholder: !draft[f.field] }" @click="openPicker(f.field, f.dict, f.label)">
            <span>{{ draft[f.field] ? DICT[f.dict][draft[f.field]] : '請選擇' }}</span><iconify-icon icon="solar:alt-arrow-down-linear" style="color:var(--ink-400)"></iconify-icon>
          </div>
        </div>
        <div v-if="draft.completestate === '3'" class="fg-row">
          <div class="fg-l req">預約下次到場</div>
          <input v-model="draft.visitDate" type="datetime-local" class="input" />
        </div>
        <div class="fg-row">
          <div class="fg-l req">{{ isLogistics ? '其他意見' : '處理內容' }}</div>
          <textarea v-model="draft.content" class="textarea" maxlength="200" placeholder="請描述處理內容、更換項目與測試結果"></textarea>
          <div class="charcount">{{ draft.content.length }}/200</div>
        </div>
        <div v-if="job.subjob.overendwork === '01'" class="fg-row">
          <div class="fg-l">超時原因</div>
          <textarea v-model="draft.timeoutreason" class="textarea" maxlength="200" style="min-height:64px" placeholder="本單已超時，請說明原因"></textarea>
        </div>
        <div class="fg-row">
          <div class="fg-l">附件照片</div>
          <div class="uploader">
            <div v-for="(src, i) in draft.photos" :key="i" style="position:relative">
              <img class="up-tile" :src="src" alt="附件" />
              <button class="iconbtn" style="position:absolute;top:-6px;right:-6px;width:22px;height:22px;background:var(--danger-500);color:#fff;border-radius:50%;font-size:14px" @click="draft.photos.splice(i, 1)"><iconify-icon icon="solar:close-circle-bold"></iconify-icon></button>
            </div>
            <div class="up-add" @click="pickPhoto"><iconify-icon icon="solar:camera-add-linear"></iconify-icon></div>
            <input ref="fileInput" type="file" accept="image/*" capture="environment" style="display:none" @change="onFile" />
          </div>
        </div>
        <div v-if="needSign" class="fg-row" style="border:0">
          <div class="fg-l">門市簽名確認 <span v-if="draft.sign" style="color:var(--ok-500);margin-left:auto">已簽名</span><span v-else class="muted" style="margin-left:auto" @click="clearSign">清除</span></div>
          <canvas ref="canvas" class="sign-pad" style="width:100%" @pointerdown="down" @pointermove="move" @pointerup="up" @pointerleave="up" @click="startSignature"></canvas>
          <div v-if="!draft.sign" class="muted small center" style="margin-top:6px">請門市人員於上方簽名</div>
        </div>
      </div>

      <!-- 費用明細 -->
      <div>
        <div class="sec-title"><span class="bar" style="background:var(--ok-500)"></span><span class="t">費用明細</span>
          <span class="more" style="color:var(--brand-600);font-weight:600" @click="chargeOpen = true"><iconify-icon icon="solar:add-circle-linear"></iconify-icon> 新增費用</span></div>
        <template v-if="draft.charges.length">
          <div v-for="(c, i) in draft.charges" :key="i" class="charge-item">
            <div class="ci-top">
              <span class="tag" :class="'charge-type-' + c.chargetype">{{ c.chargetype_dictText }}</span>
              <span class="name">{{ c.chargename }}</span>
              <button class="iconbtn" style="color:var(--danger-500);font-size:20px" @click="tech.removeChargeLine(i)"><iconify-icon icon="solar:close-circle-linear"></iconify-icon></button>
            </div>
            <div class="ci-grid">
              <div class="ci-f"><div class="l">單價（未稅）· 稅率 {{ c.taxrate }}%</div><div class="ci-price">{{ money(c.price) }} <span class="muted small">/{{ c.unit }}</span></div></div>
              <div class="ci-f"><div class="l">數量</div>
                <div class="stepper"><button @click="c.qty = Math.max(1, c.qty - 1)">−</button><input v-model.number="c.qty" type="number" min="1" /><button @click="c.qty = c.qty + 1">+</button></div></div>
              <div class="ci-f"><div class="l">折扣</div><input v-model.number="c.discount" type="number" min="0" class="input" style="padding:8px 10px" /></div>
              <div class="ci-f"><div class="l">小計（未稅）</div><div class="ci-price" style="color:var(--brand-600)">{{ money(c.price * c.qty - (c.discount || 0)) }}</div></div>
            </div>
          </div>
        </template>
        <div v-else class="card pad center muted small">尚未新增費用，若本次有料件或工時請點「新增費用」</div>
      </div>

      <div class="totals">
        <div class="tot-row"><span class="tk">配件費合計</span><span class="tv">{{ money(totals.parts) }}</span></div>
        <div class="tot-row"><span class="tk">服務費合計</span><span class="tv">{{ money(totals.service) }}</span></div>
        <div class="tot-row"><span class="tk">折扣</span><span class="tv">- {{ money(totals.disc) }}</span></div>
        <div class="tot-row grand"><span class="tk">本單合計</span><span class="tv">{{ money(totals.total) }}</span></div>
      </div>
    </div>
  </div>

  <div class="actionbar"><button class="btn btn-success block" :disabled="!valid || tech.actionLoading" @click="submit">提交回執並完成派工</button></div>

  <!-- 字典選擇 -->
  <BottomSheet v-model:open="pickerOpen" :title="pickerTitle">
    <div v-for="(label, key) in DICT[pickerDict]" :key="key" class="opt" :class="{ sel: draft[pickerField] === key }" @click="pickValue(String(key))">
      {{ label }}<iconify-icon v-if="draft[pickerField] === key" class="ck" icon="solar:check-circle-bold" style="font-size:22px"></iconify-icon>
    </div>
  </BottomSheet>

  <!-- 費用選擇 -->
  <BottomSheet v-model:open="chargeOpen" title="選擇費用項目">
    <div v-for="c in tech.charges" :key="c.chargecode" class="charge-pick" @click="addCharge(c.chargecode)">
      <span class="tag" :class="'charge-type-' + c.chargetype">{{ c.chargetype_dictText }}</span>
      <div class="grow"><div class="cp-name">{{ c.chargename }}</div><div class="cp-sub">{{ c.chargeclass_dictText }} · {{ c.unit }}</div></div>
      <span class="cp-price">{{ money(c.pricenet) }}</span>
    </div>
  </BottomSheet>
</template>
