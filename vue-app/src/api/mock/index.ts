/**
 * 模擬 API 引擎（VITE_USE_MOCK=true）
 * 以記憶體陣列重現技師工作流的狀態轉移（移植自 app-redesign/app.js）。
 * 介面與 api/modules/{job,master}.ts 的真實實作對齊。狀態機依 SPEC §10。
 */
import type { ApiListParams, ApiListResult } from '@/lib/api'
import type { Job, Charge, Maker, StateCounts, ReportDraft, Receipt } from '@/types/oss'
import { ORDERS, CHARGES_MASTER, MAKER, PHOTO1 } from './data'

const clone = <T>(v: T): T => JSON.parse(JSON.stringify(v))
let orders: Job[] = clone(ORDERS)
const delay = <T>(v: T, ms = 280): Promise<T> => new Promise((r) => setTimeout(() => r(v), ms))
const now = () => '2026-06-05 14:30'

function byId(id: string): Job {
  const o = orders.find((x) => x.id === id || x.jobcode === id)
  if (!o) throw new Error('查無工單')
  return o
}
function circ(o: Job, circulationtype: string, type: string, content: string, by = '林志明', appendix: string[] = []): void {
  o.circulations.push({ circulationtype, type, createTime: now(), createBy: by, makercode: o.subjob.makername, content, appendix })
}

export const mockJobApi = {
  async listJobs(params: ApiListParams = {}): Promise<ApiListResult<Job>> {
    const state = params.filters?.state
    const kw = (params.q ?? '').trim()
    let list = orders.filter((o) => {
      if (state && String(o.state) !== String(state)) return false
      if (kw && !(o.depict + o.jobcode + o.assetsname + o.storename).includes(kw)) return false
      return true
    })
    list = [...list].sort((a, b) => b.createTime.localeCompare(a.createTime))
    return delay({ data: list, total: list.length, page: 1, pageSize: list.length })
  },
  async getJob(id: string): Promise<Job> { return delay(clone(byId(id))) },
  async counts(): Promise<StateCounts> {
    const c: StateCounts = { '3': 0, '4': 0, '5': 0, '8': 0, '8.5': 0, over: 0 }
    orders.forEach((o) => {
      if (o.state in c) c[o.state]++
      const s = o.subjob
      if (['3', '4', '5'].includes(o.state) && (s.overreceiving === '01' || s.overstartwork === '01' || s.overendwork === '01')) c.over++
    })
    return delay(c)
  },

  // ── 工作流（SPEC §10.2）─────────────────────────────────
  async accept(id: string): Promise<Job> {
    const o = byId(id); o.state = '4'; o.subjob.state = '4'; o.subjob.receivingtimeact = now(); o.subjob.overreceiving = '02'
    circ(o, '4', '接單', '已接單，將盡速到場處理。'); return delay(clone(o))
  },
  async reject(id: string, reason: string): Promise<Job> {
    const o = byId(id); o.state = '2'; o.subjob.state = '2'; o.subjob.refusereason = reason
    circ(o, '2', '請求轉派', reason); return delay(clone(o))
  },
  /** 開始作業：job 級 report 端點 = 4→5（subjob 級開始時戳 §10.3 待擴充） */
  async start(id: string): Promise<Job> {
    const o = byId(id); o.state = '5'; o.subjob.state = '5'; o.subjob.startworktimeact = now(); o.subjob.overstartwork = '02'
    circ(o, '90', '開始作業', '已到場開始作業。'); return delay(clone(o))
  },
  /** 完工回報提交：settle = 5→6（建回執 + 配件費用，彙總 partscharge/servicecharge/totalpay） */
  async submitReport(id: string, draft: ReportDraft): Promise<Job> {
    const o = byId(id); const s = o.subjob
    let parts = 0, service = 0, disc = 0
    draft.charges.forEach((c) => { const sub = c.price * c.qty; disc += c.discount || 0; if (c.chargetype === '2') service += sub; else parts += sub })
    const D = (m: Record<string, string>, k: string) => m[k] ?? ''
    const { RECEIPT_SERVICE, RECEIPT_BREAK, RECEIPT_HANDLE, COMPLETE_STATE } = await import('@/constants/dict')
    const receipt: Receipt = {
      receiptcode: `RCPT-${o.id.slice(2)}-1`,
      servicetype_dictText: D(RECEIPT_SERVICE, draft.servicetype), reason_dictText: D(RECEIPT_BREAK, draft.reason),
      handleclass_dictText: D(RECEIPT_HANDLE, draft.handleclass), completestate_dictText: D(COMPLETE_STATE, draft.completestate),
      content: draft.content, partscharge: parts, servicecharge: service, discount: disc, createTime: now(), createBy: '林志明',
    }
    s.completestate = draft.completestate; s.completestate_dictText = D(COMPLETE_STATE, draft.completestate)
    s.partscharge = parts; s.servicecharge = service; s.discount = disc; s.totalpay = parts + service - disc
    s.receipts = [receipt]; s.svrcptcmfm = ''
    o.state = '6'; s.state = '6'; s.endworktimeact = now(); s.overendwork = s.overendwork || '02'
    circ(o, '5', '完工回報', draft.content || '已完工並提交回執。', '林志明', draft.photos)
    circ(o, '6', '結算', '回執已提交，工單完工。', '系統')
    return delay(clone(o))
  },
  async comment(id: string, content: string): Promise<Job> {
    const o = byId(id); circ(o, '91', '評論', content); return delay(clone(o))
  },
  /** 同意修改費用：8.5→6（chargeconfirm 子流程 §10.3 暫以狀態更新對應） */
  async confirmFee(id: string): Promise<Job> {
    const o = byId(id); o.state = '6'; o.subjob.state = '6'
    circ(o, '96', '費用確認', '已同意調整後之費用。'); return delay(clone(o))
  },
  /** 拒絕修改費用：退回待審批，由總部重新處理 */
  async rejectFee(id: string, reason: string): Promise<Job> {
    const o = byId(id); o.state = '7'; o.subjob.state = '7'; o.subjob.refusereason = reason
    circ(o, '60', '拒絕修改費用', reason); return delay(clone(o))
  },
}

export const mockMasterApi = {
  async listCharges(): Promise<Charge[]> { return delay(clone(CHARGES_MASTER)) },
  async getMaker(): Promise<Maker> { return delay(clone(MAKER)) },
}

export const MOCK_PHOTO = PHOTO1
