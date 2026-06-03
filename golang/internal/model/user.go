package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuthUser represents the auth_user table.
//
// 規範對照：AGENT_SKILL_BACKEND.md §10.2——password_hash 標 json:"-" 永不外露。
// 軟刪除走 gorm.DeletedAt（GORM 查詢自動附加 deleted_at IS NULL）。
type AuthUser struct {
	ID                 uuid.UUID      `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Email              string         `gorm:"column:email;uniqueIndex;not null" json:"email"`
	PasswordHash       string         `gorm:"column:password_hash;not null" json:"-"`
	DisplayName        string         `gorm:"column:display_name" json:"display_name"`
	IsActive           bool           `gorm:"column:is_active;not null;default:true" json:"is_active"`
	LastLoginAt        *time.Time     `gorm:"column:last_login_at" json:"last_login_at"`
	PasswordChangedAt  time.Time      `gorm:"column:password_changed_at;not null;default:now()" json:"password_changed_at"`
	MustChangePassword bool           `gorm:"column:must_change_password;not null;default:false" json:"must_change_password"`
	CreatedAt          time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at" json:"deleted_at,omitempty"`

	// Relations
	Roles []RbacRole `gorm:"many2many:rbac_user_role;joinForeignKey:UserId;joinReferences:RoleId" json:"roles,omitempty"`
}

func (AuthUser) TableName() string { return "auth_user" }

// AuthTokenBlacklist represents the auth_token_blacklist table（備用黑名單；refresh token 主要走 KeyDB）。
type AuthTokenBlacklist struct {
	Jti       string    `gorm:"column:jti;primaryKey" json:"jti"`
	ExpiredAt time.Time `gorm:"column:expired_at;not null" json:"expired_at"`
}

func (AuthTokenBlacklist) TableName() string { return "auth_token_blacklist" }
