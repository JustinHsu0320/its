package repository

import (
	"context"
	"time"

	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

// AuditRepository 負責把稽核紀錄寫入 log_audit（§10.3 稽核事件）。
type AuditRepository struct {
	db     *gorm.DB
	logger zerolog.Logger
}

// NewAuditRepository creates a new AuditRepository.
func NewAuditRepository(db *gorm.DB, logger zerolog.Logger) *AuditRepository {
	return &AuditRepository{db: db, logger: logger}
}

// CreateAsync 以背景 goroutine 寫入稽核紀錄，避免阻塞請求主路徑。
//
// 規範對照：
//   - §2.3 Goroutine 安全：goroutine 自帶 context timeout，不依賴 request context
//     （request 結束後 ctx 會被取消，稽核寫入不應因此中斷）。
//   - §13 可靠性：寫入失敗只記 log，不影響使用者請求結果。
func (r *AuditRepository) CreateAsync(record *model.LogAudit) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.db.WithContext(ctx).Create(record).Error; err != nil {
			r.logger.Error().Err(err).Msg("write audit log failed")
		}
	}()
}
