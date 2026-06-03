package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// BodyLimitBytes caps non-multipart request bodies（§8.1：避免過大 body 造成 DoS）。
// multipart/form-data 直接放行，由各上傳 handler 自訂更大的上限。
func BodyLimitBytes(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil {
			c.Next()
			return
		}
		ct := c.GetHeader("Content-Type")
		if strings.HasPrefix(ct, "multipart/form-data") {
			c.Next()
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
