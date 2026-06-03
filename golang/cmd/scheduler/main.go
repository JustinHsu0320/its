// Package main — Scheduler 服務進入點（產生任務、投遞 RabbitMQ）。
//
// 架構定位（AGENT_SKILL_BACKEND.md §1.1）：
//
//	┌───────────┐  AMQP   ┌──────────┐  AMQP   ┌────────┐
//	│ scheduler │────────▶│ RabbitMQ │────────▶│ worker │
//	│  (此檔)    │         │ its:tasks│         │        │
//	└─────┬─────┘         └──────────┘         └────────┘
//	      │ schedule_log
//	      ▼
//	  PostgreSQL(RW)
//
// 本 PoC：每分鐘投遞一筆 WAREHOUSE_HEARTBEAT 示範任務，並寫 schedule_log。
// 對應 set-usc cmd/scheduler 的 SFTP/Mail/Report 排程，只是 sink 改為 RabbitMQ。
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anti-projects/its-backend/internal/config"
	"github.com/anti-projects/its-backend/internal/rabbitmq"
	"github.com/anti-projects/its-backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.AppEnv)
	log.Info().Msg("Starting ITS Scheduler...")

	// PostgreSQL（RW）—— 只寫 schedule_log，pool 設小即可（PG_PERFORMANCE §7）。
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("parse database url")
	}
	poolCfg.MaxConns = int32(cfg.SchedulerDBMaxConns)
	poolCfg.MinConns = int32(cfg.SchedulerDBMinConns)
	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		log.Fatal().Err(err).Msg("connect database")
	}
	defer pool.Close()

	// RabbitMQ Producer（任務投遞端）。
	producer, err := rabbitmq.NewProducer(cfg.RabbitMQURL, cfg.RabbitMQQueue)
	if err != nil {
		log.Fatal().Err(err).Msg("connect rabbitmq producer")
	}
	defer producer.Close()

	// Cron（5 欄位；WithChain(Recover) 讓單一 job panic 不會打掛排程主迴圈）。
	c := cron.New(
		cron.WithParser(cron.NewParser(cron.Minute|cron.Hour|cron.Dom|cron.Month|cron.Dow)),
		cron.WithChain(cron.Recover(zerologCronLogger{log: log})),
	)

	_, err = c.AddFunc(cfg.CronDemoTask, func() {
		// §2.2 Context：cron 觸發無上游 context，用 WithTimeout 限制單次 tick。
		ctx, cancel := context.WithTimeout(context.Background(), cfg.SchedulerTaskTimeout)
		defer cancel()

		logID := startScheduleLog(ctx, pool, "warehouse_heartbeat", log)

		msg := &rabbitmq.TaskMessage{
			TaskID: uuid.New().String(),
			System: "WAREHOUSE_HEARTBEAT",
			Payload: map[string]interface{}{
				"business_no": cfg.DefaultBusinessNo,
				"note":        "scheduled heartbeat: worker should count ware_houses",
			},
		}
		if err := producer.Publish(ctx, msg); err != nil {
			log.Error().Err(err).Msg("publish demo task failed")
			completeScheduleLog(ctx, pool, logID, "failed", "", err.Error(), log)
			return
		}
		log.Info().Str("taskId", msg.TaskID).Str("system", msg.System).Msg("published demo task")
		completeScheduleLog(ctx, pool, logID, "success", "demo task published", "", log)
	})
	if err != nil {
		log.Fatal().Err(err).Msg("add demo cron")
	}

	c.Start()
	log.Info().Str("demo_schedule", cfg.CronDemoTask).Msg("Scheduler started")

	// Graceful Shutdown（§13.1）。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down scheduler...")
	<-c.Stop().Done()
	log.Info().Msg("Scheduler stopped")
}

// startScheduleLog 於每次 cron 觸發開始時插入一筆 running 紀錄（§9.2 參數化 SQL）。
func startScheduleLog(ctx context.Context, pool *pgxpool.Pool, name string, log zerolog.Logger) string {
	id := uuid.New().String()
	_, err := pool.Exec(ctx, `
		INSERT INTO public.schedule_log (id, schedule_name, started_at, status)
		VALUES ($1, $2, $3, $4)`,
		id, name, time.Now(), "running",
	)
	if err != nil {
		log.Error().Err(err).Msg("write schedule log failed")
	}
	return id
}

// completeScheduleLog 更新排程紀錄狀態（§9.2 / §10.3）。
func completeScheduleLog(ctx context.Context, pool *pgxpool.Pool, id, status, message, errorDetail string, log zerolog.Logger) {
	_, err := pool.Exec(ctx, `
		UPDATE public.schedule_log SET
			status = $1, completed_at = $2, message = $3, error_detail = $4
		WHERE id = $5`,
		status, time.Now(), message, errorDetail, id,
	)
	if err != nil {
		log.Error().Err(err).Msg("update schedule log failed")
	}
}

// zerologCronLogger 把 robfig/cron 的 Logger interface 轉接到 zerolog（§10.1）。
type zerologCronLogger struct{ log zerolog.Logger }

func (z zerologCronLogger) Info(msg string, keysAndValues ...interface{}) {
	z.log.Debug().Str("source", "cron").Msg(msg)
}

func (z zerologCronLogger) Error(err error, msg string, keysAndValues ...interface{}) {
	z.log.Error().Err(err).Str("source", "cron").Msg(msg)
}
