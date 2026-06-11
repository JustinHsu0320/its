package middleware

import (
	"github.com/anti-projects/oss-backend/pkg/response"
	"github.com/gin-gonic/gin"
)

// RequirePermission checks if the user has the required permission (resource:action)。
func RequirePermission(resource, action string) gin.HandlerFunc {
	required := resource + ":" + action
	return func(c *gin.Context) {
		permissions, exists := c.Get("permissions")
		if !exists {
			response.Forbidden(c, "no permissions found")
			c.Abort()
			return
		}
		permList, ok := permissions.([]string)
		if !ok {
			response.Forbidden(c, "invalid permissions format")
			c.Abort()
			return
		}
		for _, p := range permList {
			if p == required {
				c.Next()
				return
			}
		}
		response.Forbidden(c, "insufficient permissions")
		c.Abort()
	}
}

// RequireRole checks if the user has one of the required roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, exists := c.Get("roles")
		if !exists {
			response.Forbidden(c, "no roles found")
			c.Abort()
			return
		}
		roleList, ok := userRoles.([]string)
		if !ok {
			response.Forbidden(c, "invalid roles format")
			c.Abort()
			return
		}
		for _, ur := range roleList {
			for _, r := range roles {
				if ur == r {
					c.Next()
					return
				}
			}
		}
		response.Forbidden(c, "insufficient role")
		c.Abort()
	}
}
