package handler

import (
	"errors"
	"net/http"

	"github.com/anti-projects/oss-backend/internal/middleware"
	"github.com/anti-projects/oss-backend/internal/service"
	"github.com/anti-projects/oss-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

// JobWorkflowHandler 提供 its_biz_job 工單的「非 CRUD 工作流」端點（派工/接受/回報/簽核/結算）。
// 路由疊在 Generic CRUD（/its-biz-job）之上：/its-biz-job/:id/{assign,accept,report,circulation,settle}。
type JobWorkflowHandler struct {
	svc    *service.JobWorkflowService
	logger zerolog.Logger
}

// NewJobWorkflowHandler creates a new JobWorkflowHandler.
func NewJobWorkflowHandler(svc *service.JobWorkflowService, logger zerolog.Logger) *JobWorkflowHandler {
	return &JobWorkflowHandler{svc: svc, logger: logger}
}

// actor 取登入者顯示名（fallback user_id）作為操作者，寫入流轉軌跡 / 稽核。
func actor(c *gin.Context) string {
	if n := c.GetString("display_name"); n != "" {
		return n
	}
	return c.GetString("user_id")
}

// respond 統一把 service 結果轉成 API 回應（含狀態機/找不到的錯誤對應）。
func (h *JobWorkflowHandler) respond(c *gin.Context, job any, err error) {
	if err != nil {
		var inv *service.ErrInvalidTransition
		switch {
		case errors.As(err, &inv):
			response.Err(c, http.StatusConflict, inv.Error()) // 409：狀態不允許
		case errors.Is(err, gorm.ErrRecordNotFound):
			response.NotFound(c, "工單不存在")
		default:
			h.logger.Error().Err(err).Msg("job workflow failed")
			response.InternalError(c, "工單工作流處理失敗")
		}
		return
	}
	middleware.SetAuditMeta(c, "its_biz_job", c.Param("id"))
	middleware.SetAfterSnapshot(c, job)
	response.OK(c, job)
}

// Assign 派工 POST /its-biz-job/:id/assign
func (h *JobWorkflowHandler) Assign(c *gin.Context) {
	var in service.AssignInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.svc.Assign(c.Request.Context(), c.Param("id"), in, actor(c))
	h.respond(c, job, err)
}

// Accept 接受 POST /its-biz-job/:id/accept
func (h *JobWorkflowHandler) Accept(c *gin.Context) {
	var body struct {
		Content string `json:"content"`
	}
	_ = c.ShouldBindJSON(&body)
	job, err := h.svc.Accept(c.Request.Context(), c.Param("id"), actor(c), body.Content)
	h.respond(c, job, err)
}

// Reject 拒接 POST /its-biz-job/:id/reject
func (h *JobWorkflowHandler) Reject(c *gin.Context) {
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	job, err := h.svc.Reject(c.Request.Context(), c.Param("id"), actor(c), body.Reason)
	h.respond(c, job, err)
}

// Report 完工回報 POST /its-biz-job/:id/report
func (h *JobWorkflowHandler) Report(c *gin.Context) {
	var in service.ReportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.svc.Report(c.Request.Context(), c.Param("id"), in, actor(c))
	h.respond(c, job, err)
}

// Circulation 簽核 POST /its-biz-job/:id/circulation  body: {"decision":"approve|reject","content":"..."}
func (h *JobWorkflowHandler) Circulation(c *gin.Context) {
	var body struct {
		Decision string `json:"decision" binding:"required,oneof=approve reject"`
		Content  string `json:"content"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.svc.Decide(c.Request.Context(), c.Param("id"), actor(c), body.Decision == "approve", body.Content)
	h.respond(c, job, err)
}

// Settle 結算 POST /its-biz-job/:id/settle
func (h *JobWorkflowHandler) Settle(c *gin.Context) {
	var in service.SettleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.svc.Settle(c.Request.Context(), c.Param("id"), in, actor(c))
	h.respond(c, job, err)
}

// FinanceSettle 財務結算 POST /its-biz-job/:id/finance-settle  body: {"content":"..."}
func (h *JobWorkflowHandler) FinanceSettle(c *gin.Context) {
	var body struct {
		Content string `json:"content"`
	}
	_ = c.ShouldBindJSON(&body)
	job, err := h.svc.FinanceSettle(c.Request.Context(), c.Param("id"), actor(c), body.Content)
	h.respond(c, job, err)
}

// Cancel 作廢 POST /its-biz-job/:id/cancel  body: {"reason":"..."}
func (h *JobWorkflowHandler) Cancel(c *gin.Context) {
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	job, err := h.svc.Cancel(c.Request.Context(), c.Param("id"), actor(c), body.Reason)
	h.respond(c, job, err)
}

// ConfirmFee 費用確認 POST /its-biz-job/:id/confirm-fee  body: {"decision":"confirm|reject","content":"..."}
func (h *JobWorkflowHandler) ConfirmFee(c *gin.Context) {
	var body struct {
		Decision string `json:"decision" binding:"required,oneof=confirm reject"`
		Content  string `json:"content"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	job, err := h.svc.ConfirmFee(c.Request.Context(), c.Param("id"), actor(c), body.Decision == "confirm", body.Content)
	h.respond(c, job, err)
}

// ListCirculations 流轉軌跡（時間軸）GET /its-biz-job/:id/circulations?jobcode=...
// 注意：流轉表以 jobcode 關聯，故需帶 jobcode（前端從工單詳情取得）。
func (h *JobWorkflowHandler) ListCirculations(c *gin.Context) {
	jobcode := c.Query("jobcode")
	if jobcode == "" {
		response.BadRequest(c, "需帶 jobcode 查詢參數")
		return
	}
	rows, err := h.svc.ListCirculations(c.Request.Context(), jobcode)
	if err != nil {
		response.InternalError(c, "讀取流轉軌跡失敗")
		return
	}
	response.OK(c, rows)
}
