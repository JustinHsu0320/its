package routes

import (
	"github.com/anti-projects/oss-backend/internal/handler"
	"github.com/anti-projects/oss-backend/internal/middleware"
	"github.com/anti-projects/oss-backend/internal/model"
	"github.com/anti-projects/oss-backend/internal/repository"
	"github.com/anti-projects/oss-backend/internal/service"
	"github.com/anti-projects/oss-backend/pkg/paseto"
	"github.com/anti-projects/oss-backend/pkg/response"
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
//   - 各路由再視需要疊 RequirePermission / RequireRole（業務表 masters:* / 工單 jobs:*）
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
	//   POST /{path}           create（需 masters:write）
	//   PUT /{path}/:id        update（部分更新；需 masters:write）
	//   DELETE /{path}/:id     delete（軟刪除；需 masters:write）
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
	// 唯讀（view/_his/_past/log_/ftp_）僅 GET；其餘主檔/biz 具完整 CRUD。
	// 授權：讀 masters:read、寫 masters:write（見 handler.RegisterGenericCRUD，#1）。
	legacy := legacyEntities()
	// #3：its_biz_job 的 state 由工單工作流（/its-biz-job/:id/{assign,accept,...}）的狀態機獨佔，
	// Generic CRUD 不得直接寫入 state（否則可一步跳到「已結算」繞過流程）。
	if cfg, ok := legacy["/its-biz-job"]; ok {
		cfg.ProtectedFields = append(cfg.ProtectedFields, "state")
		legacy["/its-biz-job"] = cfg
	}
	for path, cfg := range legacy {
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
		// 授權（#1）：工作流寫入動作需 jobs:write、查流轉軌跡需 jobs:read。
		jobsWrite := middleware.RequirePermission("jobs", "write")
		jobsRead := middleware.RequirePermission("jobs", "read")
		protected.POST("/its-biz-job/:id/assign", jobsWrite, al, jw.Assign)
		protected.POST("/its-biz-job/:id/accept", jobsWrite, al, jw.Accept)
		protected.POST("/its-biz-job/:id/reject", jobsWrite, al, jw.Reject)
		protected.POST("/its-biz-job/:id/report", jobsWrite, al, jw.Report)
		protected.POST("/its-biz-job/:id/circulation", jobsWrite, al, jw.Circulation)
		protected.POST("/its-biz-job/:id/settle", jobsWrite, al, jw.Settle)
		protected.POST("/its-biz-job/:id/finance-settle", jobsWrite, al, jw.FinanceSettle)
		protected.POST("/its-biz-job/:id/cancel", jobsWrite, al, jw.Cancel)
		protected.POST("/its-biz-job/:id/confirm-fee", jobsWrite, al, jw.ConfirmFee)
		protected.GET("/its-biz-job/:id/circulations", jobsRead, jw.ListCirculations)
	}
}
