package middleware

import (
	"time"

	"github.com/anti-projects/its-backend/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// AuthLog 是認證端點（login / logout / change-password / force-logout）專屬的結構化日誌。
//
// 規範對照：AGENT_SKILL_BACKEND.md §10.3——必須記錄登入成功 / 失敗、密碼變更、權限變更。
// 與全域 AuditLog 互補：AuditLog 負責「寫入操作 + DB 持久化」，本 middleware 著重「認證事件」
// 的高可見度日誌（成功 2xx→Info、失敗→Warn），不重複寫 DB（避免雙寫）。
//
// 簽章與 set-usc 一致（AuthLog(logger, auditRepo)），auditRepo 暫保留供未來擴充
// （例如把登入失敗次數寫入專屬稽核表）。
func AuthLog(logger zerolog.Logger, _ *repository.AuditRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		ev := logger.Info()
		if status >= 400 {
			ev = logger.Warn()
		}
		ev.
			Str("type", "auth_event").
			Str("request_id", c.GetString("request_id")).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int("status", status).
			Dur("duration", time.Since(start)).
			Str("client_ip", c.ClientIP()).
			Str("user_id", c.GetString("user_id")).
			Msg("auth event")
	}
}
