package service

import (
	"context"

	"github.com/anti-projects/oss-backend/internal/repository"
	"gorm.io/gorm"
)

// BusinessService provides generic CRUD operations for business entities.
//
// 規範對照：AGENT_SKILL_BACKEND.md §1.1 分層——service 集中業務判斷（分頁上限等），
// repository 只做存取。Generic CRUD（handler/generic_crud.go）一律經此層。
type BusinessService struct {
	repo *repository.BusinessRepository
}

// NewBusinessService creates a new BusinessService.
func NewBusinessService(repo *repository.BusinessRepository) *BusinessService {
	return &BusinessService{repo: repo}
}

// List returns paginated results（page / page_size 上限在此集中把關）。
func (s *BusinessService) List(ctx context.Context, model interface{}, params repository.QueryParams) (int64, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 100 {
		params.PageSize = 20
	}
	return s.repo.List(ctx, model, params)
}

// FindByID finds a record by its primary key.
func (s *BusinessService) FindByID(ctx context.Context, model interface{}, idColumn string, id interface{}) error {
	return s.repo.FindByID(ctx, model, idColumn, id)
}

// Create inserts a new record.
func (s *BusinessService) Create(ctx context.Context, model interface{}) error {
	return s.repo.Create(ctx, model)
}

// Update updates a record（全欄位覆蓋）。
func (s *BusinessService) Update(ctx context.Context, model interface{}) error {
	return s.repo.Update(ctx, model)
}

// UpdateByID 部分更新：以主鍵定位、只寫入提供的非零欄位（#10，Generic CRUD PUT 使用）。
func (s *BusinessService) UpdateByID(ctx context.Context, model interface{}, idColumn string, id, fields interface{}) error {
	return s.repo.UpdateByID(ctx, model, idColumn, id, fields)
}

// Delete deletes a record.
func (s *BusinessService) Delete(ctx context.Context, model interface{}, idColumn string, id interface{}) error {
	return s.repo.Delete(ctx, model, idColumn, id)
}

// Upsert inserts or updates on conflict.
func (s *BusinessService) Upsert(ctx context.Context, model interface{}, conflictColumn string) error {
	return s.repo.Upsert(ctx, model, conflictColumn)
}

// Count returns the number of rows for a model（供 worker 示範任務統計用）。
func (s *BusinessService) Count(ctx context.Context, model interface{}) (int64, error) {
	return s.repo.Count(ctx, model)
}

// DB 暴露底層 *gorm.DB，供少數複雜 JOIN / GROUP BY 場景使用（§1.1：新功能優先加具名方法）。
func (s *BusinessService) DB() *gorm.DB {
	return s.repo.DB()
}
