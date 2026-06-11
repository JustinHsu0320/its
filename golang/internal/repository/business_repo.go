package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BusinessRepository 提供所有業務模型的共用 CRUD。
//
// 規範對照：
//   - AGENT_SKILL_BACKEND.md §1.1 分層架構：repository 只做資料存取，業務判斷留給 service。
//   - AGENT_SKILL_BACKEND.md §9.2 查詢安全：一律走 GORM 參數化綁定，
//     禁止以 fmt.Sprintf 拼接使用者輸入「值」進 SQL。
//
// ⚠️ 特例：ORDER BY / WHERE 的「欄位名」無法用 $1 參數化（PostgreSQL 語法限制），
// 因此本 repo 對「欄位名」採白名單（AllowedFilterColumns）+ isSafeIdent 雙重把關。
type BusinessRepository struct {
	db *gorm.DB
}

// NewBusinessRepository creates a new BusinessRepository.
func NewBusinessRepository(db *gorm.DB) *BusinessRepository {
	return &BusinessRepository{db: db}
}

// QueryParams holds common query parameters for list endpoints.
//
// 欄位名安全（§9.2 補充）：Filters / ILikeFilters / RangeFilters / OrILikeFilters 的 key
// 會被拼進 SQL，故呼叫端設定 AllowedFilterColumns 做白名單；未列入者 silently 忽略。
// OrderBy 格式 `{column}.{asc|desc}`，column 必須在 AllowedOrderColumns 內，否則 fallback。
//
// 軟刪除：GORM 模型若含 gorm.DeletedAt 欄位，查詢時 GORM 會自動附加 deleted_at IS NULL；
// SoftDeleteColumn 為「非 GORM 軟刪除模型」保留的手動過濾鉤子（本 PoC 主要靠 GORM 自動處理）。
type QueryParams struct {
	Page     int
	PageSize int

	// OrderBy 格式 `{column}.{asc|desc}`；column 必須符合 AllowedOrderColumns。
	OrderBy string

	// IncludeDeleted = true 時停用軟刪除過濾（需搭配 Unscoped；本 PoC 預設 false）。
	IncludeDeleted bool

	AllowedOrderColumns  map[string]bool
	AllowedFilterColumns map[string]bool
	DefaultOrderColumn   string
	DefaultOrderDir      string

	SoftDeleteColumn string

	Filters        map[string]string    // field -> value (exact match)
	ILikeFilters   map[string]string    // field -> keyword (ILIKE, AND)
	RangeFilters   map[string][2]string // field -> [gte, lte]
	OrILikeFilters map[string]string    // field -> keyword (ILIKE, OR across fields)
}

// isSafeIdent 判斷字串是否為安全的 SQL 識別字（字母 / 數字 / 底線）。
// 與白名單雙重把關：白名單是業務層策略，此函式是最後一道防線。
func isSafeIdent(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '_':
		default:
			return false
		}
	}
	return true
}

// allowFilterField 集中決定某欄位是否允許進入 WHERE / ILIKE / RANGE 子句。
//
// 規則：
//  1. 必先通過 isSafeIdent（阻擋 ' " ; \ 空白等 SQL 破口）。
//  2. 若呼叫端有提供 AllowedFilterColumns，則須命中白名單；否則 silently drop。
//  3. 若未提供白名單，僅倚賴 isSafeIdent（legacy 相容；建議新 handler 明確設白名單）。
func (p QueryParams) allowFilterField(field string) bool {
	if !isSafeIdent(field) {
		return false
	}
	if len(p.AllowedFilterColumns) == 0 {
		return true
	}
	return p.AllowedFilterColumns[field]
}

