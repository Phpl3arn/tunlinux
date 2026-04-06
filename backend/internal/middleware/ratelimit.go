package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimit -IP bazlı rate limiting
func RateLimit() gin.HandlerFunc {
	type Limiter struct {
		limiter  *rate.Limiter
		lastSeen time.Time
	}

	limiters := make(map[string]*Limiter)
	mu := sync.Mutex{}
	
	// Cleanup goroutine - saatlik boşta limiters'ı temizle
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		
		for range ticker.C {
			mu.Lock()
			for ip, limiter := range limiters {
				if time.Since(limiter.lastSeen) > time.Hour {
					delete(limiters, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		limiter, exists := limiters[ip]
		if !exists {
			// 100 req/min limiter (rate=100/60s, burst=20)
			limiter = &Limiter{
				limiter: rate.NewLimiter(rate.Limit(100.0/60.0), 20),
			}
			limiters[ip] = limiter
		}
		limiter.lastSeen = time.Now()
		mu.Unlock()

		if !limiter.limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
