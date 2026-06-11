/**
 * OSS 維修管理 — 型別定義
 *
 * 欄位 1:1 沿用舊系統 its_biz_job / its_biz_subjob / its_biz_receipt 投影
 * （唯讀檢視表 its_biz_job_view），狀態碼採新系統 SPEC §10.1。
 * 對應 API 契約：its/golang/.doc/oss-api.postman_collection.json
 *
 * §3.2：使用 interface 定義物件、type 定義聯合 / 工具型別；全程禁止 any。
 */

/** SPEC §10.1 工單狀態碼（'' = 後端新建尚未派工） */
export type JobState = '' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '8.5' | '9' | '10' | '99'
export type JobPriority = '1' | '2' | '3'

/** 流轉軌跡（its_biz_circulation 投影） */
export interface Circulation {
  type: string
  createTime: string
  createBy: string
  makercode?: string
  content: string
}

/** 回執費用明細 */
export interface ReceiptCharge {
  chargename: string
  chargetype_dictText: string
  qty: number
  price: number
  discount: number
}

/** 回執（its_biz_receipt + its_biz_partscharge） */
export interface Receipt {
  receiptcode: string
  servicetype_dictText: string
  reason_dictText: string
  handleclass_dictText: string
  completestate_dictText: string
  content: string
  partscharge: number
  servicecharge: number
  discount: number
  createTime: string
  createBy: string
  charges: ReceiptCharge[]
}

/**
 * 工單（its_biz_job_view：job ⋈ subjob 投影）。
 * 原型呈現核心欄位；完整 40+ 欄位於舊系統 1:1 保留。
 */
export interface Job {
  id: string
  jobcode: string
  state: JobState
  subjobcode: string
  jobtype: string
  priority: JobPriority
  jobfrom?: string
  // 門市 / 資產
  storecode: string
  storename: string
  storegroup: string
  address: string
  assetscode: string
  assetsname: string
  model: string
  depict: string
  repair: string
  repaircontact: string
  createTime: string
  createBy: string
  // 派工
  makercode: string
  makername: string
  engineer: string
  handletype: string
  completestate: string
  subcreateby?: string
  subcreatetime?: string
  repaircount: number
  appointcount: number
  // SLA 時間（預計 / 實際 / 超時旗標 01=超時 02=達標）
  receivingtimeex: string
  receivingtimeact: string
  startworktimeex: string
  startworktimeact: string
  endworktimeex: string
  endworktimeact: string
  overreceiving: string
  overstartwork: string
  overendwork: string
  // 費用
  partscharge: number | null
  servicecharge: number | null
  discount: number | null
  totalpay: number | null
  svrcptcmfm: string
  satisfaction: number
  satisfactiontiptext?: string
  // 簽核 / 結算
  reviewcomment?: string
  approver?: string
  approveTime?: string
  settlecomment?: string
  cancelreason?: string
  // 關聯子集合
  circulations: Circulation[]
  receipts: Receipt[]
}

/** 維護廠商（ssp_mst_assets_maker） */
export interface Vendor {
  makercode: string
  name: string
  classcode_dictText: string
  handletype: string
  tel: string
  contacts: string
  work24h: boolean
  workstart: string
  workend: string
  respond: number
  /** 依優先級的 SLA：s=開工時數 e=完工時數 */
  sla: Record<string, { s: number; e: number }>
}

/** 工程師（its_mst_user） */
export interface Engineer {
  code: string
  name: string
}

/** 費用主檔（its_mst_charge） */
export interface Charge {
  chargecode: string
  chargename: string
  chargetype: string
  chargetype_dictText: string
  pricenet: number
  taxrate: number
  unit: string
}

/** 派案規則（its_biz_assign） */
export interface AssignRule {
  id: string
  store: string
  handletype: string
  vendor: string
  orderlevel: number
  remarks: string
}

/** 看板統計 */
export interface JobCounts {
  pending: number
  processing: number
  accept: number
  done: number
  settle: number
  settled: number
  reject: number
  fee: number
  over: number
  total: number
}

// ─── 工作流動作 payload（對應 postman §02 工單工作流） ──────────────
export interface AssignPayload { makercode: string; engineer: string; content: string }
export interface ReviewPayload { decision: 'approve' | 'reject'; content: string }
