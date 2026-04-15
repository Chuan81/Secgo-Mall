package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireAdmin 是一个Gin中间件函数，用于验证当前登录用户是否具有管理员权限
// 如果用户不是admin,返回403Forbidden
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "admin permission required",
			})
			return
		}
		c.Next()
	}
}
