/**
 * API 通訊模組 — 統一的 HTTP Client
 *
 * 符合規範：
 * - §11.1 API 通訊安全：所有 API 呼叫集中於此，禁止 View 元件直接發送 HTTP 請求
 * - §5.2  狀態管理安全：Access Token 僅存於記憶體變數 (不放 localStorage)，
 *         Refresh Token 存 localStorage 供頁面重新整理後靜默續期
 * - §11.2 回應攔截：統一處理 401 自動 refresh、錯誤格式化
 * - §11.3 Cache-Control：每個請求附帶 no-store 防止快取敏感資料
 *
 * 說明：
 * 為什麼 Access Token 不能放 localStorage？
 * → localStorage 可被任何同源 JavaScript 讀取（包括 XSS 注入的惡意腳本），
 *   放記憶體變數則在頁面關閉後自動消失，減少被竊取的風險。
 * → Refresh Token 放 localStorage 是為了讓使用者重新整理頁面後能「靜默續期」，
 *   且 Refresh Token 有效期短 + 一次性使用，風險可控。
 */

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1'

// ─── Types ────────────────────────────────────────────────────

/** §11.1：統一的列表查詢參數介面，所有 list API 都使用此結構 */
export interface ApiListParams {
  page?: number
  pageSize?: number
  order?: string                                          // 例："create_date.desc"
  filters?: Record<string, string>                        // 精確比對
  ilikeFilters?: Record<string, string>                   // 單欄位模糊搜尋 (AND)
  q?: string                                              // 多欄位 OR 模糊搜尋
  rangeFilters?: Record<string, { gte?: string; lte?: string }> // 範圍過濾
}

/** §11.1：列表回應標準結構 */
export interface ApiListResult<T> {
  data: T[]
  total: number
  page: number
  pageSize: number
}

/** §14.1：API 錯誤格式，統一給 Store 的 catch 區塊使用 */
export interface ApiError {
  code: number
  message: string
}

/** 後端 JSON 回應原始結構（內部使用，不對外曝露） */
interface RawResponse<T> {
  success: boolean
  data: T
  error?: ApiError
  meta?: { page: number; page_size: number; total: number }
  request_id?: string
  timestamp?: number
}

// ─── §5.2 Token 安全儲存 ──────────────────────────────────────
//
// Access Token 僅存於這個模組的閉包變數中，不放 localStorage。
// 頁面重整後 Access Token 會消失，由 initAuth() 用 Refresh Token 靜默取得新的。
// Refresh Token 存 localStorage 是因為它需要跨頁面生命週期存活。

/** 記憶體中的 Access Token（§5.2：不可存於 localStorage） */
let _accessToken: string | null = null

/** 取得 Access Token（僅供本模組與 authApi 使用） */
export function getAccessToken(): string | null {
  return _accessToken
}

/**
 * 設定 Token。
 * - Access Token → 記憶體變數
 * - Refresh Token → localStorage（供頁面重整後靜默續期）
 *
 * §5.2：Access Token 絕不進 localStorage / sessionStorage
 */
export function setTokens(access: string, refresh: string): void {
  _accessToken = access
  localStorage.setItem('refresh_token', refresh)
}

/**
 * 清除所有 Token（登出時呼叫）。
 * §5.2：確保記憶體和 localStorage 都清乾淨
 */
export function clearTokens(): void {
  _accessToken = null
  localStorage.removeItem('refresh_token')
}

// ─── §11.1 核心請求函式（Request Interceptor 模式）─────────────

/**
 * 統一的 HTTP 請求函式，所有 API 呼叫都經過這裡。
 *
 * 內建功能：
 * 1. 自動附帶 Authorization header（§11.1 請求攔截）
 * 2. 自動附帶 Cache-Control: no-store（§11.3 防止敏感資料快取）
 * 3. 401 時自動嘗試 Refresh Token 續期（§11.2 回應攔截）
 * 4. 統一錯誤格式化（§14.1 錯誤處理）
 *
 * @param method   HTTP 方法 (GET, POST, PUT, DELETE)
 * @param path     API 路徑，例如 '/customers'
 * @param body     請求本體（JSON 物件或 FormData）
 * @param headers  額外的 HTTP 標頭
 */
