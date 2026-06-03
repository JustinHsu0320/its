package handler

import (
	"strconv"

	"github.com/anti-projects/its-backend/internal/dto"
	"github.com/anti-projects/its-backend/internal/middleware"
	"github.com/anti-projects/its-backend/internal/service"
	"github.com/anti-projects/its-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// UserHandler handles user-management endpoints (admin only)。
type UserHandler struct {
	svc *service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// List handles GET /users.
func (h *UserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("q")
	users, total, err := h.svc.List(c.Request.Context(), keyword, page, pageSize)
	if err != nil {
		response.InternalError(c, "failed to list users")
		return
	}
	response.OKWithMeta(c, users, &response.PageMeta{Page: page, PageSize: pageSize, Total: total})
}

// GetByID handles GET /users/:id.
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	u, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.NotFound(c, "user not found")
		return
	}
	response.OK(c, u)
}

// Create handles POST /users.
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	u, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.InternalError(c, "failed to create user")
		return
	}
	middleware.SetAfterSnapshot(c, u)
	middleware.SetAuditMeta(c, "auth_user", u.ID.String())
	response.Created(c, u)
}

// Update handles PUT /users/:id.
func (h *UserHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	u, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		response.InternalError(c, "failed to update user")
		return
	}
	middleware.SetAfterSnapshot(c, u)
	middleware.SetAuditMeta(c, "auth_user", u.ID.String())
	response.OK(c, u)
}

// Delete handles DELETE /users/:id.
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		response.InternalError(c, "failed to delete user")
		return
	}
	middleware.SetAuditMeta(c, "auth_user", id.String())
	response.OK(c, gin.H{"message": "deleted"})
}
