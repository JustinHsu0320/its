/**
 * Job Store — 維修工單狀態管理
 *
 * §5.1 Setup Store；§5.2 組件只透過 actions 變更狀態。
 * 封裝：工單查詢（篩選 / 分頁）、看板統計、詳情抽屜、主檔快取、工作流動作。
 * 所有 HTTP 走 api/modules/{job,master}.ts（§11.1）。
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { jobApi } from '@/api/modules/job'
import { masterApi } from '@/api/modules/master'
import type {
  Job, JobCounts, Vendor, Charge, Engineer, AssignRule, AssignPayload,
} from '@/types/oss'

export interface JobFilters {
  state: string
  priority: string
  makercode: string
  storegroup: string
}

const emptyCounts = (): JobCounts => ({
  pending: 0, processing: 0, accept: 0, done: 0, settle: 0, settled: 0, reject: 0, fee: 0, over: 0, total: 0,
})

export const useJobStore = defineStore('job', () => {
  // ─── State ─────────────────────────────────────────────────
  const jobs = ref<Job[]>([])
  const total = ref(0)
  const page = ref(1)
  const pageSize = ref(20)
  const loading = ref(false)
  const filters = ref<JobFilters>({ state: '', priority: '', makercode: '', storegroup: '' })
  const keyword = ref('')

  const counts = ref<JobCounts>(emptyCounts())

  // 各狀態分頁清單（驗收 / 結算頁專用，避免污染主清單篩選）
  const acceptanceList = ref<Job[]>([])
  const settlementList = ref<Job[]>([])
  const settledList = ref<Job[]>([])

  // 看板：全量工單（供分布 / 廠商工作量 / 待辦計算）
  const dashboardJobs = ref<Job[]>([])

  // 詳情抽屜
  const current = ref<Job | null>(null)
  const drawerOpen = ref(false)

  // 動作 Modal（dispatch / approve / reject / settle / comment / cancel）
  type ModalType = 'dispatch' | 'approve' | 'reject' | 'settle' | 'comment' | 'cancel'
  const modal = ref<{ type: ModalType; id: string } | null>(null)
  function openModal(type: ModalType, id: string): void { modal.value = { type, id } }
  function closeModal(): void { modal.value = null }

  // 主檔快取
  const vendors = ref<Vendor[]>([])
  const charges = ref<Charge[]>([])
  const assignRules = ref<AssignRule[]>([])

  const actionLoading = ref(false)

  // ─── Getters ──────────────────────────────────────────────
  const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))
  const storeGroups = computed(() => [...new Set(jobs.value.map((o) => o.storegroup))])

  /** Modal 目標工單：優先用抽屜目前工單，否則自各清單以 id 尋得 */
  const modalJob = computed<Job | null>(() => {
    if (!modal.value) return null
    const id = modal.value.id
    if (current.value?.id === id) return current.value
    return [...jobs.value, ...acceptanceList.value, ...settlementList.value, ...settledList.value]
      .find((o) => o.id === id) ?? null
  })

  // ─── Actions：查詢 ─────────────────────────────────────────
  async function fetchList(): Promise<void> {
    loading.value = true
    try {
      const f: Record<string, string> = {}
      if (filters.value.state) f.state = filters.value.state
      if (filters.value.priority) f.priority = filters.value.priority
      if (filters.value.makercode) f.makercode = filters.value.makercode
      if (filters.value.storegroup) f.storegroup = filters.value.storegroup
      const res = await jobApi.list({ page: page.value, pageSize: pageSize.value, q: keyword.value || undefined, filters: f })
      jobs.value = res.data
      total.value = res.total
    } finally {
      loading.value = false
    }
  }

  async function fetchCounts(): Promise<void> {
    counts.value = await jobApi.counts()
  }

  function setFilter<K extends keyof JobFilters>(key: K, value: JobFilters[K]): void {
    filters.value[key] = value
    page.value = 1
    void fetchList()
  }
  function setKeyword(v: string): void { keyword.value = v; page.value = 1; void fetchList() }
  function resetFilters(): void {
    filters.value = { state: '', priority: '', makercode: '', storegroup: '' }
    keyword.value = ''
    page.value = 1
    void fetchList()
  }
  function setPage(p: number): void { page.value = p; void fetchList() }

  /** 依狀態抓取（驗收=6 / 待結算=9 / 已結算=10） */
  async function fetchByState(state: string): Promise<Job[]> {
    const res = await jobApi.list({ page: 1, pageSize: 100, filters: { state } })
    return res.data
  }
  /** 看板：統計 + 全量工單 + 廠商主檔 */
  async function loadDashboard(): Promise<void> {
    const [c, res] = await Promise.all([jobApi.counts(), jobApi.list({ page: 1, pageSize: 200 })])
    counts.value = c
    dashboardJobs.value = res.data
    await fetchVendors()
  }
  async function fetchAcceptance(): Promise<void> { acceptanceList.value = await fetchByState('6') }
  async function fetchSettlement(): Promise<void> {
    settlementList.value = await fetchByState('9')
    settledList.value = await fetchByState('10')
  }

  // ─── Actions：詳情抽屜 ─────────────────────────────────────
  async function openJob(id: string): Promise<void> {
    drawerOpen.value = true
    current.value = await jobApi.get(id)
  }
  function closeDrawer(): void { drawerOpen.value = false; current.value = null }

  // ─── Actions：主檔 ────────────────────────────────────────
  async function fetchMasters(): Promise<void> {
    const [v, c, r] = await Promise.all([masterApi.listVendors(), masterApi.listCharges(), masterApi.listAssignRules()])
    vendors.value = v; charges.value = c; assignRules.value = r
  }
  async function fetchVendors(): Promise<void> { if (!vendors.value.length) vendors.value = await masterApi.listVendors() }
  function listEngineers(makercode: string): Promise<Engineer[]> { return masterApi.listEngineers(makercode) }

  // ─── Actions：工作流（SPEC §10.2）─────────────────────────
  /** 動作完成後同步抽屜 / 清單 / 統計 */
  async function refreshAfterAction(updated?: Job): Promise<void> {
    if (updated && current.value && current.value.id === updated.id) current.value = updated
    await Promise.all([fetchList(), fetchCounts()])
  }

  async function assign(id: string, payload: AssignPayload): Promise<void> {
    actionLoading.value = true
    try { await refreshAfterAction(await jobApi.assign(id, payload)) } finally { actionLoading.value = false }
  }
  async function review(id: string, decision: 'approve' | 'reject', content: string): Promise<void> {
    actionLoading.value = true
    try { await refreshAfterAction(await jobApi.circulation(id, { decision, content })) } finally { actionLoading.value = false }
  }
  async function financeSettle(id: string, comment: string): Promise<void> {
    actionLoading.value = true
    try { await refreshAfterAction(await jobApi.financeSettle(id, comment)) } finally { actionLoading.value = false }
  }
  async function comment(id: string, content: string): Promise<void> {
    actionLoading.value = true
    try { current.value = await jobApi.comment(id, content) } finally { actionLoading.value = false }
  }
  async function cancel(id: string, reason: string): Promise<void> {
    actionLoading.value = true
    try { await refreshAfterAction(await jobApi.cancel(id, reason)); closeDrawer() } finally { actionLoading.value = false }
  }

  /** 批量驗收通過 / 批量結算 */
  async function batchReview(ids: string[]): Promise<void> {
    actionLoading.value = true
    try { for (const id of ids) await jobApi.circulation(id, { decision: 'approve', content: '批量審批通過' }); await Promise.all([fetchAcceptance(), fetchCounts()]) } finally { actionLoading.value = false }
  }
  async function batchSettle(ids: string[]): Promise<void> {
    actionLoading.value = true
    try { for (const id of ids) await jobApi.financeSettle(id, '批量結算'); await Promise.all([fetchSettlement(), fetchCounts()]) } finally { actionLoading.value = false }
  }

  return {
    // state
    jobs, total, page, pageSize, loading, filters, keyword, counts,
    acceptanceList, settlementList, settledList, dashboardJobs,
    current, drawerOpen, modal, openModal, closeModal, vendors, charges, assignRules, actionLoading,
    // getters
    totalPages, storeGroups, modalJob,
    // actions
    fetchList, fetchCounts, setFilter, setKeyword, resetFilters, setPage,
    fetchByState, fetchAcceptance, fetchSettlement, loadDashboard,
    openJob, closeDrawer, fetchMasters, fetchVendors, listEngineers,
    assign, review, financeSettle, comment, cancel, batchReview, batchSettle,
  }
})
