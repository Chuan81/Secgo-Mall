package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceId := uuid.New().String()
		c.Set("trace_id", traceId)

		// 将 trace_id 注入响应头，方便排查
		c.Header("X-Trace-ID", traceId)

		c.Next()
	}
}