/**
 * 全域日期正規化：POST / PUT payload 裡的 `YYYY-MM-DD` 或 `YYYY-MM-DDTHH:mm(:ss?)`
 * 會被後端 GORM `time.Time` 拒絕（需要 RFC3339 含時區）。前端所有 list 頁面都用
 * `<input type=date>` / `<input type=datetime-local>`，原生值就是這個格式；
 * 在這裡統一補 `T00:00:00Z` / `Z`，避免每個頁面 / store 都要各自處理。
 *
 * 規則：
 *   - 非字串、已含時區（Z / ±HH:MM）都不動
 *   - `YYYY-MM-DD`                    → `YYYY-MM-DDT00:00:00Z`
 *   - `YYYY-MM-DDTHH:mm`              → `YYYY-MM-DDTHH:mm:00Z`
 *   - `YYYY-MM-DDTHH:mm:ss`           → `YYYY-MM-DDTHH:mm:ssZ`
 *   - 只會修改**看起來是日期**的字串；"2026-foo" 之類不會誤觸
 *
 * 注意：此 mutation 只針對 JSON body；FormData / binary 不受影響。
 */
function normalizeDatesDeep(obj: unknown): unknown {
  if (obj == null) return obj
  if (typeof obj === 'string') {
    if (/T.*(Z|[+-]\d{2}:?\d{2})$/.test(obj)) return obj
    if (/^\d{4}-\d{2}-\d{2}$/.test(obj)) return obj + 'T00:00:00Z'
    const m = obj.match(/^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2})(:\d{2})?$/)
    if (m) return m[1] + (m[2] || ':00') + 'Z'
    return obj
  }
  if (Array.isArray(obj)) return obj.map(normalizeDatesDeep)
  if (typeof obj === 'object') {
    const out: Record<string, unknown> = {}
    for (const [k, v] of Object.entries(obj as Record<string, unknown>)) {
      out[k] = normalizeDatesDeep(v)
    }
    return out
  }
  return obj
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  headers?: Record<string, string>,
): Promise<RawResponse<T>> {
  // §11.1：組裝請求標頭
  const hdrs: Record<string, string> = {
    'Cache-Control': 'no-store',  // §11.3：防止瀏覽器快取敏感 API 回應
    ...headers,
  }

  // FormData 由瀏覽器自動設定 Content-Type（含 boundary），不可手動覆寫
  if (!hdrs['Content-Type'] && !(body instanceof FormData)) {
    hdrs['Content-Type'] = 'application/json'
  }

  // §11.1：自動附帶 Bearer Token
  const token = getAccessToken()
  if (token) hdrs['Authorization'] = `Bearer ${token}`

  const opts: RequestInit = { method, headers: hdrs }
  if (body) {
    // 全域日期正規化：僅對 JSON body；FormData 跳過
    const normalized = body instanceof FormData ? body : normalizeDatesDeep(body)
    opts.body = normalized instanceof FormData ? normalized : JSON.stringify(normalized)
  }

  const res = await fetch(`${API_BASE}${path}`, opts)

  // §11.2：401 回應攔截 — 嘗試用 Refresh Token 靜默續期
  if (res.status === 401) {
    const refreshed = await tryRefresh()
    if (refreshed) return request(method, path, body, headers)
    // 續期失敗 → 清除 Token → 導向登入頁
    clearTokens()
    window.location.href = '/login'
    throw new Error('Session expired')
  }

  // 二進位回應（附件下載）直接回傳 Response 物件
  const ct = res.headers.get('Content-Type') || ''
  if (ct.includes('application/octet-stream') || res.headers.get('Content-Disposition')) {
    return { success: true, data: res as unknown as T }
  }

  // §14.1：統一解析 JSON 並檢查 success 欄位
  const json: RawResponse<T> = await res.json()
  if (!json.success) {
    throw new Error(json.error?.message || `API error ${res.status}`)
  }
  return json
}

/**
 * 嘗試用 Refresh Token 取得新的 Access Token。
 *
 * §5.2：Refresh Token 從 localStorage 讀取；
 *       新的 Access Token 只存記憶體變數，不進 localStorage。
 *
 * 說明：
 * 這個函式會在收到 401 時自動被呼叫，使用者不會察覺 Token 已過期。
 * 如果 Refresh Token 也過期了，就會被導向登入頁重新登入。
 *
 * ─── 為什麼要「靜默失敗」（catch 吞掉錯誤）？─────────────────────
 * 給新進成員的背景：tryRefresh 的任務單純 — 「試著換 Token，成功回 true、
 * 失敗回 false」。如果在這裡 throw，會讓原本呼叫 request() 的那行程式碼
 * 收到非預期的例外（使用者正在做的動作會整個崩掉），反而比回 false 糟。
 * 失敗後由呼叫端（request）的 else 分支處理：清 Token → 導向 /login。
 */
