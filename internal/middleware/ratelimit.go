package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Chuan81/secgo-mall/internal/cache"
	"github.com/gin-gonic/gin"
)

// RateLimit 限流中间件
// 使用 Redis INCR + EXPIRE 实现滑动窗口限流
// 参数 limit: 每秒最多允许的请求次数
func RateLimit(limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从JWT上下文中获取用户ID
		uid, exists := c.Get("uid")
		if !exists {
			// uid不存在时直接放行（JWTAuth会在后续进行拦截）
			c.Next()
			return
		}

		// 生成Redis Key: ratelimit:user:{uid}
		// 每个用户对所有秒杀活动都有一个独立的限流计数器
		key := fmt.Sprintf("ratelimit:user:%v", uid)

		// 原子递增 INCR(避免多并发竞争)
		count, err := cache.Rdb.Incr(c.Request.Context(), key).Result()
		if err != nil {
			// Redis报错时fail open(放行请求，不阻塞服务)
			c.Next()
			return
		}

		// 第一次访问设置TTL为1秒(每秒清零)
		if count == 1 {
			cache.Rdb.Expire(c.Request.Context(), key, time.Second)
		}

		// 超过限制，拦截请求
		if count > int64(limit) {
			// 超出限流阈
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":    429,
				"message": "too many requests, please try again later",
			})

			// 限流触发输出日志提醒
			slog.Warn("rate limit triggered",
				"uid", uid,
				"key", key,
				"count", count,
			)

			return
		}

		c.Next()
	}
}
