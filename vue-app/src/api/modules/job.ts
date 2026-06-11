/**
 * 工單 API（技師端）— §11.1 所有 HTTP 集中此處
 *
 * 端點對映（its/golang/.doc/oss-api.postman_collection.json）：
 *   讀取  GET  /its-biz-job?state=&q=&order=createTime.desc&page=
 *         GET  /its-biz-job/:id
 *   工作流 POST /its-biz-job/:id/{accept,reject,report,settle}（SPEC §10.2）
 *         POST /its-biz-circulation（評論）
 *
 * 狀態對應：接單 accept(3→4)、請求轉派 reject(3→2)、開始作業 report(4→5)、
 *           完工回報 settle(5→6)。費用確認(8.5) 子流程為 §10.3 待擴充，暫以 Generic CRUD。
 */
import { api, type ApiListParams, type ApiListResult } from '@/lib/api'
import type { Job, StateCounts, ReportDraft } from '@/types/oss'
import { mockJobApi } from '@/api/mock'

const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'
const JOB = '/its-biz-job'

/** 把回報草稿轉成 settle 的 body（postman §02） */
function settleBody(draft: ReportDraft) {
  return {
    completestate: draft.completestate,
    content: draft.content,
    servicetype: draft.servicetype,
    reason: draft.reason,
    handleclass: draft.handleclass,
    charges: draft.charges.map((c) => ({
      chargetype: c.chargetype, chargecode: c.chargecode, chargename: c.chargename,
      chargeclass: c.chargeclass, quantity: c.qty, price: c.price, discount: c.discount,
    })),
  }
}

export const jobApi = {
  async list(params: ApiListParams = {}): Promise<ApiListResult<Job>> {
    if (USE_MOCK) return mockJobApi.listJobs(params)
    return api.list<Job>(JOB, { order: 'createTime.desc', pageSize: 50, ...params })
  },
  async get(id: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.getJob(id)
    return api.get<Job>(JOB, id)
  },
  async counts(): Promise<StateCounts> {
    if (USE_MOCK) return mockJobApi.counts()
    const res = await api.list<Job>(JOB, { page: 1, pageSize: 100 })
    const c: StateCounts = { '3': 0, '4': 0, '5': 0, '8': 0, '8.5': 0, over: 0 }
    res.data.forEach((o) => {
      if (o.state in c) c[o.state]++
      const s = o.subjob
      if (s && ['3', '4', '5'].includes(o.state) && (s.overreceiving === '01' || s.overstartwork === '01' || s.overendwork === '01')) c.over++
    })
    return c
  },

  accept(id: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.accept(id)
    return api.request<Job>('POST', `${JOB}/${id}/accept`, { content: '已接單' }).then((r) => r.data)
  },
  reject(id: string, reason: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.reject(id, reason)
    return api.request<Job>('POST', `${JOB}/${id}/reject`, { reason }).then((r) => r.data)
  },
  /** 開始作業 4→5（report 端點） */
  start(id: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.start(id)
    return api.request<Job>('POST', `${JOB}/${id}/report`, { content: '已開始作業', completestate: '' }).then((r) => r.data)
  },
  /** 完工回報提交 5→6（settle 端點，建回執 + 費用） */
  submitReport(id: string, draft: ReportDraft): Promise<Job> {
    if (USE_MOCK) return mockJobApi.submitReport(id, draft)
    return api.request<Job>('POST', `${JOB}/${id}/settle`, settleBody(draft)).then((r) => r.data)
  },
  comment(id: string, content: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.comment(id, content)
    return api.create<Job>('/its-biz-circulation', { jobcode: id, circulationtype: '91', content })
  },
  /**
   * 同意修改費用 8.5→6。走 confirm-fee 工作流端點。
   * 註：state 已是後端保護欄位，不可再以 Generic CRUD PUT 直接寫入。
   */
  confirmFee(id: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.confirmFee(id)
    return api.request<Job>('POST', `${JOB}/${id}/confirm-fee`, { decision: 'confirm' }).then((r) => r.data)
  },
  /** 不同意修改費用 8.5→5（退回重新結算）。同一 confirm-fee 端點以 decision 區分。 */
  rejectFee(id: string, reason: string): Promise<Job> {
    if (USE_MOCK) return mockJobApi.rejectFee(id, reason)
    return api.request<Job>('POST', `${JOB}/${id}/confirm-fee`, { decision: 'reject', content: reason }).then((r) => r.data)
  },
}
