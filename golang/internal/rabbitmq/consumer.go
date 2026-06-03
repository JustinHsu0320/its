package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Consumer 以「prefetch + 手動 ack」消費 durable queue，達成 at-least-once。
type Consumer struct {
	conn     *amqp.Connection
	ch       *amqp.Channel
	queue    string
	prefetch int
}

// NewConsumer 連線、開 channel、宣告 durable queue 並設定 QoS prefetch。
//
// prefetch 限制單一 consumer 同時持有的未 ack 訊息數，避免一臺 worker 把整個 queue 吃光
// 而其它 worker 餓死（水平擴充的公平分派）。
func NewConsumer(url, queue string, prefetch int) (*Consumer, error) {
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
	if prefetch <= 0 {
		prefetch = 10
	}
	if err := ch.Qos(prefetch, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("rabbitmq qos: %w", err)
	}
	return &Consumer{conn: conn, ch: ch, queue: queue, prefetch: prefetch}, nil
}

// Consume 阻塞地消費 queue，將每筆訊息交給 handler 處理：
//   - handler 回 nil  → Ack（從 queue 移除）。
//   - handler 回 err  → Nack(requeue=true)，訊息重新入列等重試（at-least-once；handler 須冪等）。
//   - 訊息無法反序列化 → Nack(requeue=false)，視為毒丸丟棄（避免無限循環）。
//
// ctx 取消時優雅結束。channel 被 broker 關閉時回錯，由呼叫端決定是否重連。
func (c *Consumer) Consume(ctx context.Context, handler func(context.Context, *TaskMessage) error) error {
	deliveries, err := c.ch.Consume(c.queue, "" /*auto consumer tag*/, false /*autoAck*/, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("rabbitmq consume: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return errors.New("rabbitmq delivery channel closed")
			}
			var msg TaskMessage
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				// 毒丸：格式錯誤的訊息不 requeue，否則會無限循環。
				_ = d.Nack(false, false)
				continue
			}
			if err := handler(ctx, &msg); err != nil {
				// 處理失敗 → requeue 重試。
				_ = d.Nack(false, true)
				continue
			}
			_ = d.Ack(false)
		}
	}
}

// Close 釋放 channel 與連線（§2.4：呼叫端務必 defer）。
func (c *Consumer) Close() error {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
