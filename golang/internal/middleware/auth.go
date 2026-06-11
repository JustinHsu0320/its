package middleware

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/anti-projects/oss-backend/pkg/paseto"
	"github.com/anti-projects/oss-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const forceLogoutKeyPrefix = "force_logout:"

// ForceLogoutKey returns the KeyDB key used to record a force-logout event for a user.
func ForceLogoutKey(userID string) string {
	return forceLogoutKeyPrefix + userID
}

// Auth validates the PASETO access token and verifies the JTI still exists in KeyDB.
//
// 規範對照：AGENT_SKILL_BACKEND.md §6.2——token 黑名單 / 即時撤銷。
// KeyDB 無法連線時採 fail-closed（回 401），避免「快取掛了 = 全部放行」的安全破口。
func Auth(tokenMaker *paseto.Maker, keydbToken redis.UniversalClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			response.Unauthorized(c, "invalid authorization format")
			c.Abort()
			return
		}

		payload, err := tokenMaker.VerifyToken(parts[1])
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		// #2：受保護 API 只接受 access token；refresh token（長效）不得直接存取。
		if payload.Type != paseto.TokenTypeAccess {
			response.Unauthorized(c, "invalid token type")
			c.Abort()
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		// JTI 必須仍存在於 KeyDB（未 TTL 過期、未登出）。
		jtiKey := "jti:" + payload.JTI
		val, err := keydbToken.Get(ctx, jtiKey).Result()
		if err == redis.Nil || val != "active" {
			response.Unauthorized(c, "token has been revoked or expired")
			c.Abort()
			return
		}
		if err != nil {
			// KeyDB 不可達 → fail-closed。
			response.Unauthorized(c, "unable to verify token session")
			c.Abort()
			return
		}

		// 管理者強制登出：若 force_logout:{user_id} 的時戳 >= token 發證時間，視為作廢。
		if raw, err := keydbToken.Get(ctx, ForceLogoutKey(payload.UserID)).Result(); err == nil && raw != "" {
			if revokedAt, parseErr := strconv.ParseInt(raw, 10, 64); parseErr == nil && payload.IssuedAt <= revokedAt {
				response.Unauthorized(c, "session forcibly terminated by administrator")
				c.Abort()
				return
			}
		}

		// #6：尚未完成初次強制改密的帳號，只允許呼叫改密 / 登出 / 查身分；其餘一律 403。
		// 把「強制改密」由前端提示提升為 server 端強制力。
		if payload.MustChange && !mustChangeAllowed(c.FullPath()) {
			response.Forbidden(c, "must change password before continuing")
			c.Abort()
			return
		}

		c.Set("user_id", payload.UserID)
		c.Set("display_name", payload.DisplayName)
		c.Set("email", payload.Email)
		c.Set("roles", payload.Roles)
		c.Set("permissions", payload.Permissions)
		c.Set("jti", payload.JTI)
		c.Set("sid", payload.SID)
		c.Set("expired_at", payload.ExpiredAt)
		c.Next()
	}
}

// mustChangeAllowed 列出「強制改密」狀態下仍可呼叫的路由（#6）。
func mustChangeAllowed(fullPath string) bool {
	switch fullPath {
	case "/api/v1/auth/change-password", "/api/v1/auth/logout", "/api/v1/auth/me":
		return true
	default:
		return false
	}
}
