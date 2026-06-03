// Package rabbitmq 封裝任務佇列的生產者 / 消費者。
//
// 架構角色（對齊 set-usc 的 internal/keydb Stream，但改用 RabbitMQ）：
//   - Producer（producer.go）：scheduler / API 手動觸發端使用，把 TaskMessage 投入 durable queue。
//   - Consumer（consumer.go）：worker 使用，以 prefetch + 手動 ack 消費，達成 at-least-once 語意。
//
// 為何 KeyDB 與 RabbitMQ 分工：
//   - KeyDB → cache / token / session（低延遲、易撤銷）。
//   - RabbitMQ → 任務佇列（durable、ack/requeue、貼近舊 NECSL-ITS 既有的 RabbitMQ 用法）。
//
// 規範對照：
//   - AGENT_SKILL_BACKEND.md §2.1 Error Handling：錯誤以 %w 包裝。
//   - AGENT_SKILL_BACKEND.md §2.2 Context：公開函式接受 context.Context。
//   - AGENT_SKILL_BACKEND.md §13 可靠性：處理成功才 ack，失敗 requeue 重試。
package rabbitmq

// TaskMessage 是「scheduler / API 產生任務」與「worker 處理任務」之間的合約。
//
// System 決定 worker 端的處理分支（見 cmd/worker/main.go 的 dispatch）。
// Payload 為自由欄位（JSON），不同 System 各自約定內容。新增 System 時兩側同步即可，
// 不需改動序列化（整包走 JSON）。
type TaskMessage struct {
	TaskID  string                 `json:"task_id"`
	System  string                 `json:"system"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}