async function tryRefresh(): Promise<boolean> {
  const refreshToken = localStorage.getItem('refresh_token')
  if (!refreshToken) return false
  try {
    const res = await fetch(`${API_BASE}/auth/refresh`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })
    const json = await res.json()
    if (json.success && json.data?.access_token) {
      // §5.2：新 Token 只存記憶體
      _accessToken = json.data.access_token
      return true
    }
  } catch {
    // 靜默失敗：tryRefresh 不應讓呼叫端崩潰
  }
  return false
}

// ─── Query String 建構器 ─────────────────────────────────────

/**
 * 將 ApiListParams 轉成 URL query string。
 *
 * 說明：
 * Go API 的 query string 規則（欄位名稱一律 snake_case）：
 *   精確比對：?field_name=value
 *   模糊搜尋：?field_name.ilike=keyword（SQL 的 ILIKE '%keyword%'）
 *   範圍過濾：?field_name.gte=value（大於等於）、?field_name.lte=value（小於等於）
 *   排序：    ?order=field_name.asc 或 ?order=field_name.desc
 *   分頁：    ?page=1&page_size=20（後端最大 100）
 *   通用搜尋：?q=keyword（後端會在預設的多個欄位做 OR ILIKE）
 */
function buildQuery(params: ApiListParams): string {
  const qs = new URLSearchParams()
  if (params.page) qs.set('page', String(params.page))
  if (params.pageSize) qs.set('page_size', String(params.pageSize))
  if (params.order) qs.set('order', params.order)
  if (params.q) qs.set('q', params.q)

  if (params.filters) {
    for (const [k, v] of Object.entries(params.filters)) {
      if (v !== undefined && v !== '') qs.set(k, v)
    }
  }
  if (params.ilikeFilters) {
    for (const [k, v] of Object.entries(params.ilikeFilters)) {
      if (v) qs.set(`${k}.ilike`, v)
    }
  }
  if (params.rangeFilters) {
    for (const [k, range] of Object.entries(params.rangeFilters)) {
      if (range.gte) qs.set(`${k}.gte`, range.gte)
      if (range.lte) qs.set(`${k}.lte`, range.lte)
    }
  }

  const str = qs.toString()
  return str ? `?${str}` : ''
}

// ─── §11.1 Public API（對外公開的方法）─────────────────────────

export const api = {
  /**
   * GET 列表查詢（含分頁、篩選、搜尋）。
   *
   * @example
   * // 查詢客戶列表，關鍵字搜尋 "王"，按建立日期降冪
   * const result = await api.list<Customer>('/customers', {
   *   page: 1,
   *   pageSize: 20,
   *   q: '王',
   *   order: 'create_date.desc',
   * })
   * // result.data = Customer[]
   * // result.total = 總筆數（用於分頁元件）
   */
  async list<T = Record<string, unknown>>(
    endpoint: string,
    params: ApiListParams = {},
  ): Promise<ApiListResult<T>> {
    const qs = buildQuery(params)
    const res = await request<T[]>('GET', `${endpoint}${qs}`)
    return {
      data: res.data ?? [],
      total: res.meta?.total ?? 0,
      page: res.meta?.page ?? params.page ?? 1,
      pageSize: res.meta?.page_size ?? params.pageSize ?? 20,
    }
  },

  /** GET 單筆資料 */
  async get<T = Record<string, unknown>>(
    endpoint: string,
    id: string | number | null,
  ): Promise<T> {
    const res = await request<T>('GET', `${endpoint}/${id}`)
    return res.data
  },

  /** POST 新增一筆資料 */
  async create<T = Record<string, unknown>>(
    endpoint: string,
    payload: unknown,
  ): Promise<T> {
    const res = await request<T>('POST', endpoint, payload)
    return res.data
  },

  /** PUT 更新一筆資料 */
  async update<T = Record<string, unknown>>(
    endpoint: string,
    id: string | number | null,
    payload: unknown,
  ): Promise<T> {
    const res = await request<T>('PUT', `${endpoint}/${id}`, payload)
    return res.data
  },

  /** DELETE 刪除一筆資料 */
  async remove(endpoint: string, id: string | number | null): Promise<void> {
    await request('DELETE', `${endpoint}/${id}`)
  },

  /**
   * 上傳檔案（multipart/form-data）。
   *
   * §11.4：檔案上傳驗證由後端處理（大小限制 10MB、MIME type 檢查）。
   * 前端不可信任 file.type，因為使用者可以竄改。
   *
   * ─── 前端驗證的定位（供新進成員參考）─────────────────────────
   * §11.2 要求前後端「雙重驗證」。
   *   • 前端（FileUpload.vue）：做 UX 級別檢查，例如副檔名不對就即時顯示紅字，
   *     避免使用者上傳明顯不合法的檔案後才被拒、多繞一趟。
   *   • 後端：做「最終可信」檢查，實際讀 magic bytes 驗證真實 MIME。
   *     因為使用者可以改 file.type、甚至直接 curl 繞過前端。
   * 所以：前端驗證**永遠不是安全邊界**，只是 UX 優化。
   */
  async upload<T = Record<string, unknown>>(
    endpoint: string,
    file: File,
  ): Promise<T> {
    const formData = new FormData()
    formData.append('file', file)
    const res = await request<T>('POST', endpoint, formData)
    return res.data
  },

  /** 下載檔案（回傳 Response 供前端串流處理） */
  async download(endpoint: string): Promise<Response> {
    const token = getAccessToken()
    const hdrs: Record<string, string> = {
      'Cache-Control': 'no-store',
    }
    if (token) hdrs['Authorization'] = `Bearer ${token}`

    const res = await fetch(`${API_BASE}${endpoint}`, { headers: hdrs })
    if (!res.ok) throw new Error(`Download failed: ${res.status}`)
    return res
  },

  /**
   * 上傳 multipart 後下載回傳的檔案（供 §M2-1.2 值機員日報統計表使用）。
   * 不透過 request() 是因為需要保留 binary Response 而非 JSON decode。
   */
  async downloadMultipart(endpoint: string, formData: FormData): Promise<Response> {
    const token = getAccessToken()
    const hdrs: Record<string, string> = {
      'Cache-Control': 'no-store',
    }
    if (token) hdrs['Authorization'] = `Bearer ${token}`

    const res = await fetch(`${API_BASE}${endpoint}`, {
      method: 'POST',
      headers: hdrs, // 不手動設 Content-Type，讓 browser 加 boundary
      body: formData,
    })
    if (!res.ok) {
      const text = await res.text().catch(() => '')
      throw new Error(text || `Upload failed: ${res.status}`)
    }
    return res
  },

  /** 底層 request，供特殊用途（例如 PUT /qc-cases/:id/customer） */
  request,
}

