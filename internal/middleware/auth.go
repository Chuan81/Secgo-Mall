package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/Chuan81/secgo-mall/pkg/jwtx"
	"github.com/gin-gonic/gin"
)

// JWTAuth 是一个Gin中间件函数，用于验证请求中的JWT token是否合法
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization") // 从请求头中获取Authorization字段的值
		// 如果Authorization字段为空，返回401 Unauthorized错误
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "missing token"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2) // 将Authorization字段的值按照空格分割成两部分，第一部分应该是"Bearer"，第二部分是实际的JWT token
		// 如果分割后的部分数量不等于2，或者第一部分不是"Bearer"，则返回401 Unauthorized错误
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "invalid token format"})
			return
		}

		claims, err := jwtx.ParseToken(parts[1], config.GlobalConfig.JWT.Secret) // 调用jwtx包中的ParseToken函数，传入JWT token和配置中的JWT签名密钥进行解析
		// 如果解析过程中发生错误，返回401 Unauthorized错误
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "invalid token: " + err.Error()})
			slog.Warn("JWT parse failed", "error", err.Error())
			return
		}

		c.Set("uid", claims.Uid)           // 将解析后的用户ID存储在Gin的上下文中，供后续处理函数使用
		c.Set("username", claims.Username) // 将解析后的用户名存储在Gin的上下文中，供后续处理函数使用
		c.Set("role", claims.Role)         // 将解析后的用户角色存储在Gin的上下文中，供后续处理函数使用

		c.Next() // 继续处理请求，调用下一个中间件或处理函数
	}
}
