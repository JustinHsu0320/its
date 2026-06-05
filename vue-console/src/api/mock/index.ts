/**
 * 模擬 API 引擎（VITE_USE_MOCK=true）
 *
 * 以記憶體陣列重現舊系統工作流的狀態轉移（移植自 admin-redesign/app.js 的事件處理），
 * 介面與 api/modules/{job,master}.ts 的真實實作對齊，讓上層 store / 元件無感切換。
 * 狀態機與端點對映依 SPEC §10。
 */
import type { ApiListParams, ApiListResult } from '@/lib/api'
import type { Job, Vendor, Engineer, Charge, AssignRule, JobCounts, AssignPayload, ReviewPayload } from '@/types/oss'
import { ORDERS, VENDORS, ENGINEERS, CHARGES_MASTER, ASSIGN_RULES, CURRENT_USER } from './data'

// 深拷貝種子，避免污染原始常數（HMR 重載時保留變更）
const clone = <T>(v: T): T => JSON.parse(JSON.stringify(v))
let orders: Job[] = clone(ORDERS)
const rules: AssignRule[] = clone(ASSIGN_RULES)

const delay = <T>(v: T, ms = 260): Promise<T> => new Promise((r) => setTimeout(() => r(v), ms))
const now = () => '2026-06-05 16:00'
const ME = CURRENT_USER.display_name

function byId(id: string): Job {
  const o = orders.find((x) => x.id === id || x.jobcode === id)
  if (!o) throw new Error('查無工單')
  return o
}
function circ(o: Job, type: string, content: string, maker = ''): void {
  o.circulations.push({ type, createTime: now(), createBy: ME, makercode: maker, content })
}

// ─── 讀取 ──────────────────────────────────────────────────────
function applyFilters(list: Job[], p: ApiListParams): Job[] {
  const f = p.filters ?? {}
  const kw = (p.q ?? '').trim()
  return list.filter((o) => {
    if (f.state && o.state !== f.state) return false
    if (f.priority && o.priority !== f.priority) return false
    if (f.makercode && o.makercode !== f.makercode) return false
    if (f.storegroup && o.storegroup !== f.storegroup) return false
    if (kw && !(o.jobcode + o.storename + o.assetsname + o.depict).includes(kw)) return false
    return true
  })
}

export const mockJobApi = {
  async listJobs(params: ApiListParams = {}): Promise<ApiListResult<Job>> {
    let list = applyFilters(orders, params)
    // 預設依建立時間新到舊
    list = [...list].sort((a, b) => b.createTime.localeCompare(a.createTime))
    const total = list.length
    const page = params.page ?? 1
    const pageSize = params.pageSize ?? 20
    const data = list.slice((page - 1) * pageSize, page * pageSize)
    return delay({ data, total, page, pageSize })
  },
  async getJob(id: string): Promise<Job> {
    return delay(clone(byId(id)))
  },
  async counts(): Promise<JobCounts> {
    const c: JobCounts = { pending: 0, processing: 0, accept: 0, done: 0, settle: 0, settled: 0, reject: 0, fee: 0, over: 0, total: orders.length }
    orders.forEach((o) => {
      if (o.state === '1') c.pending++
      if (['3', '4', '5'].includes(o.state)) c.processing++
      if (o.state === '6') c.done++
      if (o.state === '9') c.settle++
      if (o.state === '10') c.settled++
      if (o.state === '8') c.reject++
      if (o.state === '8.5') c.fee++
      if (['3', '4', '5'].includes(o.state) && (o.overreceiving === '01' || o.overstartwork === '01' || o.overendwork === '01')) c.over++
    })
    return delay(c)
  },

  // ─── 工作流（SPEC §10.2）──────────────────────────────────────
  async assign(id: string, p: AssignPayload): Promise<Job> {
    const o = byId(id)
    const v = VENDORS.find((x) => x.makercode === p.makercode)
    o.state = '3'
    o.subjobcode = 'SUB-' + o.id.slice(2)
    o.makercode = p.makercode
    o.makername = v?.name ?? p.makercode
    o.handletype = o.handletype || '1'
    o.engineer = p.engineer ? (ENGINEERS[p.makercode]?.find((e) => e.code === p.engineer)?.name ?? '') : ''
    o.subcreateby = ME
    o.subcreatetime = now()
    o.receivingtimeex = '2026-06-05 17:00'
    o.startworktimeex = '2026-06-05 19:00'
    o.endworktimeex = '2026-06-05 23:00'
    o.overreceiving = '02'
    circ(o, '派工', `已派工 ${o.makername}${p.content ? '：' + p.content : ''}`, p.makercode)
    return delay(clone(o))
  },
  async accept(id: string, content = ''): Promise<Job> {
    const o = byId(id); o.state = '4'; o.receivingtimeact = now(); circ(o, '接單', content || '已接單', o.makercode); return delay(clone(o))
  },
  async reject(id: string, reason: string): Promise<Job> {
    const o = byId(id); o.state = '2'; circ(o, '退回', reason, o.makercode); return delay(clone(o))
  },
  async comment(id: string, content: string): Promise<Job> {
    const o = byId(id); circ(o, '評論', content); return delay(clone(o))
  },
  /** 驗收簽核：approve {6,7}→9；reject {6,7}→8 */
  async circulation(id: string, p: ReviewPayload): Promise<Job> {
    const o = byId(id)
    if (p.decision === 'approve') {
      o.state = '9'; o.reviewcomment = p.content || '審批通過'; o.approver = ME; o.approveTime = now()
      circ(o, '簽核通過', p.content || '審批通過')
    } else {
      o.state = '8'; o.reviewcomment = p.content; o.svrcptcmfm = '03'
      circ(o, '駁回', p.content)
    }
    return delay(clone(o))
  },
  /** 財務結算 9→10（§10.3 暫以狀態更新 + circulation 表示） */
  async financeSettle(id: string, comment: string): Promise<Job> {
    const o = byId(id); o.state = '10'; o.settlecomment = comment || '已結算'
    o.circulations.push({ type: '結算', createTime: now(), createBy: '財務', content: comment || '結算完成' })
    return delay(clone(o))
  },
  async cancel(id: string, reason: string): Promise<Job> {
    const o = byId(id); o.state = '99'; o.cancelreason = reason; circ(o, '作廢', reason); return delay(clone(o))
  },
}

export const mockMasterApi = {
  async listVendors(): Promise<Vendor[]> { return delay(clone(VENDORS)) },
  async listEngineers(makercode: string): Promise<Engineer[]> { return delay(clone(ENGINEERS[makercode] ?? [])) },
  async listCharges(): Promise<Charge[]> { return delay(clone(CHARGES_MASTER)) },
  async listAssignRules(): Promise<AssignRule[]> { return delay(clone(rules)) },
}