// ─── §10.1 Auth API（認證相關）─────────────────────────────────

/**
 * 對應後端 dto.UserInfo
 */
export interface AuthApiUser {
  user_id: string
  email: string
  display_name?: string
  roles: string[]
  permissions: string[]
}

/**
 * 對應後端 dto.LoginResponse
 */
export interface AuthApiLoginResult {
  access_token: string
  refresh_token: string
  user: AuthApiUser
  change_password_required: boolean
  password_age_days: number
}

/**
 * 對應後端 dto.LoginOTPRequiredResponse — 2FA 啟用時 /auth/login 的回應 shape。
 * SPEC §12.5.3：第一階段密碼驗證 OK 後，後端寄 OTP 信並回此結構供前端跳轉。
 */
export interface AuthApiOTPRequiredResult {
  stage: 'otp_required'
  pre_auth_token: string
  masked_email: string
  expires_in: number   // OTP TTL 秒數（預設 300）
  resend_after: number // 重發冷卻秒數（預設 60）
}

/** /auth/login 的 union 回應 — 用 stage 欄位判別。 */
export type AuthApiLoginUnion = AuthApiLoginResult | AuthApiOTPRequiredResult

/** Type guard：是否進入了 2FA 第二階段。 */
export function isOTPRequired(r: AuthApiLoginUnion): r is AuthApiOTPRequiredResult {
  return (r as AuthApiOTPRequiredResult).stage === 'otp_required'
}

/**
 * 對應後端 dto.OTPResendResponse
 */
export interface AuthApiResendResult {
  resend_after: number
  expires_in: number
}

export const authApi = {
  /**
   * 登入 — 取得 Access Token / Refresh Token + UserInfo，或進入 2FA 第二階段。
   *
   * 兩種可能的回應 shape：
   *   1. 立即登入成功（TwoFAEnabled=false）：回 AuthApiLoginResult，
   *      本函式會自動 setTokens。
   *   2. 需 OTP 驗證（TwoFAEnabled=true，SPEC §12.5）：回 AuthApiOTPRequiredResult，
   *      由 caller（authStore.login）依 stage 判別並導向 /auth/verify-otp。
   *
   * §5.2：Access Token 存記憶體、Refresh Token 存 localStorage（僅 case 1）。
   * §M8-6：若 change_password_required=true，前端應導向 /change-password。
   */
  async login(email: string, password: string): Promise<AuthApiLoginUnion> {
    const res = await request<AuthApiLoginUnion>('POST', '/auth/login', { email, password })
    // case 1：完整 login response → setTokens
    if (!isOTPRequired(res.data)) {
      setTokens(res.data.access_token, res.data.refresh_token)
    }
    // case 2：OTP 必填 → 由 caller 拿 pre_auth_token 走 /auth/otp/verify 流程
    return res.data
  },

  /**
   * 登出 — 通知後端作廢 Token，然後清除前端所有 Token。
   * §5.2：確保記憶體和 localStorage 都清乾淨。
   */
  async logout() {
    try {
      await request('DELETE', '/auth/logout')
    } finally {
      clearTokens()
    }
  },

  /**
   * 檢查是否已登入。
   *
   * 說明：
   * 這裡檢查的是記憶體中的 Access Token。
   * 頁面重整後 Access Token 會消失，initAuth() 會用 Refresh Token 重新取得。
   */
  isAuthenticated(): boolean {
    return !!getAccessToken()
  },
}

