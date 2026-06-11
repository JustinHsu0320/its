package paseto

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vk-rv/pvx"
)

// Token 類型（§6.2 修補）：access / refresh 必須可區分，避免長效 refresh token
// 被當成 access token 直接存取受保護 API。middleware.Auth 只接受 TokenTypeAccess，
// AuthService.Refresh 只接受 TokenTypeRefresh。
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// TokenPayload holds the claims embedded in PASETO tokens.
//
// 規範對照：AGENT_SKILL_BACKEND.md §6 認證與授權——採 PASETO v4 local 取代 JWT
// （無 alg=none 風險、語意更嚴謹）。DisplayName / Email 快取於 token，讓 handler
// 不必為了取「登入者標籤」多打一次 DB。
//
// 安全強化（資安 review 修補）：
//   - Type       ：access / refresh，杜絕 refresh 當 access 用（#2）。
//   - SID        ：同一次登入核發的 access + refresh 共用的 session id，登出時據此
//     連動撤銷整組 token（#4）。
//   - MustChange ：登入者尚未完成初次強制改密；middleware 據此限制可呼叫的路由（#6）。
type TokenPayload struct {
	UserID      string   `json:"user_id"`
	DisplayName string   `json:"display_name,omitempty"`
	Email       string   `json:"email,omitempty"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions,omitempty"`
	Type        string   `json:"type"`
	SID         string   `json:"sid"`
	MustChange  bool     `json:"must_change,omitempty"`
	JTI         string   `json:"jti"`
	IssuedAt    int64    `json:"iat"`
	ExpiredAt   int64    `json:"exp"`
}

// Claims 是建立 token 的輸入；以 struct 取代過去一長串位置參數，新增宣告欄位不必再改簽章。
type Claims struct {
	UserID      string
	DisplayName string
	Email       string
	Roles       []string
	Permissions []string
	Type        string
	SID         string
	MustChange  bool
}

// Valid implements pvx.Claims interface.
func (p *TokenPayload) Valid() error {
	if time.Now().Unix() > p.ExpiredAt {
		return fmt.Errorf("token expired")
	}
	return nil
}

// Maker creates and verifies PASETO v4 local tokens.
type Maker struct {
	symmetricKey *pvx.SymKey
}

// NewMaker creates a Maker from a 32-byte hex-encoded symmetric key.
// If hexKey is empty, a random key is generated (useful for development).
func NewMaker(hexKey string) (*Maker, error) {
	var keyBytes []byte
	var err error

	if hexKey != "" {
		keyBytes, err = hex.DecodeString(hexKey)
		if err != nil {
			// hex 解析失敗時 fallback：接受「剛好 32 bytes 的原始字串」作為金鑰，
			// 方便 dev 直接用 .env 的易讀字串（set-usc dev 慣例）。
			if len(hexKey) == 32 {
				keyBytes = []byte(hexKey)
			} else {
				return nil, fmt.Errorf("decode symmetric key: %w", err)
			}
		} else if len(keyBytes) != 32 {
			return nil, fmt.Errorf("symmetric key must be 32 bytes, got %d", len(keyBytes))
		}
	} else {
		keyBytes = make([]byte, 32)
		if _, err := rand.Read(keyBytes); err != nil {
			return nil, fmt.Errorf("generate random key: %w", err)
		}
	}

	return &Maker{symmetricKey: pvx.NewSymmetricKey(keyBytes, pvx.Version4)}, nil
}

// CreateToken generates a PASETO v4 local token from the given claims.
func (m *Maker) CreateToken(c Claims, ttl time.Duration) (string, *TokenPayload, error) {
	now := time.Now()
	payload := &TokenPayload{
		UserID:      c.UserID,
		DisplayName: c.DisplayName,
		Email:       c.Email,
		Roles:       c.Roles,
		Permissions: c.Permissions,
		Type:        c.Type,
		SID:         c.SID,
		MustChange:  c.MustChange,
		JTI:         uuid.New().String(),
		IssuedAt:    now.Unix(),
		ExpiredAt:   now.Add(ttl).Unix(),
	}

	pv4 := pvx.NewPV4Local()
	token, err := pv4.Encrypt(m.symmetricKey, payload)
	if err != nil {
		return "", nil, fmt.Errorf("encrypt token: %w", err)
	}

	return token, payload, nil
}

// VerifyToken decrypts and validates a PASETO v4 local token.
func (m *Maker) VerifyToken(token string) (*TokenPayload, error) {
	pv4 := pvx.NewPV4Local()

	var payload TokenPayload
	if err := pv4.Decrypt(token, m.symmetricKey).ScanClaims(&payload); err != nil {
		return nil, fmt.Errorf("decrypt token: %w", err)
	}

	if time.Now().Unix() > payload.ExpiredAt {
		return nil, fmt.Errorf("token expired")
	}

	return &payload, nil
}
