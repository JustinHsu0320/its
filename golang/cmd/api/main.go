// Package main — API Server 服務進入點（OSS PoC 垂直切片）。
//
// 架構定位（AGENT_SKILL_BACKEND.md §1.1）：api / scheduler / worker 三角協作。
//
//	┌─────────┐  HTTP  ┌────────────┐
//	│ Browser │───────▶│ api (此檔) │
//	└─────────┘        └─────┬──────┘
//	                         │ GORM(RW/RO) + KeyDB(token)
//	┌───────────┐  AMQP   ┌──┴───────┐  AMQP   ┌────────┐
//	│ scheduler │────────▶│ RabbitMQ │────────▶│ worker │
//	└───────────┘         └──────────┘         └────────┘
//
// 本檔負責：安全中介層組裝、PASETO maker、RW/RO 讀寫分離、bootstrap admin、
// 健康檢查與 Graceful Shutdown。
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"

	"github.com/anti-projects/oss-backend/internal/config"
	"github.com/anti-projects/oss-backend/internal/handler"
	"github.com/anti-projects/oss-backend/internal/keydb"
	"github.com/anti-projects/oss-backend/internal/middleware"
	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/anti-projects/oss-backend/internal/repository"
	"github.com/anti-projects/oss-backend/internal/routes"
	"github.com/anti-projects/oss-backend/internal/service"
	"github.com/anti-projects/oss-backend/pkg/logger"
	"github.com/anti-projects/oss-backend/pkg/paseto"
	"github.com/anti-projects/oss-backend/pkg/response"
)

