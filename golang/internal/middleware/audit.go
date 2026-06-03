package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/anti-projects/its-backend/internal/model"
	"github.com/anti-projects/its-backend/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// Context keys for audit data（由 handler 透過 SetBeforeSnapshot / SetAfterSnapshot / SetAuditMeta 寫入）。
const (
	CtxKeyBeforeSnapshot = "audit_before_snapshot"
	CtxKeyAfterSnapshot  = "audit_after_snapshot"
	CtxKeyAuditTable     = "audit_table_name"
	CtxKeyAuditRecordID  = "audit_record_id"
)

// SetBeforeSnapshot stores the pre-mutation state of a record in the request context.
func SetBeforeSnapshot(c *gin.Context, data interface{}) { c.Set(CtxKeyBeforeSnapshot, data) }

// SetAfterSnapshot stores the post-mutation state of a record in the request context.
func SetAfterSnapshot(c *gin.Context, data interface{}) { c.Set(CtxKeyAfterSnapshot, data) }

// SetAuditMeta stores the table name and record ID being mutated.
func SetAuditMeta(c *gin.Context, tableName, recordID string) {
	c.Set(CtxKeyAuditTable, tableName)
	c.Set(CtxKeyAuditRecordID, recordID)
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// AuditLog 對每個請求做結構化日誌；mutating 請求（POST/PUT/PATCH/DELETE）另存入 log_audit。
//
// 規範對照：
//   - §10.1 結構化日誌：2xx→Info / 4xx→Warn / 5xx→Error。
//   - §10.2 日誌禁止事項：password / token / secret 欄位先遮蔽再記錄 / 持久化。
//   - §10.3 稽核事件：寫入 / 管理員操作留底（含 before/after snapshot）。
func AuditLog(logger zerolog.Logger, auditRepo *repository.AuditRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		var reqBody json.RawMessage
		if c.Request.Body != nil && isMutating(c.Request.Method) {
			raw, _ := io.ReadAll(c.Request.Body)
			reqBody = raw
			c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
		}

		rw := &responseBodyWriter{ResponseWriter: c.Writer, body: &bytes.Buffer{}}
		c.Writer = rw

		c.Next()

		status := c.Writer.Status()
		duration := time.Since(start)

		event := selectLevel(logger, status)
		event.
			Str("type", "api_request").
			Str("request_id", c.GetString("request_id")).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("query", c.Request.URL.RawQuery).
			Int("status", status).
			Dur("duration", duration).
			Str("client_ip", c.ClientIP()).
			Str("user_id", c.GetString("user_id")).
			Str("user_agent", c.Request.UserAgent())

		if isMutating(c.Request.Method) && len(reqBody) > 0 {
			event.RawJSON("request_body", compactJSON(maskSensitiveJSON(sanitizeJSON(reqBody))))
		}
		if before, ok := c.Get(CtxKeyBeforeSnapshot); ok {
			event.Interface("before", maskSensitiveInterface(before))
		}
		if after, ok := c.Get(CtxKeyAfterSnapshot); ok {
			event.Interface("after", maskSensitiveInterface(after))
		}
		if table, ok := c.Get(CtxKeyAuditTable); ok {
			event.Str("audit_table", table.(string))
		}
		if recordID, ok := c.Get(CtxKeyAuditRecordID); ok {
			event.Str("audit_record_id", recordID.(string))
		}
		event.Msg("api request completed")

		// 持久化 mutating 操作（skip GET/OPTIONS/HEAD）。
		if auditRepo != nil && isMutating(c.Request.Method) {
			record := &model.LogAudit{
				Action:     c.Request.Method,
				UserNo:     c.GetString("user_id"),
				ActionDate: time.Now(),
				IPAddress:  c.ClientIP(),
				Method:     c.Request.Method,
				Path:       c.Request.URL.Path,
				StatusCode: status,
				RequestId:  c.GetString("request_id"),
				Duration:   duration.String(),
			}
			if table, ok := c.Get(CtxKeyAuditTable); ok {
				record.AuditTableName = table.(string)
			}
			if recordID, ok := c.Get(CtxKeyAuditRecordID); ok {
				record.RecordId = recordID.(string)
			}
			if before, ok := c.Get(CtxKeyBeforeSnapshot); ok {
				if b, err := json.Marshal(maskSensitiveInterface(before)); err == nil {
					record.OldValue = string(b)
				}
			}
			if after, ok := c.Get(CtxKeyAfterSnapshot); ok {
				if b, err := json.Marshal(maskSensitiveInterface(after)); err == nil {
					record.NewValue = string(b)
				}
			}
			auditRepo.CreateAsync(record)
		}
	}
}

func selectLevel(logger zerolog.Logger, status int) *zerolog.Event {
	switch {
	case status >= 500:
		return logger.Error()
	case status >= 400:
		return logger.Warn()
	default:
		return logger.Info()
	}
}

func isMutating(method string) bool {
	return method != http.MethodGet && method != http.MethodOptions && method != http.MethodHead
}

func sanitizeJSON(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || !json.Valid(raw) {
		return []byte("null")
	}
	return raw
}

func compactJSON(raw json.RawMessage) json.RawMessage {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return raw
	}
	return buf.Bytes()
}

// sensitiveKey 判斷某 JSON key 是否屬於敏感欄位（§10.2）。以小寫子字串比對涵蓋變體。
func sensitiveKey(key string) bool {
	k := strings.ToLower(key)
	for _, s := range []string{"password", "passwd", "token", "secret", "api_key", "apikey", "authorization"} {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// maskValue 遞迴遮蔽 map / slice 中的敏感欄位，回傳遮蔽後的值。
func maskValue(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			if sensitiveKey(k) {
				out[k] = "***REDACTED***"
			} else {
				out[k] = maskValue(val)
			}
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, val := range t {
			out[i] = maskValue(val)
		}
		return out
	default:
		return v
	}
}

// maskSensitiveInterface 把任意值 marshal → 遮蔽 → 回傳泛型結構（供 zerolog .Interface）。
func maskSensitiveInterface(v interface{}) interface{} {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var generic interface{}
	if err := json.Unmarshal(b, &generic); err != nil {
		return nil
	}
	return maskValue(generic)
}

// maskSensitiveJSON 遮蔽原始 JSON bytes 中的敏感欄位；無法解析時原樣回傳。
func maskSensitiveJSON(raw json.RawMessage) json.RawMessage {
	var generic interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return raw
	}
	masked, err := json.Marshal(maskValue(generic))
	if err != nil {
		return raw
	}
	return masked
}