// ─── §12.5 OTP API（2FA 第二階段相關）─────────────────────────────

/**
 * OTP 錯誤 — 沿用既有 Error 但帶上後端 error code 與 HTTP status，
 * UI 可以用 `instanceof OtpError` 判斷後顯示對應訊息（例如剩餘嘗試次數）。
 */
export class OtpError extends Error {
  constructor(
    message: string,
    public readonly code: string,    // invalid_code / preauth_expired / too_many_attempts / cooldown
    public readonly status: number,  // HTTP status
  ) {
    super(message)
    this.name = 'OtpError'
  }
}

/**
 * 共用：拿後端統一回應的錯誤碼，若 success=false 就 throw OtpError。
 * 不能走 request() 因為它對 401 / 5xx 都會 throw 一般 Error 並丟掉 status 細節。
 */
async function postOTP<T>(path: string, body: unknown): Promise<T> {
  const token = getAccessToken()
  const hdrs: Record<string, string> = {
    'Cache-Control': 'no-store',
    'Content-Type': 'application/json',
  }
  if (token) hdrs['Authorization'] = `Bearer ${token}`

  const res = await fetch(`${API_BASE}${path}`, {
    method: 'POST',
    headers: hdrs,
    body: JSON.stringify(body),
  })
  // 204 No Content（cancel 用）— 沒 body 直接成功
  if (res.status === 204) {
    return undefined as unknown as T
  }
  const json = (await res.json().catch(() => ({}))) as RawResponse<T>
  if (!json.success) {
    const msg = json.error?.message || `OTP error ${res.status}`
    throw new OtpError(msg, msg, res.status)
  }
  return json.data
}

export const otpApi = {
  /**
   * 驗證 6 碼 OTP。
   * 成功 → 後端回 LoginResult；本函式自動 setTokens 並回傳結果，行為與 authApi.login case 1 對齊。
   * 失敗 → throw OtpError（含 code: invalid_code / preauth_expired / too_many_attempts）。
   */
  async verify(preAuthToken: string, code: string): Promise<AuthApiLoginResult> {
    const data = await postOTP<AuthApiLoginResult>('/auth/otp/verify', {
      pre_auth_token: preAuthToken,
      code,
    })
    setTokens(data.access_token, data.refresh_token)
    return data
  },

  /**
   * 重發 OTP — 同一 pre_auth_token / magic_token 保留，OTP 碼換新。
   */
  async resend(preAuthToken: string): Promise<AuthApiResendResult> {
    return postOTP<AuthApiResendResult>('/auth/otp/resend', { pre_auth_token: preAuthToken })
  },

  /**
   * 取消整個 OTP 流程（廢 preauth）。
   * 後端 idempotent：找不到 preauth 也回 204，所以失敗也視為成功。
   */
  async cancel(preAuthToken: string): Promise<void> {
    await postOTP<void>('/auth/otp/cancel', { pre_auth_token: preAuthToken })
  },

  /**
   * Magic Link callback：前端 /auth/magic-callback 落地後呼叫，
   * 後端從 HttpOnly cookie 解出已 stash 的 LoginResponse 並清 cookie。
   * 成功 → setTokens 並回傳；失敗（401）→ throw OtpError。
   *
   * 注意：必須帶 credentials:'include' 才能讓 browser 把 cookie 送上來。
   */
  async consumeMagicCallback(): Promise<AuthApiLoginResult> {
    const res = await fetch(`${API_BASE}/auth/magic-callback/consume`, {
      method: 'GET',
      credentials: 'include',
      headers: { 'Cache-Control': 'no-store' },
    })
    const json = (await res.json().catch(() => ({}))) as RawResponse<AuthApiLoginResult>
    if (!json.success) {
      throw new OtpError(json.error?.message || 'magic callback failed', 'magic_failed', res.status)
    }
    setTokens(json.data.access_token, json.data.refresh_token)
    return json.data
  },
}
