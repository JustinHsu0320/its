/**
 * 字典與顯示輔助（全繁體中文 / 台灣）— 沿用舊系統碼（SPEC §10.1）
 */
export const JOB_STATE: Record<string, string> = {
  '2': '已拒絕', '3': '待接受', '4': '已接受', '5': '處理中', '6': '已完工',
  '7': '待審批', '8': '已駁回', '8.5': '費用確認', '9': '待結算', '10': '已結算', '11': '已關閉', '99': '已作廢',
}
export const JOB_PRIORITY: Record<string, string> = { '1': '一般', '2': '重要', '3': '緊急' }
export const JOB_TYPE: Record<string, string> = { '1': '維修', '2': '保養', '3': '巡檢', '4': '安裝', '5': '物流異常' }
export const HANDLE_TYPE: Record<string, string> = { '1': '到場維修', '2': '廠商維修', '3': '遠端處理' }
export const JOB_FROM: Record<string, string> = { '1': '電話報修', '2': 'App 報修', '3': '系統派發', '4': '巡檢轉單' }
// 回執字典
export const RECEIPT_SERVICE: Record<string, string> = { '1': '現場維修', '2': '更換零件', '3': '保養清潔', '4': '調校設定', '5': '無法處理' }
export const RECEIPT_BREAK: Record<string, string> = { '1': '自然耗損', '2': '人為損壞', '3': '電力異常', '4': '耗材用盡', '5': '原因不明' }
export const RECEIPT_HANDLE: Record<string, string> = { '1': '已修復', '2': '暫時處理', '3': '需後續追蹤', '4': '轉原廠' }
export const COMPLETE_STATE: Record<string, string> = { '1': '已完工', '2': '部分完工', '3': '需再次到場', '4': '無法完工' }

export const DICT: Record<string, Record<string, string>> = {
  JOB_STATE, JOB_PRIORITY, JOB_TYPE, HANDLE_TYPE, JOB_FROM,
  RECEIPT_SERVICE, RECEIPT_BREAK, RECEIPT_HANDLE, COMPLETE_STATE,
}

export function stateClass(s: string): string { return 'st-' + String(s).replace('.', '') }
export function stateText(s: string): string { return JOB_STATE[s] ?? s }
export function priorityClass(p: string): string { return 'pr-' + p }
export function priorityText(p: string): string { return JOB_PRIORITY[p] ?? '' }
export function money(v: number | null | undefined): string { return v == null ? 'NT$ 0' : 'NT$ ' + Number(v).toLocaleString('zh-TW') }
export function starCount(v: number | undefined): number { return Math.round((v || 0) / 10) }
