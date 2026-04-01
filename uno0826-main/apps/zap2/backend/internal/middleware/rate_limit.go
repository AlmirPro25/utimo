package middleware

import (
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateBucket struct {
	Count      int
	WindowFrom time.Time
}

type memoryRateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	data   map[string]rateBucket
}

func newMemoryRateLimiter(limit int, window time.Duration) *memoryRateLimiter {
	return &memoryRateLimiter{
		limit:  limit,
		window: window,
		data:   make(map[string]rateBucket),
	}
}

func (r *memoryRateLimiter) allow(key string) bool {
	now := time.Now()

	r.mu.Lock()
	defer r.mu.Unlock()

	bucket, ok := r.data[key]
	if !ok || now.Sub(bucket.WindowFrom) >= r.window {
		r.data[key] = rateBucket{Count: 1, WindowFrom: now}
		return true
	}

	if bucket.Count >= r.limit {
		return false
	}

	bucket.Count++
	r.data[key] = bucket
	return true
}

func RateLimitFromEnv() gin.HandlerFunc {
	limit := 120
	windowSec := 60

	if raw := os.Getenv("RATE_LIMIT_REQUESTS"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			limit = v
		}
	}
	if raw := os.Getenv("RATE_LIMIT_WINDOW_SECONDS"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			windowSec = v
		}
	}

	limiter := newMemoryRateLimiter(limit, time.Duration(windowSec)*time.Second)

	return func(c *gin.Context) {
		if c.Request.URL.Path == "/healthz" {
			c.Next()
			return
		}

		key := c.ClientIP()
		if !limiter.allow(key) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit excedido"})
			return
		}

		c.Next()
	}
}
