package routes

import (
	"github.com/anti-projects/its-backend/internal/handler"
	"github.com/anti-projects/its-backend/internal/middleware"
	"github.com/anti-projects/its-backend/internal/model"
	"github.com/anti-projects/its-backend/internal/repository"
	"github.com/anti-projects/its-backend/internal/service"
	"github.com/anti-projects/its-backend/pkg/paseto"
	"github.com/anti-projects/its-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Dependencies holds all handler dependencies for route registration.
type Dependencies struct {
	TokenMaker         *paseto.Maker
	KeyDBToken         redis.UniversalClient
	AuthHandler        *handler.AuthHandler
	UserHandler        *handler.UserHandler
	RBACHandler        *handler.RBACHandler
	JobWorkflowHandler *handler.JobWorkflowHandler
	BusinessService    *service.BusinessService
	AuditRepo          *repository.AuditRepository
	Logger             zerolog.Logger
}

// Register sets up all API routes.
//
// 中介層分層（與 set-usc 一致）：
//   - 全域：TraceID / Recovery / AuditLog / SecurityHeaders / RateLimit / CORS / BodyLimit（見 cmd/api/main.go）
//   - protected group：middleware.Auth（PASETO + KeyDB JTI）
//   - 各路由再視需要疊 RequirePermission / RequireRole / BlockCSAgent
func Register(r *gin.Engine, deps *Dependencies) {
	// Health checks（§13.2 Liveness / Readiness）。
	r.GET("/healthz", func(c *gin.Context) { response.OK(c, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) { response.OK(c, gin.H{"status": "ready"}) })

	v1 := r.Group("/api/v1")

	// Public auth routes。
	v1.POST("/auth/login", middleware.AuthLog(deps.Logger, deps.AuditRepo), deps.AuthHandler.Login)
	v1.POST("/auth/refresh", deps.AuthHandler.Refresh)

	// Protected routes。
	protected := v1.Group("")
	protected.Use(middleware.Auth(deps.TokenMaker, deps.KeyDBToken))

	// Auth（已登入）。
	protected.DELETE("/auth/logout", middleware.AuthLog(deps.Logger, deps.AuditRepo), deps.AuthHandler.Logout)
	protected.GET("/auth/me", deps.AuthHandler.Me)
	protected.PUT("/auth/change-password",
		middleware.AuthLog(deps.Logger, deps.AuditRepo),
		deps.AuthHandler.ChangePassword,
	)

	// Users（admin only — 以 RBAC 權限把關）。
	users := protected.Group("/users")
	users.Use(middleware.RequirePermission("users", "read"))
	users.GET("", deps.UserHandler.List)
	users.GET("/:id", deps.UserHandler.GetByID)

	usersWrite := protected.Group("/users")
	usersWrite.Use(middleware.RequirePermission("users", "write"))
	usersWrite.POST("", deps.UserHandler.Create)
	usersWrite.PUT("/:id", deps.UserHandler.Update)

	usersDelete := protected.Group("/users")
	usersDelete.Use(middleware.RequirePermission("users", "delete"))
	usersDelete.DELETE("/:id", deps.UserHandler.Delete)

	// Roles / Permissions（唯讀）。
	protected.GET("/roles", middleware.RequirePermission("roles", "read"), deps.RBACHandler.ListRoles)
	protected.GET("/permissions", middleware.RequirePermission("permissions", "read"), deps.RBACHandler.ListPermissions)

	// ──────────────────────────────────────────────────────────────
	// Generic CRUD entities（Supabase 式資料驅動 CRUD）
	// ──────────────────────────────────────────────────────────────
	// 新增一張主檔 = 在此 map 加一行 EntityConfig，即自動獲得：
	//   GET /{path}            list（分頁 / ?col= / ?col.ilike= / ?col.gte= / ?col.lte= / ?q= / ?order=）
	//   GET /{path}/:id        detail
	//   POST /{path}           create（cs_agent 被 writeGuard 擋）
	//   PUT /{path}/:id        update
	//   DELETE /{path}/:id     delete（軟刪除）
	//
	// 本 PoC 垂直切片：its_mst_ware_house（倉庫主檔）。
	svc := deps.BusinessService
	genericEntities := map[string]handler.EntityConfig{
		"/ware-houses": {
			NewModel:     func() interface{} { return &model.ItsMstWareHouse{} },
			NewSlice:     func() interface{} { return &[]model.ItsMstWareHouse{} },
			PKColumn:     "id",
			PKType:       "int",
			SearchFields: []string{"ware_house_code", "ware_house_name", "person", "address"},
			ExactFilters: []string{"business_no"},
			DefaultOrder: "id.desc",
		},
	}
	for path, cfg := range genericEntities {
		handler.RegisterGenericCRUD(protected, path, cfg, svc)
	}

	// 全部舊系統業務表（175 張，自動生成於 internal/routes/legacy_entities.go；1:1 舊欄名）。
	// 唯讀（view/_his/_past/log_/ftp_）僅 GET；其餘主檔/biz 具完整 CRUD（cs_agent 寫入仍被 writeGuard 擋）。
	for path, cfg := range legacyEntities() {
		handler.RegisterGenericCRUD(protected, path, cfg, svc)
	}

	// ──────────────────────────────────────────────────────────────
	// 工單 its_biz_job「非 CRUD 工作流」（疊在 /its-biz-job Generic CRUD 之上）
	//   派工 assign → 接受 accept → 完工回報 report → 結算 settle → 簽核 circulation
	// 狀態機 + 多表寫入皆於 service 層 transaction 處理；流轉軌跡寫 its_biz_circulation。
	// ──────────────────────────────────────────────────────────────
	if deps.JobWorkflowHandler != nil {
		jw := deps.JobWorkflowHandler
		al := middleware.AuthLog(deps.Logger, deps.AuditRepo)
		protected.POST("/its-biz-job/:id/assign", al, jw.Assign)
		protected.POST("/its-biz-job/:id/accept", al, jw.Accept)
		protected.POST("/its-biz-job/:id/reject", al, jw.Reject)
		protected.POST("/its-biz-job/:id/report", al, jw.Report)
		protected.POST("/its-biz-job/:id/circulation", al, jw.Circulation)
		protected.POST("/its-biz-job/:id/settle", al, jw.Settle)
		protected.GET("/its-biz-job/:id/circulations", jw.ListCirculations)
	}
}
