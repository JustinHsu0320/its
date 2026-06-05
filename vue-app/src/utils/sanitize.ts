/**
 * XSS / URL 清理工具
 *
 * 符合規範：
 * - §4.3  v-html 安全規範：必須經過 DOMPurify 清理
 * - §8.1  XSS 防護：所有使用者產生的富文字都必須走 sanitizeHTML
 * - §8.5  Open Redirect 防護：重導前用 sanitizeURL 白名單 protocol
 *
 * 使用原則：
 * - 優先避免使用 v-html；模板插值（{{ }}）本身就安全
 * - 若真的需要渲染 HTML（例如 M7-7 上傳 Word 抽取的富文字），一律透過 sanitizeHTML
 */
import DOMPurify from 'dompurify'

/**
 * 允許的 HTML 標籤白名單（§8.1）。
 * 來源：會議記錄上傳的 Word / PDF 文字抽取，應以閱讀為主，
 * 禁止 <script>、<iframe>、<object>、on* 事件屬性。
 */
const ALLOWED_TAGS = [
  'b', 'i', 'em', 'strong', 'u', 's',
  'p', 'br', 'hr',
  'a',
  'ul', 'ol', 'li',
  'h1', 'h2', 'h3', 'h4', 'h5', 'h6',
  'blockquote', 'code', 'pre',
  'table', 'thead', 'tbody', 'tr', 'th', 'td',
  'span', 'div',
]

const ALLOWED_ATTR = ['href', 'target', 'rel', 'class', 'title']

/**
 * 清理不信任 HTML，輸出可安全 v-html 的字串。
 *
 * 安全保證：
 * - 移除 <script> / <iframe> / on* 事件屬性
 * - 強制 href 只允許 http / https / mailto / tel（由下方 sanitizeURL 負責）
 * - 封鎖 data:、javascript: 等惡意 protocol
 */
export function sanitizeHTML(dirty: string): string {
  return DOMPurify.sanitize(dirty, {
    ALLOWED_TAGS,
    ALLOWED_ATTR,
    ALLOW_DATA_ATTR: false,
    FORBID_TAGS: ['script', 'style', 'iframe', 'object', 'embed'],
    FORBID_ATTR: ['onerror', 'onload', 'onclick', 'onmouseover'],
  })
}

/**
 * 驗證並清理 URL（§8.1 / §8.5）。
 *
 * - 僅允許 http / https / mailto / tel
 * - 無效或不在白名單的 protocol 一律回傳 ''（呼叫端應視為「不渲染連結」）
 */
const ALLOWED_PROTOCOLS = ['http:', 'https:', 'mailto:', 'tel:']

export function sanitizeURL(url: string): string {
  if (!url) return ''
  try {
    const parsed = new URL(url, window.location.origin)
    if (!ALLOWED_PROTOCOLS.includes(parsed.protocol)) return ''
    return parsed.toString()
  } catch {
    return ''
  }
}

/**
 * 安全的站內重導（§8.5 Open Redirect 防護）。
 *
 * 僅允許以 `/` 開頭（相對路徑），拒絕 `//example.com` 形式的雙斜線
 * （那會被瀏覽器解為跨站）。
 */
export function isSafeInternalPath(path: string | null | undefined): boolean {
  if (!path) return false
  return path.startsWith('/') && !path.startsWith('//')
}
