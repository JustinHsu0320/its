package service

import (
	"context"

	"github.com/anti-projects/its-backend/internal/model"
	"github.com/anti-projects/its-backend/internal/repository"
)

// RBACService 處理角色 / 權限的查詢與預設種子。
type RBACService struct {
	rbacRepo *repository.RBACRepository
}

// NewRBACService creates a new RBACService.
func NewRBACService(rbacRepo *repository.RBACRepository) *RBACService {
	return &RBACService{rbacRepo: rbacRepo}
}

// permDef 是 seed 用的權限定義。
type permDef struct{ resource, action, desc string }

// defaultPermissions 列出 PoC 範圍內的權限（resource:action）。
var defaultPermissions = []permDef{
	{"users", "read", "使用者查閱"},
	{"users", "write", "使用者新增 / 編輯"},
	{"users", "delete", "使用者刪除"},
	{"roles", "read", "角色查閱"},
	{"roles", "write", "角色新增 / 編輯"},
	{"permissions", "read", "權限查閱"},
	{"masters", "read", "主檔查閱"},
	{"masters", "write", "主檔新增 / 編輯 / 刪除"},
	{"masters", "export", "主檔匯出"},
}

// SeedDefaults 建立預設角色與權限映射（idempotent；每次啟動皆可安全執行）。
//
//	super_admin / admin : 全部權限
//	manager             : masters:* + 一切 read
//	cs_agent            : masters:read / masters:export（主檔唯讀 + 匯出）
func (s *RBACService) SeedDefaults(ctx context.Context) error {
	// 1) 確保權限存在。
	allPerms := make([]model.RbacPermission, 0, len(defaultPermissions))
	for _, p := range defaultPermissions {
		perm, err := s.rbacRepo.EnsurePermission(ctx, p.resource, p.action, p.desc)
		if err != nil {
			return err
		}
		allPerms = append(allPerms, *perm)
	}

	// 2) 確保角色存在。
	roleDefs := []struct{ name, desc string }{
		{"super_admin", "超級管理員：全部權限"},
		{"admin", "系統管理員：全部權限"},
		{"manager", "主任：主檔完整 CRUD + 查閱"},
		{"cs_agent", "一般人員：主檔唯讀 + 匯出"},
	}
	roles := make(map[string]*model.RbacRole, len(roleDefs))
	for _, rd := range roleDefs {
		role, err := s.rbacRepo.EnsureRole(ctx, rd.name, rd.desc)
		if err != nil {
			return err
		}
		roles[rd.name] = role
	}

	// 3) 綁定權限到角色。
	assign := func(roleName string, match func(p model.RbacPermission) bool) error {
		role := roles[roleName]
		for _, p := range allPerms {
			if !match(p) {
				continue
			}
			if err := s.rbacRepo.AssignPermissionToRole(ctx, role.ID, p.ID); err != nil {
				return err
			}
		}
		return nil
	}

	all := func(model.RbacPermission) bool { return true }
	if err := assign("super_admin", all); err != nil {
		return err
	}
	if err := assign("admin", all); err != nil {
		return err
	}
	if err := assign("manager", func(p model.RbacPermission) bool {
		return p.Resource == "masters" || p.Action == "read"
	}); err != nil {
		return err
	}
	if err := assign("cs_agent", func(p model.RbacPermission) bool {
		return p.Resource == "masters" && (p.Action == "read" || p.Action == "export")
	}); err != nil {
		return err
	}
	return nil
}

// ListRoles returns all roles with their permissions.
func (s *RBACService) ListRoles(ctx context.Context) ([]model.RbacRole, error) {
	return s.rbacRepo.ListRoles(ctx)
}

// ListPermissions returns all permissions.
func (s *RBACService) ListPermissions(ctx context.Context) ([]model.RbacPermission, error) {
	return s.rbacRepo.ListPermissions(ctx)
}
