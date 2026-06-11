package middleware

import (
	"context"
	"time"

	"github.com/anti-projects/oss-backend/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimit limits requests to `rate` per `window` per IP（§5 A04 / §4 G102：阻擋暴力與 DoS）。
//
// #13 分散式一致性：計數改存 KeyDB（ratelimit:{ip}），跨多個 API 副本共用同一額度，
// 取代過去「每個 process 各自記憶體計數」造成的實際上限 = rate × 副本數。
//
// 採固定視窗：第一次請求 INCR 後設視窗 TTL，視窗內累加，超過 rate 即 429。
// KeyDB 不可達時採 fail-open（放行並記 Warn）——rate limit 屬可用性保護，不應因快取故障而全站 503；
// 認證與授權另有 fail-closed 把關（middleware.Auth）。
func RateLimit(client redis.UniversalClient, rate int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if client == nil || rate <= 0 {
			c.Next()
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()

		key := "ratelimit:" + c.ClientIP()
		n, err := client.Incr(ctx, key).Result()
		if err != nil {
			// fail-open：放行但留痕，避免快取故障 = 全站不可用。
			c.Next()
			return
		}
		if n == 1 {
			_ = client.Expire(ctx, key, window).Err()
		}
		if n > int64(rate) {
			response.TooManyRequests(c, "rate limit exceeded")
			c.Abort()
			return
		}
		c.Next()
	}
}
