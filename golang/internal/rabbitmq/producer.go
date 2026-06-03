package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Producer 把 TaskMessage 以 persistent 訊息投入 durable queue。
type Producer struct {
	conn  *amqp.Connection
	ch    *amqp.Channel
	queue string
}

// NewProducer 連線 RabbitMQ、開 channel 並宣告 durable queue。
//
// §13 可靠性：queue 宣告為 durable + 訊息 persistent，broker 重啟後任務不遺失。
// 啟動失敗即回錯，讓呼叫端 fail fast（不會開著一個發不出訊息的 producer）。
func NewProducer(url, queue string) (*Producer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq channel: %w", err)
	}
	if _, err := ch.QueueDeclare(queue, true /*durable*/, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq queue declare: %w", err)
	}
	return &Producer{conn: conn, ch: ch, queue: queue}, nil
}

// Publish 把一筆 TaskMessage 投入 queue（走 default exchange，routing key = queue 名）。
// TaskID 未填時自動補 UUID。
func (p *Producer) Publish(ctx context.Context, msg *TaskMessage) error {
	if msg.TaskID == "" {
		msg.TaskID = uuid.New().String()
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal task: %w", err)
	}
	return p.ch.PublishWithContext(ctx, "" /*default exchange*/, p.queue, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    msg.TaskID,
		Timestamp:    time.Now(),
		Body:         body,
	})
}

// Close 釋放 channel 與連線（§2.4：呼叫端務必 defer）。
func (p *Producer) Close() error {
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
