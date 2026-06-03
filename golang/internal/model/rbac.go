package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RbacRole represents the rbac_role table.
type RbacRole struct {
	ID          uuid.UUID      `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RoleName    string         `gorm:"column:role_name;uniqueIndex;not null" json:"role_name"`
	Description string         `gorm:"column:description" json:"description"`
	CreatedAt   time.Time      `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at" json:"deleted_at,omitempty"`

	Permissions []RbacPermission `gorm:"many2many:rbac_role_permission;joinForeignKey:RoleId;joinReferences:PermissionId" json:"permissions,omitempty"`
}

func (RbacRole) TableName() string { return "rbac_role" }

// RbacPermission represents the rbac_permission table（resource:action 模型）。
type RbacPermission struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Resource    string    `gorm:"column:resource;not null" json:"resource"`
	Action      string    `gorm:"column:action;not null" json:"action"`
	Description string    `gorm:"column:description" json:"description"`
}

func (RbacPermission) TableName() string { return "rbac_permission" }

// RbacRolePermission represents the rbac_role_permission join table.
type RbacRolePermission struct {
	RoleId       uuid.UUID `gorm:"column:role_id;primaryKey" json:"role_id"`
	PermissionId uuid.UUID `gorm:"column:permission_id;primaryKey" json:"permission_id"`
}

func (RbacRolePermission) TableName() string { return "rbac_role_permission" }

// RbacUserRole represents the rbac_user_role join table.
type RbacUserRole struct {
	UserId uuid.UUID `gorm:"column:user_id;primaryKey" json:"user_id"`
	RoleId uuid.UUID `gorm:"column:role_id;primaryKey" json:"role_id"`
}

func (RbacUserRole) TableName() string { return "rbac_user_role" }
