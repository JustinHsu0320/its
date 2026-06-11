package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/anti-projects/oss-backend/internal/config"
	"github.com/anti-projects/oss-backend/internal/dto"
	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/anti-projects/oss-backend/internal/repository"
	"github.com/anti-projects/oss-backend/pkg/paseto"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 統一的認證錯誤（§8.4：對外只回模糊訊息，避免帳號列舉）。
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountInactive    = errors.New("account inactive")
	ErrTokenRevoked       = errors.New("token revoked")
	// ErrAccountLocked：登入失敗次數達上限，帳號暫時鎖定（#5）。
	ErrAccountLocked = errors.New("account locked")
)

// KeyDB key helpers（命名空間靠 prefix 區隔；與 middleware 對齊）。
func jtiKey(jti string) string         { return "jti:" + jti }
func sessionKey(sid string) string     { return "session:" + sid }
func loginFailKey(email string) string { return "login_fail:" + email }

// forceLogoutKey 與 middleware.ForceLogoutKey 同一命名空間（"force_logout:"）；
// 兩處須保持一致——middleware 寫入時戳、本服務於 Refresh 比對。
func forceLogoutKey(userID string) string { return "force_logout:" + userID }

// AuthService 處理登入 / 換發 / 登出 / 改密（§6 認證與授權）。
//
// token 採 PASETO v4 local；access / refresh 的 JTI 皆寫入 KeyDB（jti:{jti}=active），
// middleware.Auth 驗證時比對 JTI 是否仍存在，達成「可即時撤銷」的 session 控制。
type AuthService struct {
	userRepo   *repository.UserRepository
	rbacRepo   *repository.RBACRepository
	tokenMaker *paseto.Maker
	keydb      redis.UniversalClient
	cfg        *config.Config
}

// NewAuthService creates a new AuthService.
func NewAuthService(
	userRepo *repository.UserRepository,
	rbacRepo *repository.RBACRepository,
	tokenMaker *paseto.Maker,
	keydb redis.UniversalClient,
	cfg *config.Config,
) *AuthService {
	return &AuthService{userRepo: userRepo, rbacRepo: rbacRepo, tokenMaker: tokenMaker, keydb: keydb, cfg: cfg}
}

// Login 驗證帳密後核發 access + refresh token。
//
// #5 暴力破解防護：密碼錯誤累計於 KeyDB（login_fail:{email}），達 LoginMaxFailures 後
// 鎖定 LoginLockoutMinutes 分鐘；登入成功即清除計數。鎖定只對「已存在帳號」生效，
// 未知帳號一律回 ErrInvalidCredentials（不洩漏帳號是否存在）。
func (s *AuthService) Login(ctx context.Context, email, password string) (*dto.LoginResponse, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// §A07：找不到帳號與密碼錯誤回同樣訊息，避免帳號列舉。
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrAccountInactive
	}
	// #5：先檢查是否已鎖定。
	if locked, lerr := s.isLocked(ctx, email); lerr == nil && locked {
		return nil, ErrAccountLocked
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		s.recordLoginFailure(ctx, email)
		return nil, ErrInvalidCredentials
	}
	// 登入成功 → 清除失敗計數。
	_ = s.keydb.Del(ctx, loginFailKey(email)).Err()

	roles, perms, err := s.rbacRepo.GetUserRolesAndPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("load roles/permissions: %w", err)
	}

	// #4：access / refresh 共用同一 session id，登出時據此連動撤銷整組 token。
	sid := uuid.New().String()
	access, _, err := s.issueToken(ctx, user, roles, perms, s.cfg.AccessTokenTTL, paseto.TokenTypeAccess, sid)
	if err != nil {
		return nil, err
	}
	refresh, _, err := s.issueToken(ctx, user, roles, perms, s.cfg.RefreshTokenTTL, paseto.TokenTypeRefresh, sid)
	if err != nil {
		return nil, err
	}

	// best-effort：更新最後登入時間，失敗不影響登入。
	_ = s.userRepo.UpdateLastLogin(ctx, user.ID)

	return &dto.LoginResponse{
		AccessToken:            access,
		RefreshToken:           refresh,
		User:                   user,
		ChangePasswordRequired: user.MustChangePassword,
	}, nil
}

// isLocked 回傳該帳號是否因登入失敗次數達上限而被鎖定（#5）。
func (s *AuthService) isLocked(ctx context.Context, email string) (bool, error) {
	if s.cfg.LoginMaxFailures <= 0 {
		return false, nil // 設 0 視為停用鎖定。
	}
	n, err := s.keydb.Get(ctx, loginFailKey(email)).Int()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n >= s.cfg.LoginMaxFailures, nil
}

// recordLoginFailure 累加登入失敗計數，首次失敗時設定鎖定視窗 TTL（#5）。
func (s *AuthService) recordLoginFailure(ctx context.Context, email string) {
	key := loginFailKey(email)
	n, err := s.keydb.Incr(ctx, key).Result()
	if err != nil {
		return
	}
	if n == 1 {
		_ = s.keydb.Expire(ctx, key, time.Duration(s.cfg.LoginLockoutMinutes)*time.Minute).Err()
	}
}

