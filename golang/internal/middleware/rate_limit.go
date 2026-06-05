package middleware

import (
	"sync"
	"time"

	"github.com/anti-projects/oss-backend/pkg/response"
	"github.com/gin-gonic/gin"
)

type rateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     int
	window   time.Duration
}

type visitor struct {
	count   int
	resetAt time.Time
}

// RateLimit limits requests to `rate` per `window` per IP（§5 A04 / §4 G102：阻擋暴力與 DoS）。
func RateLimit(rate int, window time.Duration) gin.HandlerFunc {
	rl := &rateLimiter{
		visitors: make(map[string]*visitor),
		rate:     rate,
		window:   window,
	}

	// Cleanup goroutine（§2.3：背景 goroutine，無共享可變狀態以外的依賴）。
	go func() {
		for {
			time.Sleep(window)
			rl.mu.Lock()
			now := time.Now()
			for ip, v := range rl.visitors {
				if now.After(v.resetAt) {
					delete(rl.visitors, ip)
				}
			}
			rl.mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		rl.mu.Lock()
		v, exists := rl.visitors[ip]
		if !exists || time.Now().After(v.resetAt) {
			rl.visitors[ip] = &visitor{count: 1, resetAt: time.Now().Add(window)}
			rl.mu.Unlock()
			c.Next()
			return
		}

		v.count++
		if v.count > rl.rate {
			rl.mu.Unlock()
			response.TooManyRequests(c, "rate limit exceeded")
			c.Abort()
			return
		}
		rl.mu.Unlock()
		c.Next()
	}
}