// List returns paginated results for any model.
//
// 規範對照：§9.2——所有 value 走參數化（`?`），欄位名走白名單 + isSafeIdent 雙重把關。
func (r *BusinessRepository) List(ctx context.Context, model interface{}, params QueryParams) (int64, error) {
	var total int64

	query := r.db.WithContext(ctx).Model(model)

	// 非 GORM 軟刪除模型的手動過濾（GORM gorm.DeletedAt 模型由 GORM 自動處理，不需這段）。
	if params.SoftDeleteColumn != "" && isSafeIdent(params.SoftDeleteColumn) && !params.IncludeDeleted {
		query = query.Where(fmt.Sprintf(`%s IS NULL`, params.SoftDeleteColumn))
	}

	// 精確比對過濾（field = value）。
	for field, value := range params.Filters {
		if !params.allowFilterField(field) {
			continue
		}
		query = query.Where(fmt.Sprintf(`%s = ?`, field), value)
	}

	// ILIKE 過濾（AND）。
	for field, keyword := range params.ILikeFilters {
		if !params.allowFilterField(field) {
			continue
		}
		query = query.Where(fmt.Sprintf(`%s ILIKE ?`, field), "%"+keyword+"%")
	}

	// 範圍過濾（field BETWEEN gte AND lte）。
	for field, bounds := range params.RangeFilters {
		if !params.allowFilterField(field) {
			continue
		}
		if bounds[0] != "" {
			query = query.Where(fmt.Sprintf(`%s >= ?`, field), bounds[0])
		}
		if bounds[1] != "" {
			query = query.Where(fmt.Sprintf(`%s <= ?`, field), bounds[1])
		}
	}

	// 多欄位 OR ILIKE（同一 keyword 跨多欄 OR）。
	if len(params.OrILikeFilters) > 0 {
		var clauses []string
		var args []interface{}
		for field, keyword := range params.OrILikeFilters {
			if !params.allowFilterField(field) {
				continue
			}
			clauses = append(clauses, fmt.Sprintf(`%s ILIKE ?`, field))
			args = append(args, "%"+keyword+"%")
		}
		if len(clauses) > 0 {
			query = query.Where(strings.Join(clauses, " OR "), args...)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	offset := (params.Page - 1) * params.PageSize
	orderBy := resolveOrderBy(params)

	err := query.Order(orderBy).Offset(offset).Limit(params.PageSize).Find(model).Error
	return total, err
}

// resolveOrderBy 決定 List 要套用的 ORDER BY 子句（§9.2：欄位名不可由使用者輸入直接組進 SQL）。
func resolveOrderBy(p QueryParams) string {
	column, dir := "", "DESC"
	if p.OrderBy != "" {
		parts := strings.SplitN(p.OrderBy, ".", 2)
		candidate := parts[0]
		if isSafeIdent(candidate) {
			if len(p.AllowedOrderColumns) == 0 || p.AllowedOrderColumns[candidate] {
				column = candidate
				if len(parts) == 2 && strings.EqualFold(parts[1], "asc") {
					dir = "ASC"
				}
			}
		}
	}

	if column == "" {
		if isSafeIdent(p.DefaultOrderColumn) {
			column = p.DefaultOrderColumn
		} else {
			column = "id"
		}
		if strings.EqualFold(p.DefaultOrderDir, "asc") {
			dir = "ASC"
		}
	}

	return fmt.Sprintf(`%s %s`, column, dir)
}

// FindByID finds a record by ID column.
//
// §9.2：idColumn 來自 handler 呼叫端（常數字串），value 走參數化綁定。
// 即便如此，對 idColumn 也跑 isSafeIdent 做 defence-in-depth。
func (r *BusinessRepository) FindByID(ctx context.Context, model interface{}, idColumn string, id interface{}) error {
	if !isSafeIdent(idColumn) {
		return fmt.Errorf("unsafe id column: %q", idColumn)
	}
	return r.db.WithContext(ctx).Where(fmt.Sprintf(`%s = ?`, idColumn), id).First(model).Error
}

// Create inserts a new record.
func (r *BusinessRepository) Create(ctx context.Context, model interface{}) error {
	return r.db.WithContext(ctx).Create(model).Error
}

// Update saves changes to a record（全欄位覆蓋；保留供需要整列覆寫的場景）。
func (r *BusinessRepository) Update(ctx context.Context, model interface{}) error {
	return r.db.WithContext(ctx).Save(model).Error
}

// UpdateByID 以主鍵定位列，只更新 fields 中的「非零欄位」（GORM Updates 語意），不覆蓋整列（#10）。
//
// 與舊 Update(Save) 的差異：Save 會把 struct 所有欄位（含未提供的零值）寫回，導致部分更新
// 把未帶欄位清成 NULL，且主鍵為零時可能誤插入。UpdateByID 改以 URL 的 :id 為唯一定位依據，
// 並只寫入呼叫端提供（非零）的欄位。
//
//   - model  ：該表的空實例（提供 GORM 表名）。
//   - fields ：已綁定、已剝除主鍵/受保護欄位的部分更新內容。
func (r *BusinessRepository) UpdateByID(ctx context.Context, model interface{}, idColumn string, id, fields interface{}) error {
	if !isSafeIdent(idColumn) {
		return fmt.Errorf("unsafe id column: %q", idColumn)
	}
	return r.db.WithContext(ctx).
		Model(model).
		Where(fmt.Sprintf(`%s = ?`, idColumn), id).
		Updates(fields).Error
}

// Delete soft-deletes (或 hard-deletes if no DeletedAt) a record.
func (r *BusinessRepository) Delete(ctx context.Context, model interface{}, idColumn string, id interface{}) error {
	if !isSafeIdent(idColumn) {
		return fmt.Errorf("unsafe id column: %q", idColumn)
	}
	return r.db.WithContext(ctx).Where(fmt.Sprintf(`%s = ?`, idColumn), id).Delete(model).Error
}

// Upsert inserts or updates a record on conflict of the given column.
func (r *BusinessRepository) Upsert(ctx context.Context, model interface{}, conflictColumn string) error {
	if !isSafeIdent(conflictColumn) {
		return fmt.Errorf("unsafe conflict column: %q", conflictColumn)
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: conflictColumn}},
		UpdateAll: true,
	}).Create(model).Error
}

// Count returns the number of rows for a model (供 worker 示範任務統計用)。
func (r *BusinessRepository) Count(ctx context.Context, model interface{}) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(model).Count(&total).Error
	return total, err
}

// DB returns the underlying GORM db for advanced composed queries.
//
// 分層考量（§1.1）：僅保留給少數複雜 JOIN／GROUP BY 場景；新功能應在 service 上加具名方法。
func (r *BusinessRepository) DB() *gorm.DB {
	return r.db
}
