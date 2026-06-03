package repository

import (
	"context"

	"github.com/anti-projects/its-backend/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RBACRepository 負責角色 / 權限 / 使用者-角色關聯的存取。
type RBACRepository struct {
	db *gorm.DB
}

// NewRBACRepository creates a new RBACRepository.
func NewRBACRepository(db *gorm.DB) *RBACRepository {
	return &RBACRepository{db: db}
}

// FindRoleByName finds a role by its unique name.
func (r *RBACRepository) FindRoleByName(ctx context.Context, name string) (*model.RbacRole, error) {
	var role model.RbacRole
	if err := r.db.WithContext(ctx).Where("role_name = ?", name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// AssignRoleToUser links a user to a role (idempotent via ON CONFLICT DO NOTHING).
func (r *RBACRepository) AssignRoleToUser(ctx context.Context, userID, roleID uuid.UUID) error {
	link := model.RbacUserRole{UserId: userID, RoleId: roleID}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error
}

// ListRoles returns all roles with their directly-bound permissions.
func (r *RBACRepository) ListRoles(ctx context.Context) ([]model.RbacRole, error) {
	var roles []model.RbacRole
	err := r.db.WithContext(ctx).Preload("Permissions").Order("role_name ASC").Find(&roles).Error
	return roles, err
}

// ListPermissions returns all permissions.
func (r *RBACRepository) ListPermissions(ctx context.Context) ([]model.RbacPermission, error) {
	var perms []model.RbacPermission
	err := r.db.WithContext(ctx).Order("resource ASC, action ASC").Find(&perms).Error
	return perms, err
}

// GetUserRolesAndPermissions 回傳使用者的角色名稱與權限字串（resource:action）。
// 供 auth_service 登入時嵌入 PASETO token。
func (r *RBACRepository) GetUserRolesAndPermissions(ctx context.Context, userID uuid.UUID) (roles []string, permissions []string, err error) {
	// 角色名稱
	if err = r.db.WithContext(ctx).
		Table("rbac_role r").
		Joins("JOIN rbac_user_role ur ON ur.role_id = r.id").
		Where("ur.user_id = ? AND r.deleted_at IS NULL", userID).
		Pluck("r.role_name", &roles).Error; err != nil {
		return nil, nil, err
	}

	// 權限字串（resource:action），去重
	type pa struct {
		Resource string
		Action   string
	}
	var rows []pa
	if err = r.db.WithContext(ctx).
		Table("rbac_permission p").
		Select("p.resource, p.action").
		Joins("JOIN rbac_role_permission rp ON rp.permission_id = p.id").
		Joins("JOIN rbac_user_role ur ON ur.role_id = rp.role_id").
		Where("ur.user_id = ?", userID).
		Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		key := row.Resource + ":" + row.Action
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		permissions = append(permissions, key)
	}
	return roles, permissions, nil
}

// EnsureRole upserts a role by name and returns it (供 SeedDefaults 使用)。
func (r *RBACRepository) EnsureRole(ctx context.Context, name, description string) (*model.RbacRole, error) {
	role := model.RbacRole{RoleName: name, Description: description}
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "role_name"}}, DoNothing: true}).
		Create(&role).Error; err != nil {
		return nil, err
	}
	return r.FindRoleByName(ctx, name)
}

// EnsurePermission upserts a permission by (resource, action) and returns it.
func (r *RBACRepository) EnsurePermission(ctx context.Context, resource, action, description string) (*model.RbacPermission, error) {
	perm := model.RbacPermission{Resource: resource, Action: action, Description: description}
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "resource"}, {Name: "action"}}, DoNothing: true}).
		Create(&perm).Error; err != nil {
		return nil, err
	}
	var out model.RbacPermission
	if err := r.db.WithContext(ctx).Where("resource = ? AND action = ?", resource, action).First(&out).Error; err != nil {
		return nil, err
	}
	return &out, nil
}

// AssignPermissionToRole links a permission to a role (idempotent).
func (r *RBACRepository) AssignPermissionToRole(ctx context.Context, roleID, permID uuid.UUID) error {
	link := model.RbacRolePermission{RoleId: roleID, PermissionId: permID}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error
}

// CountUsers returns the total number of (non-deleted) users — used at bootstrap.
func (r *RBACRepository) CountUsers(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.AuthUser{}).Count(&n).Error
	return n, err
}
