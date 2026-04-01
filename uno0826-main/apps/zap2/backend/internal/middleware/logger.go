package middleware

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

type logEntry struct {
	Timestamp string `json:"timestamp"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
	LatencyMS int64  `json:"latencyMs"`
	ClientIP  string `json:"clientIp"`
	RequestID string `json:"requestId"`
}

func StructuredLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		requestID, _ := c.Get(RequestIDKey)
		entry := logEntry{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
			Status:    c.Writer.Status(),
			LatencyMS: time.Since(start).Milliseconds(),
			ClientIP:  c.ClientIP(),
			RequestID: toString(requestID),
		}

		data, err := json.Marshal(entry)
		if err != nil {
			log.Printf("{\"level\":\"error\",\"msg\":\"failed_to_marshal_log\",\"error\":%q}", err.Error())
			return
		}

		log.Printf("%s", data)
	}
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
