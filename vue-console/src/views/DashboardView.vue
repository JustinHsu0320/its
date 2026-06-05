<script setup lang="ts">
/**
 * 維修進度看板 — KPI / 狀態分布 / SLA 達成率 / 廠商工作量 / 待辦清單
 * 對應 GET /its-biz-job-view（唯讀檢視表）。
 */
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import VueApexCharts from 'vue3-apexcharts'
import type { ApexOptions } from 'apexcharts'
import { useJobStore } from '@/stores'
import { JOB_STATE, money, isOverdue } from '@/constants/dict'
import StatusTag from '@/components/work-order/StatusTag.vue'
import type { Job } from '@/types/oss'

const router = useRouter()
const jobStore = useJobStore()
const loading = ref(true)

onMounted(async () => { try { await jobStore.loadDashboard() } finally { loading.value = false } })

const c = computed(() => jobStore.counts)
const jobs = computed(() => jobStore.dashboardJobs)

// KPI 卡（點擊 → 工單管理並帶入狀態）
const kpis = computed(() => [
  { state: '1', label: '待派案', n: c.value.pending, icon: 'solar:flag-linear', color: '#0081ff', foot: '需內勤派工' },
  { state: '5', label: '處理中', n: c.value.processing, icon: 'solar:wrench-linear', color: '#f08a24', foot: '含已接受 / 處理中' },
  { state: '6', label: '待驗收', n: c.value.done, icon: 'solar:check-read-linear', color: '#16a36a', foot: '完工待簽核' },
  { state: '9', label: '待結算', n: c.value.settle, icon: 'solar:dollar-minimalistic-linear', color: '#4f7bff', foot: '已審批待財務' },
  { state: '10', label: '已結算', n: c.value.settled, icon: 'solar:check-circle-linear', color: '#16a36a', foot: '本期完成' },
  { state: 'over', label: '超時工單', n: c.value.over, icon: 'solar:danger-triangle-linear', color: '#e5484d', foot: 'SLA 已逾時', hot: true },
])
function goWO(state: string) { router.push({ name: 'WorkOrders', query: state === 'over' ? {} : { state } }) }

// 狀態分布
const distColors: Record<string, string> = { '1': '#8794a3', '3': '#4f7bff', '4': '#0ea5a5', '5': '#f08a24', '6': '#16a36a', '8.5': '#8b5cf6', '9': '#0081ff', '10': '#34c38f', '8': '#e5484d' }
const dist = computed(() => Object.keys(distColors)
  .map((k) => ({ k, c: jobs.value.filter((o) => o.state === k).length, color: distColors[k] }))
  .filter((x) => x.c > 0))
const distTotal = computed(() => dist.value.reduce((a, b) => a + b.c, 0) || 1)

// SLA 達成率（進行中 + 已完工/結算）
const active = computed(() => jobs.value.filter((o) => ['3', '4', '5', '6', '9', '10'].includes(o.state)))
const onTime = computed(() => active.value.filter((o) => !isOverdue(o)).length)
const slaRate = computed(() => (active.value.length ? Math.round((onTime.value / active.value.length) * 100) : 100))
const slaSeries = computed(() => [slaRate.value])
const slaOptions: ApexOptions = {
  chart: { type: 'radialBar', sparkline: { enabled: true } },
  plotOptions: { radialBar: { hollow: { size: '62%' }, dataLabels: { name: { offsetY: 18, color: '#8190a0', fontSize: '12px' }, value: { offsetY: -14, color: '#16a36a', fontSize: '26px', fontWeight: 800, formatter: (v: number) => `${Math.round(v)}%` } } } },
  fill: { type: 'gradient', gradient: { shade: 'light', gradientToColors: ['#16a36a'], stops: [0, 100] } },
  colors: ['#3bbf85'], labels: ['準時達成'], stroke: { lineCap: 'round' },
}

// 廠商工作量
const vload = computed(() => jobStore.vendors.map((v) => ({ v, n: jobs.value.filter((o) => o.makercode === v.makercode && ['3', '4', '5', '6'].includes(o.state)).length })))
const maxLoad = computed(() => Math.max(1, ...vload.value.map((x) => x.n)))

// 待辦
const pendList = computed(() => jobs.value.filter((o) => o.state === '1'))
const doneList = computed(() => jobs.value.filter((o) => o.state === '6'))
function openTodo(o: Job) { jobStore.openJob(o.id) }
</script>

