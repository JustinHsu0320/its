/**
 * OSS 技師端 — 型別定義
 *
 * 欄位 1:1 沿用舊系統 its_biz_job / its_biz_subjob / its_biz_receipt；
 * 狀態碼採 SPEC §10.1。對應 API：its/golang/.doc/oss-api.postman_collection.json。
 * §3.2：interface 定物件、type 定聯合；全程禁止 any。
 */
export type JobState = '2' | '3' | '4' | '5' | '6' | '7' | '8' | '8.5' | '9' | '10' | '99'
export type JobPriority = '1' | '2' | '3'

/** 流轉軌跡（its_biz_circulation） */
export interface Circulation {
  circulationtype: string
  type: string
  createTime: string
  createBy: string
  makercode?: string
  content: string
  appendix?: string[]
}

/** 回執（its_biz_receipt + its_biz_partscharge 投影） */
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
}

/** 派工（its_biz_subjob） */
export interface Subjob {
  subjobcode: string
  state: JobState
  completestate: string
  completestate_dictText?: string
  handletype: string
  makercode: string
  makername: string
  makertype: string
  engineer: string
  receivingtimeex: string
  receivingtimeact: string
  overreceiving: string
  startworktimeex: string
  startworktimeact: string
  overstartwork: string
  endworktimeex: string
  endworktimeact: string
  overendwork: string
  appointcount: number
  repaircount: number
  partscharge: number | null
  servicecharge: number | null
  discount: number | null
  totalpay: number | null
  reviewcomment?: string
  refusereason?: string
  settlecomment?: string
  svrcptcmfm: string
  satisfaction: number
  satisfactiontiptext?: string
  receipts: Receipt[]
}

/** 工單（its_biz_job ⋈ subjob） */
export interface Job {
  id: string
  jobcode: string
  state: JobState
  jobtype: string
  priority: JobPriority
  storecode: string
  storename: string
  address: string
  createTime: string
  repair: string
  repaircontact: string
  jobfrom: string
  assetscode: string
  assetsname: string
  depict: string
  appendix: string[]
  cancelreason?: string
  subjob: Subjob
  circulations: Circulation[]
}

/** 費用主檔（its_mst_charge） */
export interface Charge {
  chargecode: string
  chargename: string
  chargetype: string
  chargetype_dictText: string
  pricenet: number
  taxrate: number
  chargeclass_dictText: string
  unit: string
}

/** 回報草稿的費用明細列 */
export interface ChargeLine {
  chargecode: string
  chargename: string
  chargetype: string
  chargetype_dictText: string
  chargeclass: string
  price: number
  taxrate: number
  unit: string
  qty: number
  discount: number
}

/** 完工回報草稿 */
export interface ReportDraft {
  jobId: string
  servicetype: string
  reason: string
  handleclass: string
  completestate: string
  visitDate: string
  content: string
  timeoutreason: string
  photos: string[]
  sign: boolean
  charges: ChargeLine[]
}

/** 廠商主檔（ssp_mst_assets_maker） */
export interface MakerContact {
  contacts?: string
  emergcontacts?: string
  tel?: string
  emergtel?: string
  role: string
  urgent?: boolean
}
export interface Maker {
  makercode: string
  name: string
  classcode_dictText: string
  handletype_dictText: string
  jobtype_dictText: string
  work24h: string
  workstarttime: string
  workendtime: string
  respondHours: number
  sla: { lv: string; start: number; end: number; dot: string }[]
  contacts: MakerContact[]
}

/** 首頁待辦統計 */
export interface StateCounts {
  '3': number; '4': number; '5': number; '8': number; '8.5': number; over: number
  [k: string]: number
}
