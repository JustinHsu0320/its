/**
 * Tech Store — 技師接案 / 回報狀態管理
 * §5.1 Setup Store；§5.2 組件只透過 actions 變更狀態。所有 HTTP 走 api/modules（§11.1）。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { jobApi } from '@/api/modules/job'
import { masterApi } from '@/api/modules/master'
import type { Job, Charge, Maker, ReportDraft, ChargeLine } from '@/types/oss'

export const useTechStore = defineStore('tech', () => {
  // ── State ──────────────────────────────────────────────
  const allJobs = ref<Job[]>([])
  const loading = ref(false)
  const listState = ref('')        // 列表狀態分頁（''=全部）
  const keyword = ref('')
  const current = ref<Job | null>(null)
  const maker = ref<Maker | null>(null)
  const charges = ref<Charge[]>([])
  const reportDraft = ref<ReportDraft | null>(null)
  const actionLoading = ref(false)

  // ── Getters ────────────────────────────────────────────
  const list = computed(() =>
    allJobs.value.filter((o) => {
      if (listState.value && String(o.state) !== listState.value) return false
      const kw = keyword.value.trim()
      if (kw && !(o.depict + o.jobcode + o.assetsname + o.storename).includes(kw)) return false
      return true
    }),
  )
  const chipCount = (state: string): number =>
    state === '' ? allJobs.value.length : allJobs.value.filter((o) => String(o.state) === state).length

  /** 首頁待辦統計 */
  const counts = computed(() => {
    const c = { '3': 0, '4': 0, '5': 0, '6': 0, '8': 0, '8.5': 0, over: 0 } as Record<string, number>
    allJobs.value.forEach((o) => {
      if (o.state in c) c[o.state]++
      const s = o.subjob
      if (['3', '4', '5'].includes(o.state) && (s.overreceiving === '01' || s.overstartwork === '01' || s.overendwork === '01')) c.over++
    })
    return c
  })

  // ── Actions ────────────────────────────────────────────
  async function fetchJobs(): Promise<void> {
    loading.value = true
    try { allJobs.value = (await jobApi.list({})).data } finally { loading.value = false }
  }
  async function openJob(id: string): Promise<void> { current.value = await jobApi.get(id) }
  async function fetchMaker(): Promise<void> { if (!maker.value) maker.value = await masterApi.getMaker() }
  async function fetchCharges(): Promise<void> { if (!charges.value.length) charges.value = await masterApi.listCharges() }

  async function refresh(updated: Job): Promise<void> {
    current.value = updated
    await fetchJobs()
  }

  async function accept(id: string): Promise<void> { actionLoading.value = true; try { await refresh(await jobApi.accept(id)) } finally { actionLoading.value = false } }
  async function start(id: string): Promise<void> { actionLoading.value = true; try { await refresh(await jobApi.start(id)) } finally { actionLoading.value = false } }
  async function reject(id: string, reason: string): Promise<void> { actionLoading.value = true; try { await refresh(await jobApi.reject(id, reason)) } finally { actionLoading.value = false } }
  async function confirmFee(id: string): Promise<void> { actionLoading.value = true; try { await refresh(await jobApi.confirmFee(id)) } finally { actionLoading.value = false } }
  async function rejectFee(id: string, reason: string): Promise<void> { actionLoading.value = true; try { await refresh(await jobApi.rejectFee(id, reason)) } finally { actionLoading.value = false } }
  async function comment(id: string, content: string): Promise<void> { actionLoading.value = true; try { current.value = await jobApi.comment(id, content) } finally { actionLoading.value = false } }
  async function submitReport(id: string): Promise<void> {
    if (!reportDraft.value) return
    actionLoading.value = true
    try { await refresh(await jobApi.submitReport(id, reportDraft.value)); reportDraft.value = null } finally { actionLoading.value = false }
  }

  // ── 回報草稿 ────────────────────────────────────────────
  function initDraft(jobId: string): void {
    reportDraft.value = { jobId, servicetype: '', reason: '', handleclass: '', completestate: '', visitDate: '', content: '', timeoutreason: '', photos: [], sign: false, charges: [] }
  }
  function ensureDraft(jobId: string): ReportDraft {
    if (!reportDraft.value || reportDraft.value.jobId !== jobId) initDraft(jobId)
    return reportDraft.value as ReportDraft
  }
  function addChargeLine(c: Charge): void {
    const d = reportDraft.value; if (!d) return
    d.charges.push({ chargecode: c.chargecode, chargename: c.chargename, chargetype: c.chargetype, chargetype_dictText: c.chargetype_dictText, chargeclass: c.chargeclass_dictText, price: c.pricenet, taxrate: c.taxrate, unit: c.unit, qty: 1, discount: 0 })
  }
  function removeChargeLine(i: number): void { reportDraft.value?.charges.splice(i, 1) }

  function reportTotals(): { parts: number; service: number; disc: number; total: number } {
    let parts = 0, service = 0, disc = 0
    ;(reportDraft.value?.charges ?? []).forEach((c: ChargeLine) => {
      const sub = c.price * c.qty; disc += c.discount || 0
      if (c.chargetype === '2') service += sub; else parts += sub
    })
    return { parts, service, disc, total: parts + service - disc }
  }

  return {
    allJobs, loading, listState, keyword, current, maker, charges, reportDraft, actionLoading,
    list, chipCount, counts,
    fetchJobs, openJob, fetchMaker, fetchCharges,
    accept, start, reject, confirmFee, rejectFee, comment, submitReport,
    initDraft, ensureDraft, addChargeLine, removeChargeLine, reportTotals,
  }
})
