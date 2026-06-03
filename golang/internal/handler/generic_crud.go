package handler

import (
	"fmt"
	"strconv"

	"github.com/anti-projects/its-backend/internal/middleware"
	"github.com/anti-projects/its-backend/internal/service"
	"github.com/anti-projects/its-backend/pkg/response"
	"github.com/gin-gonic/gin"
)

// modelTableName extracts the GORM TableName from a model implementing the interface.
func modelTableName(m interface{}) string {
	type tableNamer interface{ TableName() string }
	if tn, ok := m.(tableNamer); ok {
		return tn.TableName()
	}
	return "unknown"
}

// EntityConfig drives generic CRUD route registration for a single table.
//
// 這是 Supabase / PostgREST 式「資料驅動 CRUD」的核心：每張主檔只要在 routes.go
// 的 genericEntities map 加一行 EntityConfig，即自動獲得 list / detail / POST / PUT / DELETE。
type EntityConfig struct {
	// NewModel returns a pointer to a new zero-value model instance (e.g. &model.ItsMstWareHouse{}).
	NewModel func() interface{}
	// NewSlice returns a pointer to a new empty slice of models (e.g. &[]model.ItsMstWareHouse{}).
	NewSlice func() interface{}
	// PKColumn is the DB column name of the primary key (e.g. "id", "ware_house_code").
	PKColumn string
	// PKType is "int", "int64", or "string".
	PKType string
	// SearchFields lists columns that the ?q= parameter searches across (OR ILIKE).
	SearchFields []string
	// DefaultOrder is the default ordering if not specified (e.g. "id.desc").
	DefaultOrder string
	// ExactFilters lists query parameter names that map to exact-match filters (snake_case DB column).
	ExactFilters []string
	// ReadOnly disables POST/PUT/DELETE routes when true.
	ReadOnly bool
}

// RegisterGenericCRUD registers GET (list + detail), POST, PUT, DELETE routes for an entity.
func RegisterGenericCRUD(group *gin.RouterGroup, basePath string, cfg EntityConfig, svc *service.BusinessService) {
	// GET list
	group.GET(basePath, func(c *gin.Context) {
		params := parseQueryParams(c)
		if params.OrderBy == "" && cfg.DefaultOrder != "" {
			params.OrderBy = cfg.DefaultOrder
		}
		// Apply configured exact filters from query string.
		for _, f := range cfg.ExactFilters {
			if v := c.Query(toSnake(f)); v != "" {
				params.Filters[f] = v
			}
		}
		applySearchQ(c, &params, cfg.SearchFields)

		slice := cfg.NewSlice()
		total, err := svc.List(c.Request.Context(), slice, params)
		if err != nil {
			response.InternalError(c, fmt.Sprintf("failed to list %s", basePath))
			return
		}
		response.OKWithMeta(c, slice, &response.PageMeta{Page: params.Page, PageSize: params.PageSize, Total: total})
	})

	// GET detail
	group.GET(basePath+"/:id", func(c *gin.Context) {
		id, ok := parsePK(c, cfg.PKType)
		if !ok {
			return
		}
		record := cfg.NewModel()
		if err := svc.FindByID(c.Request.Context(), record, cfg.PKColumn, id); err != nil {
			response.NotFound(c, "not found")
			return
		}
		response.OK(c, record)
	})

	if cfg.ReadOnly {
		return
	}

	// write guard — cs_agent 被明確禁止對主檔做 POST/PUT/DELETE。
	// （super_admin / manager / admin 一概放行；其他 role 也放行，保留彈性。）
	writeGuard := func(c *gin.Context) bool {
		if hasRole(c, "cs_agent") && !hasRole(c, "super_admin", "admin", "manager") {
			response.Forbidden(c, "cs_agent 不可新增 / 修改 / 刪除主檔資料")
			return false
		}
		return true
	}

	// POST create
	group.POST(basePath, func(c *gin.Context) {
		if !writeGuard(c) {
			return
		}
		record := cfg.NewModel()
		if err := c.ShouldBindJSON(record); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
		if err := svc.Create(c.Request.Context(), record); err != nil {
			response.InternalError(c, "failed to create")
			return
		}
		middleware.SetAfterSnapshot(c, record)
		middleware.SetAuditMeta(c, modelTableName(record), "")
		response.Created(c, record)
	})

	// PUT update
	group.PUT(basePath+"/:id", func(c *gin.Context) {
		if !writeGuard(c) {
			return
		}
		id, ok := parsePK(c, cfg.PKType)
		if !ok {
			return
		}
		// Verify exists.
		existing := cfg.NewModel()
		if err := svc.FindByID(c.Request.Context(), existing, cfg.PKColumn, id); err != nil {
			response.NotFound(c, "not found")
			return
		}
		middleware.SetBeforeSnapshot(c, existing)
		middleware.SetAuditMeta(c, modelTableName(existing), fmt.Sprintf("%v", id))
		record := cfg.NewModel()
		if err := c.ShouldBindJSON(record); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
		if err := svc.Update(c.Request.Context(), record); err != nil {
			response.InternalError(c, "failed to update")
			return
		}
		middleware.SetAfterSnapshot(c, record)
		response.OK(c, record)
	})

	// DELETE（軟刪除：模型含 gorm.DeletedAt 時 GORM 自動轉 UPDATE deleted_at = now()）
	group.DELETE(basePath+"/:id", func(c *gin.Context) {
		if !writeGuard(c) {
			return
		}
		id, ok := parsePK(c, cfg.PKType)
		if !ok {
			return
		}
		existing := cfg.NewModel()
		if err := svc.FindByID(c.Request.Context(), existing, cfg.PKColumn, id); err == nil {
			middleware.SetBeforeSnapshot(c, existing)
			middleware.SetAuditMeta(c, modelTableName(existing), fmt.Sprintf("%v", id))
		}
		record := cfg.NewModel()
		if err := svc.Delete(c.Request.Context(), record, cfg.PKColumn, id); err != nil {
			response.InternalError(c, "failed to delete")
			return
		}
		response.OK(c, gin.H{"message": "deleted"})
	})
}

// parsePK extracts the :id path parameter as the appropriate type.
func parsePK(c *gin.Context, pkType string) (interface{}, bool) {
	raw := c.Param("id")
	switch pkType {
	case "int":
		v, err := strconv.Atoi(raw)
		if err != nil {
			response.BadRequest(c, "invalid id")
			return nil, false
		}
		return v, true
	case "int64":
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.BadRequest(c, "invalid id")
			return nil, false
		}
		return v, true
	default: // string
		return raw, true
	}
}

// toSnake converts a PascalCase field name to snake_case for query parameter matching.
func toSnake(s string) string {
	var result []byte
	for i, c := range s {
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, byte(c+'a'-'A'))
		} else {
			result = append(result, byte(c))
		}
	}
	return string(result)
}