// Refresh 以 refresh token 換發新的 access token（重新載入最新角色 / 權限）。
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, error) {
	payload, err := s.tokenMaker.VerifyToken(refreshToken)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	// #2：只接受 refresh 類型，杜絕用 access token 換發。
	if payload.Type != paseto.TokenTypeRefresh {
		return "", ErrInvalidCredentials
	}
	// JTI 必須仍存在於 KeyDB（未過期 / 未登出）。
	val, err := s.keydb.Get(ctx, jtiKey(payload.JTI)).Result()
	if errors.Is(err, redis.Nil) || val != "active" {
		return "", ErrTokenRevoked
	}
	if err != nil {
		return "", fmt.Errorf("verify refresh session: %w", err)
	}
	// #4：管理員強制登出後，refresh 也必須失效（補上 middleware.Auth 同等檢查）。
	if revoked, _ := s.isForceLoggedOut(ctx, payload.UserID, payload.IssuedAt); revoked {
		return "", ErrTokenRevoked
	}

	uid, err := uuid.Parse(payload.UserID)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	user, err := s.userRepo.FindByID(ctx, uid)
	if err != nil || !user.IsActive {
		return "", ErrInvalidCredentials
	}
	roles, perms, err := s.rbacRepo.GetUserRolesAndPermissions(ctx, user.ID)
	if err != nil {
		return "", fmt.Errorf("load roles/permissions: %w", err)
	}

	// 沿用原 session id，讓換發的 access token 仍屬同一 session（登出可一併撤銷）。
	access, _, err := s.issueToken(ctx, user, roles, perms, s.cfg.AccessTokenTTL, paseto.TokenTypeAccess, payload.SID)
	if err != nil {
		return "", err
	}
	return access, nil
}

// isForceLoggedOut 比對管理員強制登出時戳：token 發證時間早於（含等於）撤銷時戳即視為作廢。
func (s *AuthService) isForceLoggedOut(ctx context.Context, userID string, issuedAt int64) (bool, error) {
	raw, err := s.keydb.Get(ctx, forceLogoutKey(userID)).Result()
	if errors.Is(err, redis.Nil) || raw == "" {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	revokedAt, perr := strconv.ParseInt(raw, 10, 64)
	if perr != nil {
		return false, nil
	}
	return issuedAt <= revokedAt, nil
}

// Logout 撤銷整個 session（#4）：以 sid 取出同次登入核發的所有 JTI（access + refresh）一併刪除。
// sid 為空時退回只撤銷單一 access JTI（相容舊 token）。
func (s *AuthService) Logout(ctx context.Context, jti, sid string) error {
	if sid != "" {
		sk := sessionKey(sid)
		if members, err := s.keydb.SMembers(ctx, sk).Result(); err == nil {
			for _, m := range members {
				_ = s.keydb.Del(ctx, jtiKey(m)).Err()
			}
		}
		return s.keydb.Del(ctx, sk).Err()
	}
	return s.keydb.Del(ctx, jtiKey(jti)).Err()
}

// ChangePassword 變更使用者密碼：驗舊密碼 → 檢核新密碼 → 更新並清除強制改密旗標。
func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)) != nil {
		return ErrInvalidCredentials
	}
	if err := s.validatePasswordPolicy(newPassword); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), s.cfg.BcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	user.PasswordHash = string(hash)
	user.PasswordChangedAt = time.Now()
	user.MustChangePassword = false
	return s.userRepo.Update(ctx, user)
}

// issueToken 建立 token、把 JTI 寫入 KeyDB（TTL 對齊 token 有效期），並登錄到 session 集合。
func (s *AuthService) issueToken(ctx context.Context, user *model.AuthUser, roles, perms []string, ttl time.Duration, tokenType, sid string) (string, *paseto.TokenPayload, error) {
	token, payload, err := s.tokenMaker.CreateToken(paseto.Claims{
		UserID:      user.ID.String(),
		DisplayName: user.DisplayName,
		Email:       user.Email,
		Roles:       roles,
		Permissions: perms,
		Type:        tokenType,
		SID:         sid,
		MustChange:  user.MustChangePassword,
	}, ttl)
	if err != nil {
		return "", nil, fmt.Errorf("create token: %w", err)
	}
	if err := s.keydb.Set(ctx, jtiKey(payload.JTI), "active", ttl).Err(); err != nil {
		return "", nil, fmt.Errorf("store jti: %w", err)
	}
	// #4：登錄此 JTI 到 session 集合；登出時據此連動撤銷整組 token。
	// 集合 TTL 對齊 refresh（最長者），確保自然過期清理、不殘留。
	sk := sessionKey(sid)
	if err := s.keydb.SAdd(ctx, sk, payload.JTI).Err(); err != nil {
		return "", nil, fmt.Errorf("track session: %w", err)
	}
	_ = s.keydb.Expire(ctx, sk, s.cfg.RefreshTokenTTL).Err()
	return token, payload, nil
}

// validatePasswordPolicy 落實客戶「帳號與密碼管控機制」基本準則（§12.6 簡化版）：
// 長度下限 + 非純數字 / 非純英文。完整複雜度規則可比照 set-usc internal/passwordpolicy 擴充。
func (s *AuthService) validatePasswordPolicy(pw string) error {
	if len(pw) < s.cfg.PasswordMinLength {
		return fmt.Errorf("密碼長度至少 %d 碼", s.cfg.PasswordMinLength)
	}
	var hasDigit, hasLetter bool
	for _, r := range pw {
		switch {
		case r >= '0' && r <= '9':
			hasDigit = true
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			hasLetter = true
		}
	}
	if !hasDigit || !hasLetter {
		return errors.New("密碼不可為純數字或純英文，需英數混合")
	}
	return nil
}
