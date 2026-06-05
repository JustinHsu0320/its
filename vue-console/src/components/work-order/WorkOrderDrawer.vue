<!--
  WorkOrderDrawer.vue — 工單詳情抽屜
  區塊：基本資訊 / 派工資訊(SLA 達標·超時) / 回執及費用 / 流轉軌跡時間軸 + 動作。
  讀取 jobStore.current；動作經 jobStore.openModal 開啟對應 Modal。
-->
<script setup lang="ts">
import { computed } from 'vue'
import { useJobStore } from '@/stores'
import { JOB_TYPE, JOB_FROM, HANDLE_TYPE, JOB_PRIORITY, money, starCount, stateText } from '@/constants/dict'
import StatusTag from './StatusTag.vue'
import type { Job } from '@/types/oss'

const jobStore = useJobStore()
const job = computed<Job | null>(() => jobStore.current)

/** 動作按鈕（依狀態）：[modalType, 文案, class] */
const actions = computed(() => {
  const o = job.value
  if (!o) return [] as Array<[string, string, string]>
  const a: Array<[string, string, string]> = []
  if (o.state === '1') a.push(['dispatch', '派工', 'btn-primary'])
  if (o.state === '6') { a.push(['reject', '駁回', 'btn-danger']); a.push(['approve', '審批通過', 'btn-success']) }
  if (o.state === '9') a.push(['settle', '結算', 'btn-primary'])
  if (['1', '3', '4', '5'].includes(o.state)) a.push(['cancel', '作廢', 'btn-ghost'])
  return a
})

const dotMap: Record<string, [string, string]> = {
  報修: ['#8794a3', 'solar:document-add-linear'], 派工: ['#0081ff', 'solar:posts-carousel-vertical-linear'],
  接單: ['#0ea5a5', 'solar:check-circle-linear'], 開始作業: ['#f08a24', 'solar:wrench-linear'],
  完工回報: ['#16a36a', 'solar:clipboard-check-linear'], 費用調整: ['#8b5cf6', 'solar:dollar-minimalistic-linear'],
  簽核通過: ['#0066d6', 'solar:check-read-linear'], 駁回: ['#e5484d', 'solar:close-circle-linear'],
  退回: ['#e5484d', 'solar:undo-left-linear'], 結算: ['#16a36a', 'solar:wallet-money-linear'],
  作廢: ['#8794a3', 'solar:close-circle-linear'], 評論: ['#5b6b7b', 'solar:chat-round-line-linear'],
}
function dot(type: string): [string, string] { return dotMap[type] ?? ['#8794a3', 'solar:document-linear'] }

/** SLA 欄位：超時(01) → 紅標；達標(02 且有實際時間) → 綠標 */
function slaTag(over: string, act: string): { text: string; cls: string } | null {
  if (over === '01') return { text: '超時', cls: 'badge-error' }
  if (over === '02' && act) return { text: '達標', cls: 'badge-success' }
  return null
}
const reviewNoteCls = computed(() => {
  const s = job.value?.state
  return s === '8.5' ? 'bg-lightpurple text-purple' : s === '8' ? 'bg-lightwarning text-warning' : 'bg-lightprimary text-primaryemphasis'
})
</script>