func main() {
	// §7.2 金鑰管理：所有機敏設定由環境變數載入。
	cfg := config.Load()
	appLogger := logger.New(cfg.AppEnv)
	appLogger.Info().Msg("Starting OSS API Server...")

	// §9.3 遷移安全：啟動時自動 up；失敗僅 Warn 不 Fatal。
	runMigrations(cfg.MigrationSourceURL, cfg.DatabaseURL, appLogger)

	// §9.1 / PG_PERFORMANCE §7,§8：RW/RO 讀寫分離 + 連線池 + PgBouncer 偵測 plugin。
	db, err := initDatabase(cfg, appLogger)
	if err != nil {
		appLogger.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// KeyDB：token / session（§6.2）。jti: / force_logout: 等靠 key prefix 區隔。
	keydbToken, err := keydb.NewClient(keydb.DialOptions{
		Addrs:              cfg.KeyDBAddrs,
		Password:           cfg.KeyDBPassword,
		ClusterMode:        cfg.KeyDBClusterMode,
		TLSEnabled:         cfg.KeyDBTLSEnabled,
		CACertPath:         cfg.KeyDBCACertPath,
		InsecureSkipVerify: cfg.KeyDBTLSInsecureSkipVerify,
	})
	if err != nil {
		appLogger.Fatal().Err(err).Msg("Failed to build KeyDB client")
	}
	if err := keydbToken.Ping(context.Background()).Err(); err != nil {
		appLogger.Fatal().Err(err).Msg("Failed to connect to KeyDB")
	}
	defer keydbToken.Close()

	// §6：PASETO v4 local maker。
	tokenMaker, err := paseto.NewMaker(cfg.PASETOSymmetricKey)
	if err != nil {
		appLogger.Fatal().Err(err).Msg("Failed to create PASETO maker")
	}

	// 分層組裝（§1.1）：repository → service → handler，手動 DI 維持啟動路徑清晰。
	userRepo := repository.NewUserRepository(db)
	rbacRepo := repository.NewRBACRepository(db)
	auditRepo := repository.NewAuditRepository(db, appLogger)
	businessRepo := repository.NewBusinessRepository(db)

	authService := service.NewAuthService(userRepo, rbacRepo, tokenMaker, keydbToken, cfg)
	userService := service.NewUserService(userRepo, cfg)
	rbacService := service.NewRBACService(rbacRepo)
	businessService := service.NewBusinessService(businessRepo)

	// 預設角色 / 權限種子（idempotent）。
	if err := rbacService.SeedDefaults(context.Background()); err != nil {
		appLogger.Warn().Err(err).Msg("RBAC seed failed")
	}
	// 系統無使用者時，用環境變數建立第一個 admin。
	ensureAdminUser(db, cfg, rbacRepo, appLogger)

	// Bootstrap（seed / admin）皆「寫後立刻讀」，必須在 primary 完成；至此才掛上 RO replica。
	registerReadReplica(db, cfg, appLogger)

	// 工單工作流 service（狀態機 + 多表 transaction；用 RW primary db）。
	jobWorkflowService := service.NewJobWorkflowService(db)

	authHandler := handler.NewAuthHandler(authService, cfg)
	userHandler := handler.NewUserHandler(userService)
	rbacHandler := handler.NewRBACHandler(rbacService)
	jobWorkflowHandler := handler.NewJobWorkflowHandler(jobWorkflowService, appLogger)

	// §5 A05：生產環境關閉 gin debug。
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		appLogger.Fatal().Err(err).Msg("Failed to set trusted proxies")
	}

	// 中介層鏈（§3 資安規範；註冊順序即執行順序，安全優先）。
	router.Use(middleware.TraceID())
	router.Use(gin.CustomRecoveryWithWriter(os.Stderr, func(c *gin.Context, recovered interface{}) {
		appLogger.Error().
			Interface("panic", recovered).
			Str("stack", string(debug.Stack())).
			Msg("panic recovered")
		response.InternalError(c, "internal server error")
		c.Abort()
	}))
	router.Use(middleware.AuditLog(appLogger, auditRepo))
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.RateLimit(cfg.APIRateLimitRequests, cfg.APIRateLimitWindow))
	router.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	router.Use(middleware.BodyLimitBytes(cfg.APIBodyLimitBytes))

	routes.Register(router, &routes.Dependencies{
		TokenMaker:         tokenMaker,
		KeyDBToken:         keydbToken,
		AuthHandler:        authHandler,
		UserHandler:        userHandler,
		RBACHandler:        rbacHandler,
		JobWorkflowHandler: jobWorkflowHandler,
		BusinessService:    businessService,
		AuditRepo:          auditRepo,
		Logger:             appLogger,
	})

	// §8.1 請求限制：MaxHeaderBytes + Read/Write/Idle timeouts（防 Slowloris / DoS）。
	srv := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           router,
		MaxHeaderBytes:    cfg.APIMaxHeaderBytes,
		ReadHeaderTimeout: cfg.APIReadHeaderTimeout,
		ReadTimeout:       cfg.APIReadTimeout,
		WriteTimeout:      cfg.APIWriteTimeout,
		IdleTimeout:       cfg.APIIdleTimeout,
	}

	go func() {
		appLogger.Info().Str("port", cfg.APIPort).Msg("API Server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Graceful Shutdown（§13.1）。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info().Msg("Shutting down API server...")
	ctx, cancel := context.WithTimeout(context.Background(), cfg.APIShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		appLogger.Error().Err(err).Msg("Server forced to shutdown")
	}
	appLogger.Info().Msg("API Server stopped")
}

// initDatabase 建立 GORM 連線池並掛上讀寫分離與 PgBouncer 偵測 plugin（§9.1 / PG_PERFORMANCE §7,§8）。
func initDatabase(cfg *config.Config, log zerolog.Logger) (*gorm.DB, error) {
	gormLog := gormlogger.Default
	if cfg.AppEnv == "production" {
		gormLog = gormlogger.Default.LogMode(gormlogger.Silent)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{Logger: gormLog})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(cfg.DBMinConns)
	sqlDB.SetMaxOpenConns(cfg.DBMaxConns)
	sqlDB.SetConnMaxIdleTime(cfg.DBConnMaxIdleTime)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	log.Info().Msg("Database (RW) connected successfully")

	// ⚠️ 讀寫分離（dbresolver）刻意不在此註冊：啟動期的 bootstrap（RBAC seed / admin upsert）
	// 屬「寫後立刻讀」，RO 為 async 複製會讀不到剛寫入的列。改在 main() 完成 bootstrap 後，
	// 再以 registerReadReplica() 掛上 replica；db.Use 為 in-place 變更，既有 repo 會自動套用。

	if err := db.Use(&PgBouncerRetryPlugin{logger: log}); err != nil {
		log.Warn().Err(err).Msg("Failed to register PgBouncer plugin")
	}

	return db, nil
}

// registerReadReplica 在啟動 bootstrap 完成後掛上 RO replica（讀 → replica；寫 → primary）。
//
// 規範對照：PG_PERFORMANCE §8 讀寫分離——RO 為 async 複製，不適用「寫後立刻讀」；
// 因此 RBAC seed / admin upsert 等 bootstrap 必須先於此在 primary 完成。
// db.Use 為 in-place 變更，已建立的 repository 會自動套用此後的讀寫路由。
func registerReadReplica(db *gorm.DB, cfg *config.Config, log zerolog.Logger) {
	if cfg.DatabaseROURL == "" {
		log.Info().Msg("DATABASE_RO_URL empty — read-write splitting disabled (single DB)")
		return
	}
	err := db.Use(
		dbresolver.Register(dbresolver.Config{
			Replicas: []gorm.Dialector{postgres.Open(cfg.DatabaseROURL)},
		}).
			SetMaxIdleConns(cfg.DBMinConns).
			SetMaxOpenConns(cfg.DBMaxConns).
			SetConnMaxIdleTime(cfg.DBConnMaxIdleTime).
			SetConnMaxLifetime(cfg.DBConnMaxLifetime),
	)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to register RO replica")
		return
	}
	log.Info().Msg("Database (RO) replica registered successfully (reads → replica)")
}

