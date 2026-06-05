/**
 * 敏感資料遮蔽工具（Utility 版本）
 *
 * 符合規範：
 * - §12.2 敏感資料遮蔽：電話、Email、身分證、信用卡號顯示時必須遮蔽
 * - §19.1 PDPA：客戶清單、案件快照畫面須對個資欄位做視覺遮罩
 *
 * 使用原則：
 * - 遮蔽只在「顯示」時套用；傳給 API 的 payload 維持原始值
 * - 原始值應由使用者點擊「顯示」或具權限的管理者才能看到
 *
 * ─── 與 `composables/useDataMask.ts` 的差異 ─────────────────────
 * 本專案目前存在「兩份遮罩函式」：
 *   • utils/mask.ts（本檔）：純函式 + maskCreditCard + maybeMask（權限切換）
 *   • composables/useDataMask.ts：純函式 + useDataMask() wrapper（便於模板解構）
 *
 * 兩者規則「相容但不完全相同」（例如 maskIdCard 尾碼保留位數不同），
 * 新功能若需要「依權限切換是否遮罩」請優先用本檔的 `maybeMask`；
 * 若只是模板內解構方便請用 composables 版本。
 *
 * TODO(tech-debt)：未來應合併為單一 source-of-truth，避免維護兩套規則。
 */

/** Email：`foo@bar.com` → `fo***@bar.com` */
export function maskEmail(email: string | null | undefined): string {
  if (!email) return ''
  const idx = email.indexOf('@')
  if (idx < 2) return email
  return email.slice(0, 2) + '***' + email.slice(idx)
}

/** 手機／市話：保留前 4 碼 + 後 3 碼，中間星號。長度 < 7 時全遮。 */
export function maskPhone(phone: string | null | undefined): string {
  if (!phone) return ''
  const digits = phone.replace(/\D/g, '')
  if (digits.length < 7) return '*'.repeat(phone.length)
  const head = digits.slice(0, 4)
  const tail = digits.slice(-3)
  return `${head}***${tail}`
}

/** 身分證號：保留首 3 碼 + 末 3 碼。 */
export function maskIdCard(id: string | null | undefined): string {
  if (!id) return ''
  if (id.length < 6) return '*'.repeat(id.length)
  return id.slice(0, 3) + '****' + id.slice(-3)
}

/** 信用卡號：僅顯示末 4 碼。 */
export function maskCreditCard(num: string | null | undefined): string {
  if (!num) return ''
  const digits = num.replace(/\D/g, '')
  if (digits.length < 4) return '*'.repeat(num.length)
  return `**** **** **** ${digits.slice(-4)}`
}

/** 地址：保留前 6 字，其餘以 `****` 取代（預防清單頁面長列地址洩漏）。 */
export function maskAddress(addr: string | null | undefined): string {
  if (!addr) return ''
  if (addr.length <= 6) return addr
  return addr.slice(0, 6) + '****'
}

/**
 * 依權限選擇是否遮蔽。
 * 在清單 / 卡片這類公開畫面回傳遮蔽版本；擁有 `customer:view_pii`
 * 權限時回傳原始值（由呼叫端帶入 canSeePII flag）。
 */
export function maybeMask<T>(
  canSeePII: boolean,
  raw: T | null | undefined,
  masker: (v: T) => string,
): string {
  if (raw === null || raw === undefined) return ''
  return canSeePII ? String(raw) : masker(raw)
}
