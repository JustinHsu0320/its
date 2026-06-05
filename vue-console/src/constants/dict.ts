/**
 * 字典與顯示輔助（全繁體中文 / 台灣）
 *
 * 狀態碼採新系統 SPEC §10.1；對應舊系統 dict（JOB_STATE / JOB_PRIORITY …）。
 */
import type { JobState, JobPriority, Job } from '@/types/oss'

export const JOB_STATE: Record<string, string> = {
  '1': '待派案', '2': '已退回', '3': '待接受', '4': '已接受', '5': '處理中', '6': '已完工',
  '7': '待審批', '8': '已駁回', '8.5': '費用確認', '9': '待結算', '10': '已結算', '99': '已作廢',
}
export const JOB_PRIORITY: Record<string, string> = { '1': '一般', '2': '重要', '3': '緊急' }
export const JOB_TYPE: Record<string, string> = { '1': '維修', '2': '保養', '3': '巡檢', '4': '安裝', '5': '物流異常' }
export const JOB_FROM: Record<string, string> = { '1': '電話報修', '2': 'App 報修', '3': '系統派發', '4': '巡檢轉單' }
export const HANDLE_TYPE: Record<string, string> = { '1': '到場維修', '2': '廠商維修', '3': '遠端處理' }
export const COMPLETE_STATE: Record<string, string> = { '1': '已完工', '2': '部分完工', '3': '需再次到場', '4': '無法完工' }

/** 狀態碼 → CSS class（對應 main.css 的 .st-*；8.5 → st-85） */
export function stateClass(s: string): string {
  return 'st-' + String(s).replace('.', '')
}
export function stateText(s: string): string {
  return JOB_STATE[s] ?? s
}
export function priorityClass(p: string): string {
  return 'pr-' + p
}
export function priorityText(p: string): string {
  return JOB_PRIORITY[p] ?? ''
}

/** 金額顯示（千分位）；null → 破折號 */
export function money(v: number | null | undefined): string {
  return v == null ? '—' : 'NT$ ' + Number(v).toLocaleString('zh-TW')
}

/** 滿意度（0–50）→ 0–5 星 */
export function starCount(v: number | undefined): number {
  return Math.round((v || 0) / 10)
}

/** 一筆工單是否 SLA 超時 */
export function isOverdue(o: Pick<Job, 'overreceiving' | 'overstartwork' | 'overendwork'>): boolean {
  return o.overreceiving === '01' || o.overstartwork === '01' || o.overendwork === '01'
}

export const ACTIVE_STATES: JobState[] = ['3', '4', '5']
