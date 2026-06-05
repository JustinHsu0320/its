/**
 * exportXlsx.ts — 將前端 data array 轉成 .xlsx 並觸發下載。
 *
 * 使用情境：
 *   - DataTable 的「匯出 Excel」按鈕：點擊後直接下載當前頁 / 全部資料
 *   - 各 list 頁面若要另做客製匯出（例如加 header 說明 sheet），也可呼叫
 *
 * 欄位對照策略：
 *   1. 若呼叫端提供 columns（含 { key, label }），依此定義順序與表頭
 *   2. 否則自動用第一筆資料的所有 keys，表頭使用 key
 *
 * 注意：
 *   - 若欄位值是物件 / 陣列，JSON.stringify 後塞入避免「[object Object]」
 *   - null / undefined 顯示為空字串
 */
import * as XLSX from 'xlsx'

export interface ExportColumn {
  /** 資料物件中的 key（支援 dot path 例如 'customer.name'） */
  key: string
  /** Excel 表頭顯示名稱 */
  label: string
  /** 可選：自訂 getter（優先於 key） */
  getter?: (row: any) => unknown
}

function getByPath(obj: any, path: string): unknown {
  return path.split('.').reduce((cur: any, seg: string) => (cur == null ? cur : cur[seg]), obj)
}

function normalizeCell(v: unknown): unknown {
  if (v == null) return ''
  if (typeof v === 'object') {
    // Date 物件顯示為 ISO；其他物件/陣列 JSON 化
    if (v instanceof Date) return v.toISOString()
    try { return JSON.stringify(v) } catch { return String(v) }
  }
  return v
}

function deriveColumns(rows: any[]): ExportColumn[] {
  if (!rows.length) return []
  const keys = Object.keys(rows[0] as object)
  return keys.map((k) => ({ key: k, label: k }))
}

/**
 * 將資料匯出為 xlsx 並觸發下載。
 *
 * @param filename   下載檔名（不用加副檔名；會自動補 .xlsx）
 * @param rows       原始資料陣列
 * @param columns    欄位定義；不給時自動從資料 key 推導
 * @param sheetName  工作表名（預設 'Sheet1'）
 */
export function exportToXlsx(
  filename: string,
  rows: any[],
  columns?: ExportColumn[],
  sheetName = 'Sheet1',
): void {
  const cols = (columns && columns.length) ? columns : deriveColumns(rows)
  const header = cols.map((c) => c.label)
  const body = rows.map((row) =>
    cols.map((c) => normalizeCell(c.getter ? c.getter(row) : getByPath(row, c.key))),
  )
  const aoa = [header, ...body]
  const ws = XLSX.utils.aoa_to_sheet(aoa)
  // 自動欄寬：以每欄最長字串長度 + 2
  const widths = header.map((_, colIdx) => {
    const maxLen = Math.max(
      String(header[colIdx] ?? '').length,
      ...body.map((r) => String(r[colIdx] ?? '').length),
    )
    return { wch: Math.min(Math.max(maxLen + 2, 8), 60) }
  })
  ws['!cols'] = widths

  const wb = XLSX.utils.book_new()
  XLSX.utils.book_append_sheet(wb, ws, sheetName.slice(0, 31))

  const safeName = (filename || 'export').replace(/[\\/:*?"<>|]/g, '_')
  const stamp = new Date().toISOString().slice(0, 19).replace(/[:T]/g, '-')
  XLSX.writeFile(wb, `${safeName}-${stamp}.xlsx`)
}
