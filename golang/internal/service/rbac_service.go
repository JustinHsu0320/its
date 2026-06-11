package service

import (
	"context"

	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/anti-projects/oss-backend/internal/repository"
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
//
// masters:* 統管全部 175 張舊系統業務表的 Generic CRUD（read=GET、write=POST/PUT/DELETE、export=匯出）；
// jobs:*    統管 its_biz_job 工單工作流（read=查流轉軌跡、write=派工/接受/回報/簽核/結算）。
var defaultPermissions = []permDef{
	{"users", "read", "使用者查閱"},
	{"users", "write", "使用者新增 / 編輯"},
	{"users", "delete", "使用者刪除"},
	{"roles", "read", "角色查閱"},
	{"roles", "write", "角色新增 / 編輯"},
	{"permissions", "read", "權限查閱"},
	{"masters", "read", "業務主檔查閱（175 張表 GET）"},
	{"masters", "write", "業務主檔新增 / 編輯 / 刪除（175 張表寫入）"},
	{"masters", "export", "業務主檔匯出"},
	{"jobs", "read", "工單流轉軌跡查閱"},
	{"jobs", "write", "工單工作流（派工 / 接受 / 回報 / 簽核 / 結算）"},
}

// 角色名稱常數（避免字串散落）。
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleManager    = "manager"
	RoleStaff      = "staff"
	RoleTechnician = "technician"
)

// SeedDefaults 建立預設角色與權限映射（idempotent；每次啟動皆可安全執行）。
//
// 角色 → 權限（含 175 張業務表的預設 CRUD 範圍）：
//
//	super_admin : 全部權限
//	admin       : 全部權限
//	manager     : masters:*（業務表完整 CRUD）+ jobs:*（工單）+ 一切 read
//	staff       : masters:read / masters:export（業務表唯讀 + 匯出）+ jobs:read
//	technician  : masters:read（業務表唯讀）+ jobs:*（技師端處理工單：接受 / 回報）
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
		{RoleSuperAdmin, "超級管理員：全部權限"},
		{RoleAdmin, "系統管理員：全部權限"},
		{RoleManager, "主管：業務表完整 CRUD + 工單 + 一切查閱"},
		{RoleStaff, "一般人員：業務表唯讀 + 匯出 + 工單查閱"},
		{RoleTechnician, "技師：業務表唯讀 + 工單處理（接受 / 回報）"},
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
	if err := assign(RoleSuperAdmin, all); err != nil {
		return err
	}
	if err := assign(RoleAdmin, all); err != nil {
		return err
	}
	// manager：業務表 + 工單完整權限，並可查閱使用者 / 角色 / 權限。
	if err := assign(RoleManager, func(p model.RbacPermission) bool {
		return p.Resource == "masters" || p.Resource == "jobs" || p.Action == "read"
	}); err != nil {
		return err
	}
	// staff：業務表唯讀 + 匯出，工單唯讀。
	if err := assign(RoleStaff, func(p model.RbacPermission) bool {
		if p.Resource == "masters" {
			return p.Action == "read" || p.Action == "export"
		}
		return p.Resource == "jobs" && p.Action == "read"
	}); err != nil {
		return err
	}
	// technician：業務表唯讀，工單完整處理。
	if err := assign(RoleTechnician, func(p model.RbacPermission) bool {
		if p.Resource == "masters" {
			return p.Action == "read"
		}
		return p.Resource == "jobs"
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
