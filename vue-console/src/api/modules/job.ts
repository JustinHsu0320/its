/**
 * 工單 API — §11.1 所有 HTTP 集中此處，禁止 View 直接發請求
 *
 * 端點對映（its/golang/.doc/oss-api.postman_collection.json）：
 *   讀取  GET  /its-biz-job-view        （唯讀檢視表，Supabase 式查詢）
 *         GET  /its-biz-job/:id
 *         GET  /its-biz-job/:id/circulations
 *   工作流 POST /its-biz-job/:id/{assign,accept,reject,report,settle,circulation}（SPEC §10.2）
 *
 * VITE_USE_MOCK=true 時改走 src/api/mock；其餘走真實 Go API。
 */
import { api, type ApiListParams, type ApiListResult } from '@/lib/api'
import type { Job, JobCounts, AssignPayload, ReviewPayload } from '@/types/oss'
import { mockJobApi } from '@/api/mock'

const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'
const VIEW = '/its-biz-job-view'
const JOB = '/its-biz-job'

export const jobApi = {
  /** 工單查詢（看板 / 列表）。filters 走精確比對、q 走多欄位 OR ILIKE */
  async list(params: ApiListParams = {}): Promise<ApiListResult<Job>> {
    if (USE_MOCK) return mockJobApi.listJobs(params)
    return api.list<Job>(VIEW, { order: 'createTime.desc', ...params })
  },

  async get(id: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.getJob(id)
    return api.get<Job>(JOB, id)
  },

  /**
   * 看板統計：真實模式取一批資料於前端彙總。
   * ⚠️ 僅彙總前 200 筆（非全量）；資料量大時統計會失真，應改由後端提供聚合端點
   *    （如 GET /its-biz-job/stats 回各 state 計數）。此處為 PoC 權宜。
   */
  async counts(): Promise<JobCounts> {
    if (USE_MOCK) return mockJobApi.counts()
    const res = await api.list<Job>(VIEW, { page: 1, pageSize: 200 })
    const c: JobCounts = { pending: 0, processing: 0, accept: 0, done: 0, settle: 0, settled: 0, reject: 0, fee: 0, over: 0, total: res.total }
    res.data.forEach((o) => {
      // 後端新建工單 state 為空字串（尚未派工）；'1' 為 mock 種子相容值，一併視為待處理。
      if (o.state === '' || o.state === '1') c.pending++
      if (['3', '4', '5'].includes(o.state)) c.processing++
      if (o.state === '6') c.done++
      if (o.state === '9') c.settle++
      if (o.state === '10') c.settled++
      if (o.state === '8') c.reject++
      if (o.state === '8.5') c.fee++
      if (['3', '4', '5'].includes(o.state) && (o.overreceiving === '01' || o.overstartwork === '01' || o.overendwork === '01')) c.over++
    })
    return c
  },

  // ─── 工作流（非 CRUD，SPEC §10.2）───────────────────────────────
  /** 派案 {新建,2,3,6}→3 */
  assign(id: string, payload: AssignPayload): Promise<Job> {
    if (USE_MOCK) return mockJobApi.assign(id, payload)
    return api.request<Job>('POST', `${JOB}/${id}/assign`, payload).then((r) => r.data)
  },
  /** 接受 3→4 */
  accept(id: string, content = ''): Promise<Job> {
    if (USE_MOCK) return mockJobApi.accept(id, content)
    return api.request<Job>('POST', `${JOB}/${id}/accept`, { content }).then((r) => r.data)
  },
  /** 拒接 / 退回 3→2 */
  reject(id: string, reason: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.reject(id, reason)
    return api.request<Job>('POST', `${JOB}/${id}/reject`, { reason }).then((r) => r.data)
  },
  /** 驗收簽核 approve→9 / reject→8 */
  circulation(id: string, payload: ReviewPayload): Promise<Job> {
    if (USE_MOCK) return mockJobApi.circulation(id, payload)
    return api.request<Job>('POST', `${JOB}/${id}/circulation`, payload).then((r) => r.data)
  },
  /** 新增評論（circulationtype=91） */
  comment(id: string, content: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.comment(id, content)
    return api.create<Job>('/its-biz-circulation', { jobcode: id, content })
  },
  /**
   * 財務結算 9→10。走工作流端點（狀態機 + transaction）。
   * 註：state 已是後端保護欄位，不可再以 Generic CRUD PUT 直接寫入。
   */
  financeSettle(id: string, comment: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.financeSettle(id, comment)
    return api.request<Job>('POST', `${JOB}/${id}/finance-settle`, { content: comment }).then((r) => r.data)
  },
  /** 作廢 →99。走工作流端點（state 為後端保護欄位，不可由 Generic CRUD 寫入）。 */
  cancel(id: string, reason: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.cancel(id, reason)
    return api.request<Job>('POST', `${JOB}/${id}/cancel`, { reason }).then((r) => r.data)
  },
}
