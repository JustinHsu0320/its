package dto

import "github.com/anti-projects/oss-backend/internal/model"

// LoginRequest is the payload for POST /auth/login.
//
// 規範對照：AGENT_SKILL_BACKEND.md §A04——輸入用 binding 驗證（email / 長度）。
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=1,max=128"`
}

// RefreshRequest is the payload for POST /auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// ChangePasswordRequest is the payload for PUT /auth/change-password.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

// LoginResponse is returned on successful login.
type LoginResponse struct {
	AccessToken            string          `json:"access_token"`
	RefreshToken           string          `json:"refresh_token"`
	User                   *model.AuthUser `json:"user"`
	ChangePasswordRequired bool            `json:"change_password_required"`
}

// CreateUserRequest is the payload for POST /users (admin)。
type CreateUserRequest struct {
	Email       string `json:"email" binding:"required,email,max=255"`
	Password    string `json:"password" binding:"required,min=8,max=128"`
	DisplayName string `json:"display_name" binding:"max=100"`
	IsActive    *bool  `json:"is_active"`
}

// UpdateUserRequest is the payload for PUT /users/:id (admin)。
type UpdateUserRequest struct {
	DisplayName *string `json:"display_name"`
	IsActive    *bool   `json:"is_active"`
	Password    *string `json:"password" binding:"omitempty,min=8,max=128"`
}