// runMigrations 於啟動時套用 migrations 目錄下所有未執行的版本（§9.3）。
func runMigrations(sourceURL, databaseURL string, log zerolog.Logger) {
	m, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		log.Warn().Err(err).Msg("Migration init failed")
		return
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Warn().Err(err).Msg("Migration failed")
	} else {
		log.Info().Msg("Database migrations applied successfully")
	}
}

// ensureAdminUser 在系統沒有任何使用者時，用環境變數建立第一個 admin（§7.1 bcrypt / §3.2 安全預設值）。
func ensureAdminUser(db *gorm.DB, cfg *config.Config, rbacRepo *repository.RBACRepository, log zerolog.Logger) {
	var count int64
	db.Model(&model.AuthUser{}).Count(&count)
	if count > 0 {
		return
	}
	if cfg.AdminPassword == "" {
		log.Warn().Msg("ADMIN_PASSWORD not set, skipping admin user creation")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), cfg.BcryptCost)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to hash admin password")
		return
	}
	admin := &model.AuthUser{
		Email:        cfg.AdminEmail,
		PasswordHash: string(hash),
		DisplayName:  "Admin",
		IsActive:     true,
		// 環境配發之預設密碼，依客戶準則須初次登入強制變更。
		MustChangePassword: true,
	}
	if err := db.Create(admin).Error; err != nil {
		log.Warn().Err(err).Msg("Failed to create admin user")
		return
	}
	if adminRole, err := rbacRepo.FindRoleByName(context.Background(), "admin"); err == nil {
		_ = rbacRepo.AssignRoleToUser(context.Background(), admin.ID, adminRole.ID)
	}
	log.Info().Str("email", cfg.AdminEmail).Msg("Admin user created (must change password on first login)")
}

// ──────────────────────────────────────────────────────────────────────────
// PgBouncerRetryPlugin——把「PgBouncer / driver 連線耗盡」訊息標準化（PG_PERFORMANCE §7.1 / §2.1）。
// 只「偵測並標記」成 ErrPgBouncerPoolExhausted；重試策略留給上層（§13.3）。
// ──────────────────────────────────────────────────────────────────────────
var ErrPgBouncerPoolExhausted = errors.New("pgbouncer pool exhausted")

// PgBouncerRetryPlugin 實作 gorm.Plugin，掛在每個 GORM callback 之後偵測連線池耗盡。
type PgBouncerRetryPlugin struct {
	logger zerolog.Logger
}

func (p *PgBouncerRetryPlugin) Name() string { return "pgbouncer_retry" }

func (p *PgBouncerRetryPlugin) Initialize(db *gorm.DB) error {
	pgLogger := p.logger
	callbacks := []struct{ name, kind string }{
		{"pgbouncer:after_create", "create"},
		{"pgbouncer:after_query", "query"},
		{"pgbouncer:after_update", "update"},
		{"pgbouncer:after_delete", "delete"},
		{"pgbouncer:after_row", "row"},
		{"pgbouncer:after_raw", "raw"},
	}

	callbackFn := func(db *gorm.DB) {
		if db == nil || db.Error == nil {
			return
		}
		errMsg := strings.ToLower(db.Error.Error())
		poolErrors := []string{
			"connection pool", "too many clients", "server conn crashed",
			"no more connections allowed", "connection refused",
			"broken pipe", "connection reset by peer", "driver: bad connection",
		}
		for _, pe := range poolErrors {
			if strings.Contains(errMsg, pe) {
				pgLogger.Error().
					Err(db.Error).
					Str("stack", string(debug.Stack())).
					Msg("PgBouncer pool exhaustion detected")
				db.Error = fmt.Errorf("%w: %v", ErrPgBouncerPoolExhausted, db.Error)
				return
			}
		}
	}

	for _, cb := range callbacks {
		var err error
		switch cb.kind {
		case "create":
			err = db.Callback().Create().After("gorm:create").Register(cb.name, callbackFn)
		case "query":
			err = db.Callback().Query().After("gorm:query").Register(cb.name, callbackFn)
		case "update":
			err = db.Callback().Update().After("gorm:update").Register(cb.name, callbackFn)
		case "delete":
			err = db.Callback().Delete().After("gorm:delete").Register(cb.name, callbackFn)
		case "row":
			err = db.Callback().Row().After("gorm:row").Register(cb.name, callbackFn)
		case "raw":
			err = db.Callback().Raw().After("gorm:raw").Register(cb.name, callbackFn)
		}
		if err != nil {
			return fmt.Errorf("register callback %s: %w", cb.name, err)
		}
	}
	return nil
}
