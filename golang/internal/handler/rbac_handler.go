package handler

import (
	"github.com/anti-projects/its-backend/internal/service"
	"github.com/anti-projects/its-backend/pkg/response"
	"github.com/gin-gonic/gin"
)

// RBACHandler handles role / permission read endpoints.
type RBACHandler struct {
	svc *service.RBACService
}

// NewRBACHandler creates a new RBACHandler.
func NewRBACHandler(svc *service.RBACService) *RBACHandler {
	return &RBACHandler{svc: svc}
}

// ListRoles handles GET /roles.
func (h *RBACHandler) ListRoles(c *gin.Context) {
	roles, err := h.svc.ListRoles(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to list roles")
		return
	}
	response.OK(c, roles)
}

// ListPermissions handles GET /permissions.
func (h *RBACHandler) ListPermissions(c *gin.Context) {
	perms, err := h.svc.ListPermissions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to list permissions")
		return
	}
	response.OK(c, perms)
}
