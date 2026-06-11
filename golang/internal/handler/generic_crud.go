package handler

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/anti-projects/oss-backend/internal/middleware"
	"github.com/anti-projects/oss-backend/internal/service"
	"github.com/anti-projects/oss-backend/pkg/response"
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
	// ProtectedFields lists DB columns that must NOT be set via Generic CRUD create/update.
	// 用於保護由工作流 / 系統維護的欄位（如 its_biz_job.state，避免直接 PUT 繞過狀態機，#3）。
	ProtectedFields []string
}

// RegisterGenericCRUD registers GET (list + detail), POST, PUT, DELETE routes for an entity.
//
// 授權（#1）：讀取需 masters:read，寫入需 masters:write（取代過去僅「擋 cs_agent」的 writeGuard）。
// 欄位安全（#7）：篩選 / 排序欄位以 ExactFilters + SearchFields 組白名單，杜絕對任意欄位
// 做模糊查詢 / 排序（資訊外洩與未建索引排序的 DoS）。
func RegisterGenericCRUD(group *gin.RouterGroup, basePath string, cfg EntityConfig, svc *service.BusinessService) {
	readPerm := middleware.RequirePermission("masters", "read")
	writePerm := middleware.RequirePermission("masters", "write")

	filterAllow := allowedColumns(cfg)
	orderAllow := orderColumns(cfg, filterAllow)
	defOrderCol, defOrderDir := splitOrder(cfg.DefaultOrder)

	// GET list
	group.GET(basePath, readPerm, func(c *gin.Context) {
		params := parseQueryParams(c)
		if params.OrderBy == "" && cfg.DefaultOrder != "" {
			params.OrderBy = cfg.DefaultOrder
		}
		// #7：欄位白名單（未列入者 repository 會 silently drop）。
		params.AllowedFilterColumns = filterAllow
		params.AllowedOrderColumns = orderAllow
		params.DefaultOrderColumn = defOrderCol
		params.DefaultOrderDir = defOrderDir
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
	group.GET(basePath+"/:id", readPerm, func(c *gin.Context) {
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

	protectedOnly := columnSet(cfg.ProtectedFields)
	// 更新時連同主鍵一併剝除（避免改 PK；列定位一律以 URL 的 :id 為準，#10）。
	updateStrip := columnSet(append(append([]string{}, cfg.ProtectedFields...), cfg.PKColumn))

	// POST create
	group.POST(basePath, writePerm, func(c *gin.Context) {
		record := cfg.NewModel()
		if err := c.ShouldBindJSON(record); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
		// #3：剝除受保護欄位（如 state），避免建立時即設成非法狀態。
		stripColumns(record, protectedOnly)
		if err := svc.Create(c.Request.Context(), record); err != nil {
			response.InternalError(c, "failed to create")
			return
		}
		middleware.SetAfterSnapshot(c, record)
		middleware.SetAuditMeta(c, modelTableName(record), "")
		response.Created(c, record)
	})

	// PUT update（部分更新：只寫入 body 有提供的欄位，不再用 Save 覆蓋整列，#10）
	group.PUT(basePath+"/:id", writePerm, func(c *gin.Context) {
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
		// #3 / #10：剝除主鍵與受保護欄位（state 等），避免改 PK / 繞過工作流狀態機。
		stripColumns(record, updateStrip)
		if !hasUpdatableFields(record) {
			// 無可更新欄位 → no-op，回傳現況（避免 GORM 空 Updates 錯誤）。
			middleware.SetAfterSnapshot(c, existing)
			response.OK(c, existing)
			return
		}
		if err := svc.UpdateByID(c.Request.Context(), cfg.NewModel(), cfg.PKColumn, id, record); err != nil {
			response.InternalError(c, "failed to update")
			return
		}
		// 回傳更新後的完整資料（重新查詢，確保回應反映 DB 真實狀態）。
		updated := cfg.NewModel()
		if err := svc.FindByID(c.Request.Context(), updated, cfg.PKColumn, id); err != nil {
			response.OK(c, gin.H{"message": "updated"})
			return
		}
		middleware.SetAfterSnapshot(c, updated)
		response.OK(c, updated)
	})

	// DELETE（軟刪除：模型含 gorm.DeletedAt 時 GORM 自動轉 UPDATE deleted_at = now()）
	group.DELETE(basePath+"/:id", writePerm, func(c *gin.Context) {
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

// allowedColumns 由 ExactFilters + SearchFields 組出篩選白名單（#7）。
func allowedColumns(cfg EntityConfig) map[string]bool {
	m := make(map[string]bool, len(cfg.ExactFilters)+len(cfg.SearchFields))
	for _, f := range cfg.ExactFilters {
		if f != "" {
			m[f] = true
		}
	}
	for _, f := range cfg.SearchFields {
		if f != "" {
			m[f] = true
		}
	}
	return m
}

// orderColumns 在篩選白名單之外，額外允許主鍵與預設排序欄位作為 ORDER BY 目標（#7）。
func orderColumns(cfg EntityConfig, base map[string]bool) map[string]bool {
	m := make(map[string]bool, len(base)+2)
	for k := range base {
		m[k] = true
	}
	if cfg.PKColumn != "" {
		m[cfg.PKColumn] = true
	}
	if col, _ := splitOrder(cfg.DefaultOrder); col != "" {
		m[col] = true
	}
	return m
}

// splitOrder 解析 "{column}.{asc|desc}"。
func splitOrder(order string) (col, dir string) {
	if order == "" {
		return "", ""
	}
	parts := strings.SplitN(order, ".", 2)
	col = parts[0]
	if len(parts) == 2 {
		dir = parts[1]
	}
	return col, dir
}

// columnSet 把欄位名切片轉成 set（忽略空字串）。
func columnSet(cols []string) map[string]bool {
	if len(cols) == 0 {
		return nil
	}
	m := make(map[string]bool, len(cols))
	for _, c := range cols {
		if c != "" {
			m[c] = true
		}
	}
	return m
}

// gormColumnName 取得 struct 欄位對應的 DB 欄位名（gorm:"column:xxx"），無標記則用 snake(欄位名)。
func gormColumnName(f reflect.StructField) string {
	for _, part := range strings.Split(f.Tag.Get("gorm"), ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "column:") {
			return strings.TrimPrefix(part, "column:")
		}
	}
	return toSnake(f.Name)
}

// stripColumns 把 record 中指定 DB 欄位的值清成零值，使其不會被 Create/Updates 寫入（#3 / #10）。
func stripColumns(record interface{}, cols map[string]bool) {
	if len(cols) == 0 {
		return
	}
	v := reflect.ValueOf(record)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if cols[gormColumnName(t.Field(i))] && v.Field(i).CanSet() {
			v.Field(i).Set(reflect.Zero(v.Field(i).Type()))
		}
	}
}

// hasUpdatableFields 回傳 record 是否還有任何非零欄位可供部分更新（#10）。
func hasUpdatableFields(record interface{}) bool {
	v := reflect.ValueOf(record)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.CanInterface() && !f.IsZero() {
			return true
		}
	}
	return false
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