<template>
  <!-- 遮罩 -->
  <transition name="fade">
    <div v-if="jobStore.drawerOpen" class="fixed inset-0 bg-black/40 z-40" @click="jobStore.closeDrawer()"></div>
  </transition>

  <!-- 抽屜 -->
  <transition name="slide">
    <aside v-if="jobStore.drawerOpen && job"
           class="fixed top-0 right-0 bottom-0 w-[760px] max-w-[94vw] bg-muted z-50 flex flex-col shadow-2xl">
      <!-- header -->
      <div class="flex items-center gap-3 px-5 py-4 bg-white border-b border-border">
        <div>
          <div class="text-[17px] font-extrabold text-dark flex items-center gap-2">{{ job.jobcode }} <StatusTag :value="job.state" /></div>
          <div class="text-[12px] text-bodytext/70 mt-0.5">{{ JOB_TYPE[job.jobtype] }} · {{ job.assetsname }} · {{ job.storename }}</div>
        </div>
        <button class="ml-auto w-9 h-9 grid place-items-center rounded-lg text-bodytext hover:bg-muted" aria-label="關閉" @click="jobStore.closeDrawer()">
          <iconify-icon icon="solar:close-square-linear" class="text-xl"></iconify-icon>
        </button>
      </div>

      <div class="flex-1 overflow-y-auto p-5 space-y-4">
        <!-- 基本資訊 -->
        <section class="card">
          <div class="card-title"><span class="card-accent"></span><span class="font-bold">基本資訊</span></div>
          <div class="p-5 grid grid-cols-2 gap-x-6 gap-y-0">
            <div class="kv"><span>資產</span><b>{{ job.assetsname }} <small class="text-bodytext/60">{{ job.assetscode }}</small></b></div>
            <div class="kv"><span>設備型號</span><b>{{ job.model }}</b></div>
            <div class="kv"><span>門市</span><b>{{ job.storename }} <small class="text-bodytext/60">{{ job.storecode }}</small></b></div>
            <div class="kv"><span>區域</span><b>{{ job.storegroup }}</b></div>
            <div class="kv col-span-2"><span>地址</span><b>{{ job.address }}</b></div>
            <div class="kv"><span>報修人</span><b>{{ job.repair }} · <span class="text-primaryemphasis">{{ job.repaircontact }}</span></b></div>
            <div class="kv"><span>建立時間</span><b>{{ job.createTime }}</b></div>
            <div class="kv"><span>優先級</span><b><StatusTag kind="priority" :value="job.priority" /></b></div>
            <div class="kv"><span>工單來源</span><b>{{ JOB_FROM[job.jobfrom || ''] || '—' }}</b></div>
            <div class="kv col-span-2"><span>問題描述</span><b><span class="block rounded-lg bg-lightsuccess/70 text-success px-3 py-2 leading-relaxed">{{ job.depict }}</span></b></div>
            <div v-if="job.cancelreason" class="kv col-span-2"><span>作廢理由</span><b><span class="block rounded-lg bg-muted text-bodytext px-3 py-2">{{ job.cancelreason }}</span></b></div>
          </div>
        </section>

        <!-- 派工資訊 -->
        <section v-if="job.makercode" class="card">
          <div class="card-title"><span class="card-accent"></span><span class="font-bold">派工資訊</span></div>
          <div class="p-5">
            <div class="grid grid-cols-2 gap-x-6 gap-y-0">
              <div class="kv"><span>派工單號</span><b>{{ job.subjobcode }}</b></div>
              <div class="kv"><span>維護廠商</span><b>{{ job.makername }}</b></div>
              <div class="kv"><span>工程師</span><b>{{ job.engineer || '未指派' }}</b></div>
              <div class="kv"><span>處理類型</span><b>{{ HANDLE_TYPE[job.handletype] || '—' }}</b></div>
              <div class="kv"><span>派單人</span><b>{{ job.subcreateby || '—' }} <small class="text-bodytext/60">{{ job.subcreatetime }}</small></b></div>
              <div class="kv"><span>催修次數</span><b>{{ job.repaircount }} 次</b></div>
              <div class="kv"><span>預計接單</span><b>{{ job.receivingtimeex || '—' }}</b></div>
              <div class="kv"><span>實際接單</span><b>{{ job.receivingtimeact || '—' }} <span v-if="slaTag(job.overreceiving, job.receivingtimeact)" class="badge" :class="slaTag(job.overreceiving, job.receivingtimeact)!.cls">{{ slaTag(job.overreceiving, job.receivingtimeact)!.text }}</span></b></div>
              <div class="kv"><span>預計開始</span><b>{{ job.startworktimeex || '—' }}</b></div>
              <div class="kv"><span>實際開始</span><b>{{ job.startworktimeact || '—' }} <span v-if="slaTag(job.overstartwork, job.startworktimeact)" class="badge" :class="slaTag(job.overstartwork, job.startworktimeact)!.cls">{{ slaTag(job.overstartwork, job.startworktimeact)!.text }}</span></b></div>
              <div class="kv"><span>預計完成</span><b>{{ job.endworktimeex || '—' }}</b></div>
              <div class="kv"><span>實際完成</span><b>{{ job.endworktimeact || '—' }} <span v-if="slaTag(job.overendwork, job.endworktimeact)" class="badge" :class="slaTag(job.overendwork, job.endworktimeact)!.cls">{{ slaTag(job.overendwork, job.endworktimeact)!.text }}</span></b></div>
              <div v-if="job.satisfaction" class="kv col-span-2"><span>滿意度</span><b><span class="text-[#f5b338] tracking-widest">{{ '★'.repeat(starCount(job.satisfaction)) }}<span class="text-border">{{ '★'.repeat(5 - starCount(job.satisfaction)) }}</span></span> <small class="text-bodytext/60">{{ job.satisfactiontiptext }}</small></b></div>
            </div>
            <div v-if="job.reviewcomment" class="mt-3">
              <div class="text-[11px] text-bodytext/60 mb-1.5">審批備註</div>
              <div class="rounded-lg px-3 py-2 text-[13px]" :class="reviewNoteCls">{{ job.reviewcomment }}</div>
            </div>
            <div v-if="job.settlecomment" class="mt-3">
              <div class="text-[11px] text-bodytext/60 mb-1.5">結算備註</div>
              <div class="rounded-lg px-3 py-2 text-[13px] bg-lightprimary text-primaryemphasis">{{ job.settlecomment }}</div>
            </div>
          </div>
        </section>

        <!-- 回執及費用 -->
        <section v-if="job.receipts.length" class="card">
          <div class="card-title"><span class="card-accent bg-success"></span><span class="font-bold">回執及費用</span></div>
          <div class="p-5 space-y-4">
            <div v-for="r in job.receipts" :key="r.receiptcode">
              <div class="flex items-center justify-between">
                <span class="badge badge-neutral">{{ r.receiptcode }}</span>
                <span class="text-[11px] text-bodytext/60">{{ r.createTime }} · {{ r.createBy }}</span>
              </div>
              <div class="grid grid-cols-2 gap-x-6 gap-y-0 mt-2">
                <div class="kv"><span>服務類型</span><b>{{ r.servicetype_dictText }}</b></div>
                <div class="kv"><span>故障原因</span><b>{{ r.reason_dictText }}</b></div>
                <div class="kv"><span>處理分類</span><b>{{ r.handleclass_dictText }}</b></div>
                <div class="kv"><span>完工狀態</span><b>{{ r.completestate_dictText }}</b></div>
              </div>
              <div class="rounded-lg bg-muted px-3 py-2 mt-2 text-[13px]">{{ r.content }}</div>
              <div class="flex items-center gap-5 mt-2.5 text-[12px] text-bodytext">
                <span>配件費 <b class="text-dark">{{ money(r.partscharge) }}</b></span>
                <span>服務費 <b class="text-dark">{{ money(r.servicecharge) }}</b></span>
                <span>折扣 <b class="text-dark">-{{ money(r.discount) }}</b></span>
                <span class="ml-auto text-primaryemphasis font-bold">合計 {{ money(r.partscharge + r.servicecharge - r.discount) }}</span>
              </div>
            </div>
          </div>
        </section>

        <!-- 流轉軌跡 -->
        <section class="card">
          <div class="card-title"><span class="card-accent bg-bodytext"></span><span class="font-bold">流轉軌跡</span><span class="text-[11px] text-bodytext/60">{{ job.circulations.length }} 筆</span></div>
          <div class="p-5">
            <ol class="relative">
              <li v-for="(c, i) in [...job.circulations].reverse()" :key="i" class="flex gap-3 pb-4 relative">
                <span class="absolute left-[13px] top-7 bottom-0 w-px bg-border" v-if="i < job.circulations.length - 1"></span>
                <span class="w-7 h-7 rounded-full grid place-items-center text-white shrink-0 z-10" :style="{ background: dot(c.type)[0] }">
                  <iconify-icon :icon="dot(c.type)[1]" class="text-sm"></iconify-icon>
                </span>
                <div class="flex-1 min-w-0">
                  <div class="flex items-baseline gap-2"><span class="font-bold text-dark">{{ c.type }}</span><span class="ml-auto text-[11px] text-bodytext/60">{{ c.createTime }}</span></div>
                  <div class="text-[11px] text-bodytext/60 mt-0.5">{{ c.createBy }}<span v-if="c.makercode"> · {{ c.makercode }}</span></div>
                  <div class="text-[13px] text-bodytext bg-muted rounded-lg px-3 py-2 mt-1.5">{{ c.content }}</div>
                </div>
              </li>
            </ol>
            <button class="btn btn-outline btn-sm mt-2" @click="jobStore.openModal('comment', job.id)">
              <iconify-icon icon="solar:chat-round-line-linear"></iconify-icon>新增評論
            </button>
          </div>
        </section>
      </div>

      <!-- footer 動作 -->
      <div v-if="actions.length" class="flex items-center gap-2.5 px-5 py-3.5 bg-white border-t border-border">
        <span class="text-[11px] text-bodytext/50 mr-auto">狀態：{{ stateText(job.state) }}</span>
        <button v-for="[type, label, cls] in actions" :key="type" class="btn" :class="cls" @click="jobStore.openModal(type as any, job!.id)">{{ label }}</button>
      </div>
    </aside>
  </transition>
</template>

<style scoped>
.kv { display: flex; gap: 10px; padding: 9px 0; border-bottom: 1px dashed var(--tw-border, #eef1f5); align-items: flex-start; }
.kv > span { flex: 0 0 84px; color: #8190a0; font-size: 12px; padding-top: 1px; }
.kv > b { flex: 1; color: #0d1b2a; font-weight: 500; min-width: 0; }
.fade-enter-active, .fade-leave-active { transition: opacity .22s; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
.slide-enter-active, .slide-leave-active { transition: transform .28s cubic-bezier(.32,.72,0,1); }
.slide-enter-from, .slide-leave-to { transform: translateX(100%); }
</style>
