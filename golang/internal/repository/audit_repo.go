package repository

import (
	"context"
	"time"

	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

// 稽核寫入的背壓參數（#12）。
const (
	auditQueueSize  = 1024 // 緩衝佇列上限
	auditWorkerNum  = 4    // 固定 worker 數
	auditWriteLimit = 5 * time.Second
)

// AuditRepository 負責把稽核紀錄寫入 log_audit（§10.3 稽核事件）。
//
// #12 背壓：稽核寫入改為「固定數量 worker + 有界緩衝佇列」，取代「每筆請求開一個無上限
// goroutine」。高併發下 goroutine 與待連線數受限於 worker 數與 DB 連線池，不再無限堆積；
// 佇列滿時丟棄並記 Warn（稽核屬旁路，永不阻塞或拖垮使用者請求）。
type AuditRepository struct {
	db     *gorm.DB
	logger zerolog.Logger
	queue  chan *model.LogAudit
}

// NewAuditRepository creates a new AuditRepository and starts its background writers.
func NewAuditRepository(db *gorm.DB, logger zerolog.Logger) *AuditRepository {
	r := &AuditRepository{
		db:     db,
		logger: logger,
		queue:  make(chan *model.LogAudit, auditQueueSize),
	}
	for i := 0; i < auditWorkerNum; i++ {
		go r.worker()
	}
	return r
}

// worker 持續從佇列取出紀錄寫入 DB（§2.3：自帶 context timeout，不依賴 request context）。
func (r *AuditRepository) worker() {
	for record := range r.queue {
		ctx, cancel := context.WithTimeout(context.Background(), auditWriteLimit)
		if err := r.db.WithContext(ctx).Create(record).Error; err != nil {
			r.logger.Error().Err(err).Msg("write audit log failed")
		}
		cancel()
	}
}

// CreateAsync 把稽核紀錄送入背景佇列（非阻塞）。佇列已滿時丟棄並記 Warn（§13：稽核失敗不影響請求）。
func (r *AuditRepository) CreateAsync(record *model.LogAudit) {
	select {
	case r.queue <- record:
	default:
		r.logger.Warn().Msg("audit queue full, dropping audit record")
	}
}
