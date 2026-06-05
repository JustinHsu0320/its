package service

import (
	"context"
	"errors"
	"fmt"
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
)

// jtiKey 回傳 KeyDB 中記錄某 token 仍有效的 key（與 middleware.Auth 對齊）。
func jtiKey(jti string) string { return "jti:" + jti }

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
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	roles, perms, err := s.rbacRepo.GetUserRolesAndPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("load roles/permissions: %w", err)
	}

	access, _, err := s.issueToken(ctx, user, roles, perms, s.cfg.AccessTokenTTL)
	if err != nil {
		return nil, err
	}
	refresh, _, err := s.issueToken(ctx, user, roles, perms, s.cfg.RefreshTokenTTL)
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

// Refresh 以 refresh token 換發新的 access token（重新載入最新角色 / 權限）。
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (string, error) {
	payload, err := s.tokenMaker.VerifyToken(refreshToken)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	// JTI 必須仍存在於 KeyDB（未過期 / 未登出）。
	val, err := s.keydb.Get(ctx, jtiKey(payload.JTI)).Result()
	if err == redis.Nil || val != "active" {
		return "", ErrTokenRevoked
	}
	if err != nil {
		return "", fmt.Errorf("verify refresh session: %w", err)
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

	access, _, err := s.issueToken(ctx, user, roles, perms, s.cfg.AccessTokenTTL)
	if err != nil {
		return "", err
	}
	return access, nil
}

// Logout 撤銷指定 JTI（從 KeyDB 移除，middleware 下次驗證即失效）。
func (s *AuthService) Logout(ctx context.Context, jti string) error {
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

// issueToken 建立 token 並把 JTI 寫入 KeyDB（TTL 對齊 token 有效期）。
func (s *AuthService) issueToken(ctx context.Context, user *model.AuthUser, roles, perms []string, ttl time.Duration) (string, *paseto.TokenPayload, error) {
	token, payload, err := s.tokenMaker.CreateTokenWithIdentity(user.ID.String(), user.DisplayName, user.Email, roles, perms, ttl)
	if err != nil {
		return "", nil, fmt.Errorf("create token: %w", err)
	}
	if err := s.keydb.Set(ctx, jtiKey(payload.JTI), "active", ttl).Err(); err != nil {
		return "", nil, fmt.Errorf("store jti: %w", err)
	}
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