<template>
  <div class="page-container">
    <div class="flex items-end gap-3">
      <div>
        <h1 class="text-xl font-extrabold text-dark">維修進度看板</h1>
        <p class="text-sm text-bodytext mt-0.5">即時掌握全門市維修工單進度</p>
      </div>
    </div>

    <!-- KPI -->
    <div class="grid grid-cols-2 md:grid-cols-3 xl:grid-cols-6 gap-3.5">
      <button v-for="k in kpis" :key="k.label" class="card p-4 text-left hover:shadow-cardhover hover:-translate-y-0.5 transition-all" @click="goWO(k.state)">
        <div class="text-[12px] text-bodytext flex items-center gap-2">
          <span class="w-7 h-7 rounded-lg grid place-items-center" :style="{ background: k.color + '1a', color: k.color }"><iconify-icon :icon="k.icon" class="text-base"></iconify-icon></span>{{ k.label }}
        </div>
        <div class="text-3xl font-extrabold mt-2.5" :class="{ 'text-error': k.hot && k.n > 0 }">{{ loading ? '–' : k.n }}</div>
        <div class="text-[11px] text-bodytext/60 mt-1">{{ k.foot }}</div>
      </button>
    </div>

    <div class="grid grid-cols-1 xl:grid-cols-[1.6fr_1fr] gap-4">
      <!-- 左欄 -->
      <div class="space-y-4">
        <section class="card">
          <div class="card-title"><span class="card-accent"></span><span class="font-bold">工單狀態分布</span></div>
          <div class="p-5">
            <div class="flex h-3.5 rounded-full overflow-hidden bg-muted">
              <i v-for="d in dist" :key="d.k" :style="{ width: (d.c / distTotal * 100) + '%', background: d.color }"></i>
            </div>
            <div class="flex flex-wrap gap-x-4 gap-y-2 mt-3.5">
              <span v-for="d in dist" :key="d.k" class="flex items-center gap-1.5 text-[12px] text-bodytext">
                <span class="w-2.5 h-2.5 rounded" :style="{ background: d.color }"></span>{{ JOB_STATE[d.k] }} <b class="text-dark">{{ d.c }}</b>
              </span>
            </div>
          </div>
        </section>

        <section class="card">
          <div class="card-title"><span class="card-accent bg-warning"></span><span class="font-bold">待派案</span><span class="badge st-1">{{ pendList.length }}</span></div>
          <div class="px-5 pb-3 pt-1">
            <div v-if="!pendList.length" class="py-8 text-center text-bodytext/40">目前沒有待派案工單</div>
            <button v-for="o in pendList" :key="o.id" class="w-full flex items-center gap-3 py-3 border-b border-dashed border-border/70 last:border-0 text-left" @click="openTodo(o)">
              <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="o.priority === '3' ? 'bg-lighterror text-error' : 'bg-lightprimary text-primary'"><iconify-icon icon="solar:document-linear"></iconify-icon></span>
              <span class="flex-1 min-w-0"><span class="block font-semibold text-dark truncate">{{ o.assetsname }} <small class="text-bodytext/50">· {{ o.jobcode }}</small></span><span class="block text-[11px] text-bodytext/60 truncate">{{ o.storename }} · {{ o.depict }}</span></span>
              <StatusTag kind="priority" :value="o.priority" />
              <span class="lnk">派工</span>
            </button>
          </div>
        </section>

        <section class="card">
          <div class="card-title"><span class="card-accent bg-success"></span><span class="font-bold">待驗收</span><span class="badge st-6">{{ doneList.length }}</span></div>
          <div class="px-5 pb-3 pt-1">
            <div v-if="!doneList.length" class="py-8 text-center text-bodytext/40">目前沒有待驗收工單</div>
            <button v-for="o in doneList" :key="o.id" class="w-full flex items-center gap-3 py-3 border-b border-dashed border-border/70 last:border-0 text-left" @click="openTodo(o)">
              <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0 bg-lightsuccess text-success"><iconify-icon icon="solar:clipboard-check-linear"></iconify-icon></span>
              <span class="flex-1 min-w-0"><span class="block font-semibold text-dark truncate">{{ o.assetsname }} <small class="text-bodytext/50">· {{ o.jobcode }}</small></span><span class="block text-[11px] text-bodytext/60 truncate">{{ o.storename }} · 合計 {{ money(o.totalpay) }}</span></span>
              <span class="lnk">驗收</span>
            </button>
          </div>
        </section>
      </div>

      <!-- 右欄 -->
      <div class="space-y-4">
        <section class="card">
          <div class="card-title"><span class="card-accent bg-success"></span><span class="font-bold">SLA 達成率</span></div>
          <div class="p-5 flex items-center gap-4">
            <div class="w-[140px] shrink-0"><VueApexCharts type="radialBar" height="160" :options="slaOptions" :series="slaSeries" /></div>
            <div class="flex-1">
              <div class="flex justify-between py-1.5 text-sm"><span class="text-bodytext">進行中工單</span><b>{{ active.length }}</b></div>
              <div class="flex justify-between py-1.5 text-sm border-t border-dashed border-border/70"><span class="text-bodytext">準時</span><b class="text-success">{{ onTime }}</b></div>
              <div class="flex justify-between py-1.5 text-sm border-t border-dashed border-border/70"><span class="text-bodytext">超時</span><b class="text-error">{{ active.length - onTime }}</b></div>
            </div>
          </div>
        </section>

        <section class="card">
          <div class="card-title"><span class="card-accent"></span><span class="font-bold">廠商工作量</span></div>
          <div class="p-5 space-y-3.5">
            <div v-for="x in vload" :key="x.v.makercode">
              <div class="flex justify-between text-[13px] mb-1.5"><span>{{ x.v.name }}</span><b>{{ x.n }} 件</b></div>
              <div class="h-1.5 rounded bg-muted overflow-hidden"><i class="block h-full rounded bg-primary" :style="{ width: (x.n / maxLoad * 100) + '%' }"></i></div>
            </div>
            <div v-if="!vload.length" class="py-6 text-center text-bodytext/40 text-sm">載入中…</div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>
