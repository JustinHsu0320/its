package model

import "time"

// LogAudit represents the log_audit table（稽核軌跡）。
//
// 規範對照：AGENT_SKILL_BACKEND.md §10.3 稽核事件——登入 / 寫入 / 管理員操作留底。
// 由 middleware.AuditLog 對所有 mutating 請求寫入，含 before/after snapshot（已遮蔽敏感欄位）。
type LogAudit struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Action         string    `gorm:"column:action" json:"action"`
	UserNo         string    `gorm:"column:user_no" json:"user_no"`
	AuditTableName string    `gorm:"column:table_name" json:"table_name"`
	RecordId       string    `gorm:"column:record_id" json:"record_id"`
	OldValue       string    `gorm:"column:old_value" json:"old_value"`
	NewValue       string    `gorm:"column:new_value" json:"new_value"`
	IPAddress      string    `gorm:"column:ip_address" json:"ip_address"`
	Method         string    `gorm:"column:method" json:"method"`
	Path           string    `gorm:"column:path" json:"path"`
	StatusCode     int       `gorm:"column:status_code" json:"status_code"`
	RequestId      string    `gorm:"column:request_id" json:"request_id"`
	Duration       string    `gorm:"column:duration" json:"duration"`
	ActionDate     time.Time `gorm:"column:action_date;not null;default:now()" json:"action_date"`
}

func (LogAudit) TableName() string { return "log_audit" }

// ScheduleLog represents the schedule_log table（排程執行記錄）。
// scheduler 每次 cron 觸發寫一筆 running，完成後更新 success/failed。
type ScheduleLog struct {
	ID           string     `gorm:"column:id;primaryKey" json:"id"`
	ScheduleName string     `gorm:"column:schedule_name;not null" json:"schedule_name"`
	StartedAt    time.Time  `gorm:"column:started_at;not null" json:"started_at"`
	CompletedAt  *time.Time `gorm:"column:completed_at" json:"completed_at"`
	Status       string     `gorm:"column:status;not null;default:running" json:"status"`
	Message      string     `gorm:"column:message" json:"message"`
	ErrorDetail  string     `gorm:"column:error_detail" json:"error_detail"`
	CreatedAt    time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

func (ScheduleLog) TableName() string { return "schedule_log" }
