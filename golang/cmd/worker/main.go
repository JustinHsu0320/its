// Package main — Worker 服務進入點（消費 RabbitMQ 任務）。
//
// 架構定位（AGENT_SKILL_BACKEND.md §1.1）：scheduler / API 投遞 → RabbitMQ → 本 worker 消費。
//
// At-least-once（§13）：handler 成功才 Ack；失敗 Nack(requeue) 留待重試，
// 故 handler 必須冪等。本 PoC 的示範任務 WAREHOUSE_HEARTBEAT 只讀不寫，天然冪等。
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/anti-projects/oss-backend/internal/config"
	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/anti-projects/oss-backend/internal/rabbitmq"
	"github.com/anti-projects/oss-backend/internal/repository"
	"github.com/anti-projects/oss-backend/internal/service"
	"github.com/anti-projects/oss-backend/pkg/logger"
	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.AppEnv)
	log.Info().Str("workerId", cfg.WorkerID).Msg("Starting OSS Worker...")

	// §2.2 可取消 context：收到 SIGINT/SIGTERM 後 cancel，讓 Consume 立即解除阻塞。
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Info().Msg("Shutdown signal received")
		cancel()
	}()

	// GORM（worker 走 RW；示範任務需查 its_mst_ware_house 筆數）。
	gormLog := gormlogger.Default
	if cfg.AppEnv == "production" {
		gormLog = gormlogger.Default.LogMode(gormlogger.Silent)
	}
	gormDB, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{Logger: gormLog})
	if err != nil {
		log.Fatal().Err(err).Msg("connect database")
	}
	if sqlDB, err := gormDB.DB(); err == nil {
		sqlDB.SetMaxIdleConns(cfg.DBMinConns)
		sqlDB.SetMaxOpenConns(cfg.DBMaxConns)
		sqlDB.SetConnMaxIdleTime(cfg.DBConnMaxIdleTime)
		sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	}
	businessService := service.NewBusinessService(repository.NewBusinessRepository(gormDB))

	// RabbitMQ Consumer（prefetch 公平分派）。
	consumer, err := rabbitmq.NewConsumer(cfg.RabbitMQURL, cfg.RabbitMQQueue, cfg.RabbitMQPrefetch)
	if err != nil {
		log.Fatal().Err(err).Msg("connect rabbitmq consumer")
	}
	defer consumer.Close()

	log.Info().Str("queue", cfg.RabbitMQQueue).Msg("Worker ready, consuming tasks...")

	// Consume 阻塞至 ctx 取消；handler 回 nil→Ack、回 err→Nack(requeue)。
	err = consumer.Consume(ctx, func(ctx context.Context, msg *rabbitmq.TaskMessage) error {
		return dispatch(ctx, log, businessService, msg)
	})
	if err != nil && ctx.Err() == nil {
		log.Error().Err(err).Msg("consumer stopped unexpectedly")
	}
	log.Info().Msg("Worker stopped")
}

// dispatch 依 TaskMessage.System 分派處理器（對應 set-usc worker 的 switch-on-System）。
func dispatch(ctx context.Context, log zerolog.Logger, biz *service.BusinessService, msg *rabbitmq.TaskMessage) error {
	log.Info().Str("taskId", msg.TaskID).Str("system", msg.System).Msg("received task")

	switch msg.System {
	case "WAREHOUSE_HEARTBEAT":
		// 示範：worker 透過 service 層查 its_mst_ware_house 筆數，證明 queue → worker → DB 串通。
		count, err := biz.Count(ctx, &model.ItsMstWareHouse{})
		if err != nil {
			return err
		}
		log.Info().
			Str("taskId", msg.TaskID).
			Int64("ware_house_count", count).
			Msg("WAREHOUSE_HEARTBEAT processed")
		return nil
	default:
		// 未知 System：不視為錯誤（避免毒丸 requeue 無限循環），記 Warn 後 Ack。
		log.Warn().Str("system", msg.System).Msg("unknown task system; acking")
		return nil
	}
}
