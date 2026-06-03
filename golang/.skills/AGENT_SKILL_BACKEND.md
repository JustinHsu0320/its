# Golang 後端開發 Agent Skill

> **版本**：1.0.0  
> **最後更新**：2026-02-24  
> **適用範圍**：企業級 Golang 後端服務開發

---

## 目錄

1. [專案結構規範](#1-專案結構規範)
2. [程式碼撰寫規範](#2-程式碼撰寫規範)
3. [資安規範總覽](#3-資安規範總覽)
4. [弱點掃描項目](#4-弱點掃描項目)
5. [OWASP Top 10 防護](#5-owasp-top-10-防護)
6. [認證與授權規範](#6-認證與授權規範)
7. [加密與金鑰管理](#7-加密與金鑰管理)
8. [API 安全規範](#8-api-安全規範)
9. [資料庫安全規範](#9-資料庫安全規範)
10. [日誌與稽核規範](#10-日誌與稽核規範)
11. [容器化與部署安全](#11-容器化與部署安全)
12. [依賴管理與供應鏈安全](#12-依賴管理與供應鏈安全)
13. [效能與可靠性規範](#13-效能與可靠性規範)
14. [測試規範](#14-測試規範)
15. [CI/CD 安全管線](#15-cicd-安全管線)
16. [合規性檢查清單](#16-合規性檢查清單)

---

## 1. 專案結構規範

### 1.1 標準目錄結構（Standard Go Project Layout）

```
project-root/
├── cmd/                    # 主要應用程式進入點
│   ├── api/                # API 服務
│   │   └── main.go
│   └── worker/             # 背景工作服務
│       └── main.go
├── internal/               # 私有應用程式碼（不可被外部引用）
│   ├── handler/            # HTTP 處理器
│   ├── middleware/         # 中介層
│   ├── service/            # 商業邏輯層
│   ├── repository/         # 資料存取層
│   ├── model/              # 資料模型
│   ├── dto/                # 資料傳輸物件
│   └── config/             # 設定管理
├── pkg/                    # 可被外部引用的套件
│   ├── logger/             # 日誌套件
│   ├── crypto/             # 加密工具
│   ├── validator/          # 驗證工具
│   └── httpclient/         # HTTP 客戶端
├── migrations/             # 資料庫遷移腳本
├── docs/                   # 文件（Swagger/OpenAPI）
├── scripts/                # 建置與部署腳本
├── deployments/            # 部署設定（Docker, K8s）
├── configs/                # 設定檔範本
├── test/                   # 整合測試與端對端測試
├── go.mod
├── go.sum
├── Makefile
├── Dockerfile
└── README.md
```

### 1.2 命名規範

| 項目 | 規範 | 範例 |
|------|------|------|
| 套件名稱 | 全小寫，單一單字 | `handler`, `service`, `repository` |
| 檔案名稱 | snake_case | `user_handler.go`, `order_service.go` |
| 結構體 | PascalCase | `UserService`, `OrderRepository` |
| 介面 | PascalCase + er 後綴 | `Reader`, `UserFinder`, `TokenValidator` |
| 常數 | PascalCase 或全大寫底線 | `MaxRetryCount`, `DEFAULT_TIMEOUT` |
| 變數/函式 | camelCase (私有) / PascalCase (公開) | `getUserByID`, `NewUserService` |
| 錯誤變數 | Err 前綴 | `ErrNotFound`, `ErrUnauthorized` |

---

## 2. 程式碼撰寫規範

### 2.1 Error Handling

```go
// ✅ 正確：明確處理每個錯誤
result, err := doSomething()
if err != nil {
    return fmt.Errorf("doSomething failed: %w", err)
}

// ✅ 正確：自訂錯誤類型
type AppError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Err     error  `json:"-"`
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Err }

// ❌ 禁止：忽略錯誤
result, _ := doSomething()
```

### 2.2 Context 使用規範

```go
// ✅ 所有 I/O 操作必須傳遞 context
func (s *UserService) GetUser(ctx context.Context, id string) (*User, error) {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    return s.repo.FindByID(ctx, id)
}

// ❌ 禁止：使用 context.Background() 於業務邏輯
func (s *UserService) GetUser(id string) (*User, error) {
    return s.repo.FindByID(context.Background(), id)
}
```

### 2.3 Goroutine 安全規範

```go
// ✅ 正確：使用 errgroup 管理 goroutine
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error {
    return task1(ctx)
})
g.Go(func() error {
    return task2(ctx)
})
if err := g.Wait(); err != nil {
    return err
}

// ✅ 正確：確保 goroutine 可被取消
func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        case job := <-jobChan:
            process(job)
        }
    }
}
```

### 2.4 Defer 與資源釋放

```go
// ✅ 正確：確保資源釋放
resp, err := http.Get(url)
if err != nil {
    return err
}
defer resp.Body.Close()

// ✅ 正確：資料庫交易
tx, err := db.BeginTx(ctx, nil)
if err != nil {
    return err
}
defer func() {
    if err != nil {
        tx.Rollback()
    }
}()
```

---

## 3. 資安規範總覽

### 3.1 安全開發生命週期（SDL）檢查項目

| 階段 | 檢查項目 | 說明 |
|------|---------|------|
| 設計 | 威脅建模 (Threat Modeling) | 識別攻擊面與威脅向量 |
| 設計 | 最小權限原則 | 每個元件只擁有必要權限 |
| 開發 | 靜態分析 (SAST) | 原始碼弱點掃描 |
| 開發 | 密碼學審查 | 確認加密演算法與金鑰管理 |
| 測試 | 動態分析 (DAST) | 執行期弱點掃描 |
| 測試 | 滲透測試 | 模擬攻擊測試 |
| 部署 | 組態安全審查 | 生產環境安全組態 |
| 維運 | 持續監控 | 即時安全事件偵測 |

### 3.2 安全編碼原則

- **輸入驗證**：所有外部輸入必須經過驗證與清理
- **輸出編碼**：依據輸出目標進行適當編碼
- **最小權限**：程式只應擁有完成任務所需的最少權限
- **縱深防禦**：多層安全防護機制
- **安全預設值**：預設組態應為最安全的選項
- **失敗安全**：錯誤發生時應回到安全狀態

---

## 4. 弱點掃描項目

### 4.1 靜態應用安全測試（SAST）

#### 工具清單

| 工具 | 用途 | 執行方式 |
|------|------|---------|
| `gosec` | Go 原始碼安全分析 | `gosec ./...` |
| `staticcheck` | 靜態分析與程式碼品質 | `staticcheck ./...` |
| `golangci-lint` | 綜合 linter（含安全規則） | `golangci-lint run` |
| `govulncheck` | Go 官方弱點檢查 | `govulncheck ./...` |
| `semgrep` | 自訂安全規則掃描 | `semgrep --config=auto .` |
| `CodeQL` | GitHub 進階安全分析 | GitHub Actions 整合 |

#### gosec 掃描規則

| 規則 ID | 說明 | 嚴重性 |
|---------|------|--------|
| G101 | 硬編碼憑證 | 高 |
| G102 | 綁定所有網路介面 | 中 |
| G103 | 使用 unsafe 套件 | 高 |
| G104 | 未檢查的錯誤 | 中 |
| G106 | SSH 未驗證主機金鑰 | 高 |
| G107 | URL 由使用者輸入提供 | 中 |
| G108 | pprof 自動暴露 | 高 |
| G109 | 整數溢位轉換 | 中 |
| G110 | 解壓縮炸彈 | 高 |
| G201 | SQL 字串格式化 | 高 |
| G202 | SQL 字串拼接 | 高 |
| G203 | HTML 模板未跳脫 | 中 |
| G204 | 指令注入 | 高 |
| G301 | 目錄權限過大 | 中 |
| G302 | 檔案權限過大 | 中 |
| G303 | 不安全的臨時檔案建立 | 中 |
| G304 | 路徑遍歷 | 高 |
| G305 | Zip Slip 弱點 | 高 |
| G306 | 寫檔權限過大 | 中 |
| G307 | defer 中關閉檔案未檢查錯誤 | 低 |
| G401 | 使用弱雜湊 (MD5/SHA1) | 中 |
| G402 | TLS 不安全設定 | 高 |
| G403 | RSA 金鑰長度不足 | 高 |
| G404 | 使用不安全亂數產生器 | 中 |
| G501 | 已匯入黑名單套件 | 中 |
| G601 | 隱式記憶體別名 | 中 |

#### golangci-lint 安全相關設定

```yaml
# .golangci.yml
linters:
  enable:
    - gosec
    - govet
    - staticcheck
    - errcheck
    - ineffassign
    - unused
    - bodyclose
    - noctx
    - sqlclosecheck
    - rowserrcheck
    - exhaustive
    - gocritic
    - revive
    - misspell

linters-settings:
  gosec:
    severity: medium
    confidence: medium
    excludes:
      - G104  # 視專案需求調整
  govet:
    check-shadowing: true
  errcheck:
    check-type-assertions: true
    check-blank: true

issues:
  max-issues-per-linter: 0
  max-same-issues: 0
```

### 4.2 動態應用安全測試（DAST）

| 工具 | 用途 |
|------|------|
| OWASP ZAP | Web 應用弱點掃描 |
| Burp Suite | 進階滲透測試 |
| Nuclei | 模板式弱點掃描 |
| Nikto | Web 伺服器掃描 |

### 4.3 軟體組成分析（SCA）

| 工具 | 用途 | 執行方式 |
|------|------|---------|
| `govulncheck` | 官方 Go 弱點資料庫 | `govulncheck ./...` |
| `nancy` | 依賴弱點檢查 | `go list -json -deps ./... \| nancy sleuth` |
| `trivy` | 全面性弱點掃描 | `trivy fs .` |
| `snyk` | 商業級弱點掃描 | `snyk test` |
| Dependabot | GitHub 自動依賴更新 | GitHub 整合 |

### 4.4 容器映像檔掃描

| 工具 | 用途 | 執行方式 |
|------|------|---------|
| `trivy` | 容器弱點掃描 | `trivy image <image>` |
| `grype` | 容器弱點掃描 | `grype <image>` |
| `docker scout` | Docker 官方掃描 | `docker scout cves <image>` |
| `hadolint` | Dockerfile 最佳實務 | `hadolint Dockerfile` |

### 4.5 密碼與機敏資訊掃描

| 工具 | 用途 | 執行方式 |
|------|------|---------|
| `gitleaks` | Git 歷史紀錄密碼偵測 | `gitleaks detect --source .` |
| `trufflehog` | 高熵字串偵測 | `trufflehog filesystem .` |
| `detect-secrets` | 機敏資訊偵測 | `detect-secrets scan` |

---

## 5. OWASP Top 10 防護

### A01:2021 – 存取控制失效 (Broken Access Control)

```go
// ✅ 基於角色的存取控制 (RBAC) 中介層
func RBACMiddleware(requiredRole string) gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, exists := c.Get("claims")
        if !exists {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "未授權"})
            return
        }
        userClaims := claims.(*TokenClaims)
        if !hasRole(userClaims.Roles, requiredRole) {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "權限不足"})
            return
        }
        c.Next()
    }
}

// ✅ 資源所有權驗證
func (h *Handler) GetOrder(c *gin.Context) {
    userID := c.GetString("userID")
    orderID := c.Param("id")
    order, err := h.service.GetOrder(c.Request.Context(), orderID)
    if err != nil {
        handleError(c, err)
        return
    }
    // 確認資源所有權
    if order.UserID != userID {
        c.JSON(http.StatusForbidden, gin.H{"error": "無權存取此資源"})
        return
    }
    c.JSON(http.StatusOK, order)
}
```

### A02:2021 – 加密機制失效 (Cryptographic Failures)

```go
// ✅ 使用強加密演算法
import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

// ✅ 安全的亂數產生
import "crypto/rand"

func GenerateToken(length int) (string, error) {
    bytes := make([]byte, length)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(bytes), nil
}

// ❌ 禁止使用
import "math/rand"  // 不可用於安全相關場景
import "crypto/md5" // 已不安全
import "crypto/sha1" // 已不安全
```

### A03:2021 – 注入攻擊 (Injection)

```go
// ✅ SQL 參數化查詢
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
    var user User
    err := r.db.QueryRowContext(ctx,
        "SELECT id, email, name FROM users WHERE email = $1", email,
    ).Scan(&user.ID, &user.Email, &user.Name)
    return &user, err
}

// ❌ 禁止：SQL 字串拼接
query := "SELECT * FROM users WHERE email = '" + email + "'"

// ✅ OS 指令安全執行
func SafeExec(ctx context.Context, name string, args ...string) ([]byte, error) {
    // 白名單驗證
    allowedCommands := map[string]bool{"ls": true, "date": true}
    if !allowedCommands[name] {
        return nil, fmt.Errorf("command not allowed: %s", name)
    }
    cmd := exec.CommandContext(ctx, name, args...)
    return cmd.Output()
}
```

### A04:2021 – 不安全設計 (Insecure Design)

```go
// ✅ 輸入驗證結構體
type CreateUserRequest struct {
    Email    string `json:"email" binding:"required,email,max=255"`
    Name     string `json:"name" binding:"required,min=2,max=100,alphaunicode"`
    Password string `json:"password" binding:"required,min=12,max=128"`
    Role     string `json:"role" binding:"required,oneof=user admin editor"`
}

// ✅ 速率限制
func RateLimitMiddleware(rps int) gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Limit(rps), rps*2)
    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.AbortWithStatusJSON(http.StatusTooManyRequests,
                gin.H{"error": "請求過於頻繁，請稍後再試"})
            return
        }
        c.Next()
    }
}
```

### A05:2021 – 安全設定錯誤 (Security Misconfiguration)

```go
// ✅ 安全標頭中介層
func SecurityHeadersMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("X-Content-Type-Options", "nosniff")
        c.Header("X-Frame-Options", "DENY")
        c.Header("X-XSS-Protection", "1; mode=block")
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        c.Header("Content-Security-Policy", "default-src 'self'")
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
        c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
        c.Next()
    }
}

// ✅ 生產環境禁用除錯模式
func setupRouter() *gin.Engine {
    gin.SetMode(gin.ReleaseMode)
    r := gin.New()
    r.Use(gin.Recovery())
    return r
}
```

### A06:2021 – 易受攻擊和過時的元件

```go
// ✅ 定期執行弱點檢查
// go install golang.org/x/vuln/cmd/govulncheck@latest
// govulncheck ./...

// ✅ go.mod 中鎖定版本
require (
    github.com/gin-gonic/gin v1.9.1
    golang.org/x/crypto v0.18.0
)
```

### A07:2021 – 認證與辨識失敗

```go
// ✅ 帳戶鎖定機制
type LoginAttemptTracker struct {
    mu       sync.RWMutex
    attempts map[string]*AttemptInfo
}

type AttemptInfo struct {
    Count     int
    LockedAt  time.Time
    LastTry   time.Time
}

func (t *LoginAttemptTracker) CheckAndRecord(userID string) error {
    t.mu.Lock()
    defer t.mu.Unlock()
    info := t.attempts[userID]
    if info != nil && info.Count >= 5 {
        if time.Since(info.LockedAt) < 30*time.Minute {
            return ErrAccountLocked
        }
        info.Count = 0 // 解鎖
    }
    if info == nil {
        info = &AttemptInfo{}
        t.attempts[userID] = info
    }
    info.Count++
    info.LastTry = time.Now()
    if info.Count >= 5 {
        info.LockedAt = time.Now()
        return ErrAccountLocked
    }
    return nil
}
```

### A08:2021 – 軟體和資料完整性失敗

```go
// ✅ 反序列化安全
func SafeUnmarshal(data []byte, maxSize int64, v interface{}) error {
    if int64(len(data)) > maxSize {
        return fmt.Errorf("payload size %d exceeds maximum %d", len(data), maxSize)
    }
    decoder := json.NewDecoder(bytes.NewReader(data))
    decoder.DisallowUnknownFields()
    return decoder.Decode(v)
}
```

### A09:2021 – 安全日誌與監控失敗

```go
// ✅ 結構化安全日誌
func AuditLog(ctx context.Context, event AuditEvent) {
    logger.Info("audit_event",
        zap.String("event_type", event.Type),
        zap.String("user_id", event.UserID),
        zap.String("ip_address", event.IP),
        zap.String("resource", event.Resource),
        zap.String("action", event.Action),
        zap.String("result", event.Result),
        zap.String("request_id", middleware.GetRequestID(ctx)),
        zap.Time("timestamp", time.Now().UTC()),
    )
}
```

### A10:2021 – 伺服器端請求偽造 (SSRF)

```go
// ✅ SSRF 防護
func SafeHTTPClient() *http.Client {
    transport := &http.Transport{
        DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
            host, _, err := net.SplitHostPort(addr)
            if err != nil {
                return nil, err
            }
            ip := net.ParseIP(host)
            if ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()) {
                return nil, fmt.Errorf("access to internal network is forbidden: %s", addr)
            }
            return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, addr)
        },
    }
    return &http.Client{Transport: transport, Timeout: 30 * time.Second}
}
```

---

## 6. 認證與授權規範

### 6.1 JWT 安全實作

```go
type TokenClaims struct {
    UserID string   `json:"uid"`
    Roles  []string `json:"roles"`
    jwt.RegisteredClaims
}

func GenerateAccessToken(user *User, secret []byte) (string, error) {
    claims := TokenClaims{
        UserID: user.ID,
        Roles:  user.Roles,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    "your-service-name",
            Subject:   user.ID,
            Audience:  jwt.ClaimStrings{"your-api"},
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            ID:        uuid.New().String(), // 防止 Token Replay
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secret)
}
```

### 6.2 JWT 安全要求

| 項目 | 要求 |
|------|------|
| 簽章演算法 | HS256/RS256，禁止 `none` |
| Access Token 有效期 | ≤ 15 分鐘 |
| Refresh Token 有效期 | ≤ 7 天，使用後即失效 |
| Token 儲存 | HttpOnly + Secure + SameSite Cookie |
| 黑名單機制 | 登出時將 Token JTI 加入黑名單 |

### 6.3 OAuth 2.0 整合

```go
// ✅ PKCE 驗證（Authorization Code Flow）
func GenerateCodeVerifier() (string, string, error) {
    verifier := make([]byte, 32)
    if _, err := rand.Read(verifier); err != nil {
        return "", "", err
    }
    codeVerifier := base64.RawURLEncoding.EncodeToString(verifier)
    h := sha256.Sum256([]byte(codeVerifier))
    codeChallenge := base64.RawURLEncoding.EncodeToString(h[:])
    return codeVerifier, codeChallenge, nil
}
```

---

## 7. 加密與金鑰管理

### 7.1 加密演算法選用

| 用途 | 推薦演算法 | 禁止使用 |
|------|-----------|---------|
| 對稱加密 | AES-256-GCM | DES, 3DES, RC4, Blowfish |
| 非對稱加密 | RSA-2048+, ECDSA P-256+ | RSA-1024 |
| 雜湊 | SHA-256, SHA-512, SHA-3 | MD5, SHA-1 |
| 密碼雜湊 | bcrypt (cost ≥ 12), Argon2id | MD5, SHA-1, plain text |
| HMAC | HMAC-SHA256 | HMAC-MD5 |
| TLS | TLS 1.2+（建議 TLS 1.3） | SSL, TLS 1.0, TLS 1.1 |

### 7.2 金鑰管理

```go
// ✅ 從環境變數讀取機敏設定
type Config struct {
    DBPassword    string `env:"DB_PASSWORD,required"`
    JWTSecret     string `env:"JWT_SECRET,required"`
    EncryptionKey string `env:"ENCRYPTION_KEY,required"`
}

// ❌ 禁止硬編碼
const jwtSecret = "my-secret-key" // G101 弱點
```

### 7.3 TLS 設定

```go
// ✅ 安全 TLS 設定
tlsConfig := &tls.Config{
    MinVersion:               tls.VersionTLS12,
    PreferServerCipherSuites: true,
    CipherSuites: []uint16{
        tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
        tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
        tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
    },
}
```

---

## 8. API 安全規範

### 8.1 請求限制

```go
// ✅ 請求大小限制
r.Use(func(c *gin.Context) {
    c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20) // 10MB
    c.Next()
})

// ✅ 請求超時
srv := &http.Server{
    Addr:         ":8080",
    Handler:      router,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
}
```

### 8.2 CORS 設定

```go
// ✅ 嚴格 CORS 設定
corsConfig := cors.Config{
    AllowOrigins:     []string{"https://your-domain.com"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Authorization", "Content-Type", "X-Request-ID"},
    ExposeHeaders:    []string{"X-Request-ID"},
    AllowCredentials: true,
    MaxAge:           12 * time.Hour,
}

// ❌ 禁止：允許所有來源
AllowOrigins: []string{"*"}
```

### 8.3 API 版本控制

```go
v1 := r.Group("/api/v1")
{
    v1.GET("/users", handler.ListUsers)
    v1.POST("/users", handler.CreateUser)
}
```

### 8.4 統一回應格式

```go
type APIResponse struct {
    Success   bool        `json:"success"`
    Data      interface{} `json:"data,omitempty"`
    Error     *APIError   `json:"error,omitempty"`
    RequestID string      `json:"request_id"`
    Timestamp int64       `json:"timestamp"`
}

type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    // ❌ 禁止：回傳內部錯誤堆疊給客戶端
}
```

---

## 9. 資料庫安全規範

### 9.1 連線安全

```go
// ✅ 使用連線池
db, err := sql.Open("postgres", dsn)
if err != nil {
    log.Fatal(err)
}
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(5 * time.Minute)
db.SetConnMaxIdleTime(1 * time.Minute)
```

### 9.2 查詢安全

| 規則 | 說明 |
|------|------|
| 參數化查詢 | 所有查詢必須使用 `$1, $2` 佔位符 |
| ORM 安全 | 禁止在 GORM 的 `Raw()` 中拼接字串 |
| 分頁限制 | 所有列表查詢必須有 `LIMIT`（最大 100） |
| 欄位選擇 | 使用 `SELECT col1, col2` 而非 `SELECT *` |
| 敏感資料 | 密碼和金鑰欄位永不出現在查詢結果中 |

### 9.3 遷移安全

```go
// ✅ 使用資料庫遷移工具（golang-migrate）
// 遷移檔案命名規範：{version}_{description}.{up|down}.sql
// 例：000001_create_users_table.up.sql

// ✅ 遷移前必須備份
// ✅ 每個遷移必須有對應的 down 腳本
// ✅ 遷移應在交易中執行
```

---

## 10. 日誌與稽核規範

### 10.1 結構化日誌

```go
// ✅ 使用 zap 結構化日誌
logger, _ := zap.NewProduction()
defer logger.Sync()

logger.Info("request_processed",
    zap.String("method", r.Method),
    zap.String("path", r.URL.Path),
    zap.Int("status", statusCode),
    zap.Duration("latency", latency),
    zap.String("request_id", requestID),
    zap.String("user_id", userID),
)
```

### 10.2 日誌禁止事項

| 禁止記錄項目 | 替代方式 |
|-------------|---------|
| 密碼 / Token | 記錄 `***REDACTED***` |
| 信用卡號 | 僅記錄末四碼 `****1234` |
| 身分證號 | 記錄遮蔽版本 `A1234*****` |
| 個人電話 | 記錄遮蔽版本 `0912***789` |
| Session ID | 記錄前 8 碼 |
| API Key | 記錄前 4 碼 |

### 10.3 稽核事件

必須記錄的安全事件：

- 登入成功 / 失敗
- 密碼變更 / 重設
- 權限變更
- 敏感資料存取
- API 金鑰建立 / 撤銷
- 管理員操作
- 設定變更
- 異常存取模式

---

## 11. 容器化與部署安全

### 11.1 安全 Dockerfile

```dockerfile
# ✅ 多階段建置
FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/api

# ✅ 使用 Alpine 最小映像檔
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 65534 appuser
COPY --from=builder /app/server /server
USER appuser
EXPOSE 8080
ENTRYPOINT ["/server"]
```

### 11.2 容器安全檢查清單

| 項目 | 要求 |
|------|------|
| 基底映像檔 | 使用最小映像檔（alpine） |
| 執行使用者 | 禁止以 root 身份執行 |
| 機敏資訊 | 禁止寫入映像檔，使用 Secret 管理 |
| 檔案系統 | 設定唯讀根檔案系統 |
| 資源限制 | 設定 CPU / Memory limits |
| 健康檢查 | 設定 HEALTHCHECK 指令 |
| 掃描 | 建置後執行映像檔弱點掃描 |

### 11.3 Kubernetes 安全設定

```yaml
# ✅ Pod Security Context
securityContext:
  runAsNonRoot: true
  runAsUser: 65534
  readOnlyRootFilesystem: true
  allowPrivilegeEscalation: false
  capabilities:
    drop:
      - ALL
```

---

## 12. 依賴管理與供應鏈安全

### 12.1 依賴管理規範

```bash
# ✅ 定期檢查相依套件弱點
govulncheck ./...

# ✅ 驗證模組完整性
go mod verify

# ✅ 整理未使用的相依
go mod tidy

# ✅ 鎖定相依版本
go mod vendor
```

### 12.2 SBOM（軟體物料清單）

```bash
# 使用 syft 產生 SBOM
syft dir:. -o spdx-json > sbom.spdx.json

# 使用 cyclonedx-gomod
cyclonedx-gomod app -json -output sbom.cdx.json
```

---

## 13. 效能與可靠性規範

### 13.1 Graceful Shutdown

```go
func main() {
    srv := &http.Server{Addr: ":8080", Handler: router}
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal(err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }
}
```

### 13.2 健康檢查端點

```go
// ✅ Liveness & Readiness
r.GET("/healthz", func(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
})

r.GET("/readyz", func(c *gin.Context) {
    if err := db.PingContext(c.Request.Context()); err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ready"})
})
```

### 13.3 Circuit Breaker

```go
// ✅ 使用 sony/gobreaker
cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
    Name:        "external-api",
    MaxRequests: 3,
    Interval:    10 * time.Second,
    Timeout:     30 * time.Second,
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures > 5
    },
})
```

### 13.4 重試策略

```go
// ✅ 指數退避重試
func RetryWithBackoff(ctx context.Context, maxRetries int, fn func() error) error {
    for i := 0; i < maxRetries; i++ {
        if err := fn(); err != nil {
            if i == maxRetries-1 {
                return fmt.Errorf("max retries exceeded: %w", err)
            }
            backoff := time.Duration(math.Pow(2, float64(i))) * time.Second
            jitter := time.Duration(rand.Int63n(int64(time.Second)))
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(backoff + jitter):
            }
            continue
        }
        return nil
    }
    return nil
}
```

---

## 14. 測試規範

### 14.1 測試覆蓋率要求

| 層級 | 最低覆蓋率 | 說明 |
|------|-----------|------|
| 單元測試 | ≥ 80% | 所有 service / repository 層 |
| 整合測試 | ≥ 60% | API 端點與資料庫互動 |
| 安全測試 | 100% | 認證、授權、輸入驗證 |

### 14.2 測試命名與結構

```go
func TestUserService_CreateUser(t *testing.T) {
    tests := []struct {
        name    string
        input   CreateUserInput
        want    *User
        wantErr bool
    }{
        {
            name:  "valid user",
            input: CreateUserInput{Email: "test@example.com", Name: "Test"},
            want:  &User{Email: "test@example.com", Name: "Test"},
        },
        {
            name:    "invalid email",
            input:   CreateUserInput{Email: "invalid"},
            wantErr: true,
        },
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Arrange, Act, Assert
        })
    }
}
```

### 14.3 安全測試案例

每個 API 端點必須包含以下安全測試：

- 未認證存取 → 期望 401
- 無權限存取 → 期望 403
- SQL 注入 payload → 期望正確處理
- XSS payload → 期望正確跳脫
- 超大 payload → 期望 413 或正確拒絕
- 非法 Content-Type → 期望 415
- 速率限制超過 → 期望 429

---

## 15. CI/CD 安全管線

### 15.1 GitHub Actions 範例

```yaml
name: Security Pipeline

on: [push, pull_request]

jobs:
  security:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.22'

      - name: Run Tests
        run: go test -race -coverprofile=coverage.out ./...

      - name: Lint
        uses: golangci/golangci-lint-action@v4
        with:
          version: latest

      - name: Security Scan (gosec)
        run: |
          go install github.com/securego/gosec/v2/cmd/gosec@latest
          gosec -fmt=json -out=gosec-report.json ./...

      - name: Vulnerability Check
        run: |
          go install golang.org/x/vuln/cmd/govulncheck@latest
          govulncheck ./...

      - name: Secret Scan
        uses: gitleaks/gitleaks-action@v2

      - name: Docker Build & Scan
        run: |
          docker build -t app:${{ github.sha }} .
          trivy image --exit-code 1 --severity HIGH,CRITICAL app:${{ github.sha }}
```

### 15.2 管線品質閘門

| 閘門 | 條件 | 失敗處理 |
|------|------|---------|
| 編譯 | 零錯誤 | 阻擋合併 |
| 單元測試 | 100% 通過 | 阻擋合併 |
| 覆蓋率 | ≥ 80% | 阻擋合併 |
| Lint | 零 error 等級 | 阻擋合併 |
| gosec | 無 HIGH/CRITICAL | 阻擋合併 |
| govulncheck | 無已知弱點 | 阻擋合併 |
| 映像檔掃描 | 無 CRITICAL | 阻擋合併 |
| 密碼掃描 | 無洩漏 | 阻擋合併 |

---

## 16. 合規性檢查清單

### 16.1 個資保護法（臺灣 PDPA）

| 項目 | 要求 | 實作方式 |
|------|------|---------|
| 蒐集告知 | 明確告知蒐集目的 | 隱私權政策頁面 |
| 資料最小化 | 僅蒐集必要資料 | API 請求欄位審查 |
| 加密儲存 | 敏感資料加密 | AES-256-GCM |
| 存取控制 | 基於角色之存取控制 | RBAC 中介層 |
| 稽核軌跡 | 記錄所有敏感操作 | 稽核日誌 |
| 資料刪除 | 支援刪除請求 | 軟刪除 + 排程清除 |
| 跨境傳輸 | 合規跨境傳輸 | 資料落地限制 |

### 16.2 GDPR（如涉及歐盟使用者）

| 項目 | 要求 |
|------|------|
| 知情同意 | 使用者明確同意資料處理 |
| 可攜權 | 支援資料匯出（JSON/CSV） |
| 被遺忘權 | 支援完整資料刪除 |
| 資料保護影響評估 | 高風險處理需進行 DPIA |
| 72 小時通報 | 資安事件 72 小時內通報 |

### 16.3 ISO 27001 相關控制

| 控制項 | 說明 | 實作 |
|--------|------|------|
| A.8.24 | 密碼學使用政策 | 加密演算法白名單 |
| A.8.25 | 安全開發生命週期 | SDL 檢查清單 |
| A.8.26 | 應用安全需求 | 安全需求文件 |
| A.8.28 | 安全編碼 | 程式碼審查 + SAST |
| A.8.29 | 安全測試 | 單元測試 + 滲透測試 |
| A.8.31 | 開發、測試與生產環境分離 | 環境隔離 |

### 16.4 NIST Cybersecurity Framework

| 功能 | 實作 |
|------|------|
| 識別 (Identify) | 資產盤點、威脅建模 |
| 保護 (Protect) | 加密、存取控制、安全組態 |
| 偵測 (Detect) | 日誌監控、異常偵測 |
| 回應 (Respond) | 事件回應計畫、自動告警 |
| 復原 (Recover) | 備份策略、災難復原 |

---

## 附錄 A：常用安全工具安裝

```bash
# gosec - Go 安全掃描
go install github.com/securego/gosec/v2/cmd/gosec@latest

# govulncheck - 官方弱點檢查
go install golang.org/x/vuln/cmd/govulncheck@latest

# golangci-lint - 綜合 Linter
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# gitleaks - 密碼洩漏偵測
go install github.com/gitleaks/gitleaks/v8@latest

# trivy - 容器弱點掃描
# https://github.com/aquasecurity/trivy/releases

# hadolint - Dockerfile Lint
# https://github.com/hadolint/hadolint/releases
```

## 附錄 B：Makefile 範本

```makefile
.PHONY: lint test security build

lint:
	golangci-lint run ./...

test:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

security:
	gosec ./...
	govulncheck ./...
	gitleaks detect --source .

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/server ./cmd/api

docker-build:
	docker build -t app:latest .

docker-scan:
	trivy image app:latest

all: lint test security build
```

---

> **注意**：本文件應隨專案演進定期更新。所有團隊成員在進行程式碼審查時，應以此文件作為安全規範參考依據。
