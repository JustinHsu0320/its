package handler

import (
	"errors"

	"github.com/anti-projects/oss-backend/internal/config"
	"github.com/anti-projects/oss-backend/internal/dto"
	"github.com/anti-projects/oss-backend/internal/service"
	"github.com/anti-projects/oss-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AuthHandler handles authentication endpoints（§6 認證與授權）。
type AuthHandler struct {
	authService *service.AuthService
	cfg         *config.Config
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *service.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{authService: authService, cfg: cfg}
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	res, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			response.Unauthorized(c, "帳號或密碼錯誤")
		case errors.Is(err, service.ErrAccountInactive):
			response.Forbidden(c, "帳號已停用")
		case errors.Is(err, service.ErrAccountLocked):
			response.TooManyRequests(c, "登入失敗次數過多，帳號已暫時鎖定，請稍後再試")
		default:
			response.InternalError(c, "登入失敗，請稍後再試")
		}
		return
	}
	response.OK(c, res)
}

// Refresh handles POST /auth/refresh.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	access, err := h.authService.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Unauthorized(c, "refresh token 無效或已過期")
		return
	}
	response.OK(c, gin.H{"access_token": access})
}

// Logout handles DELETE /auth/logout（撤銷當前 session：access + refresh 一併失效）。
func (h *AuthHandler) Logout(c *gin.Context) {
	jti := c.GetString("jti")
	sid := c.GetString("sid")
	if jti == "" && sid == "" {
		response.OK(c, gin.H{"message": "logged out"})
		return
	}
	if err := h.authService.Logout(c.Request.Context(), jti, sid); err != nil {
		response.InternalError(c, "登出失敗")
		return
	}
	response.OK(c, gin.H{"message": "logged out"})
}

// Me handles GET /auth/me（回傳當前 token 的身分與權限）。
func (h *AuthHandler) Me(c *gin.Context) {
	response.OK(c, gin.H{
		"user_id":      c.GetString("user_id"),
		"display_name": c.GetString("display_name"),
		"email":        c.GetString("email"),
		"roles":        c.GetStringSlice("roles"),
		"permissions":  c.GetStringSlice("permissions"),
	})
}

// ChangePassword handles PUT /auth/change-password.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	uid, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		response.Unauthorized(c, "invalid session")
		return
	}
	if err := h.authService.ChangePassword(c.Request.Context(), uid, req.OldPassword, req.NewPassword); err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.BadRequest(c, "舊密碼錯誤")
			return
		}
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"message": "密碼已更新"})
}
