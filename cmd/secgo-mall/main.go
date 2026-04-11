package main

import (
	"fmt"
	"log"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/Chuan81/secgo-mall/internal/api/handlers"
	database "github.com/Chuan81/secgo-mall/internal/repository"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 初始化数据库连接
	database.InitMySQL()

	// 使用全局配置设置Gin的运行模式
	gin.SetMode(config.GlobalConfig.Server.Mode)

	// 创建一个带默认中间件(Logger 和 Recovery) 的路由器
	r := gin.Default()

	// 注册API路由
	r.POST("/api/user/register", handlers.Register)
	r.POST("/api/user/login", handlers.Login)

	// 注册一个健康检查的路由，用来测试服务是否正常运行
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
			"service": "secgo-mall is up and running",
		})
	})

	addr := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	log.Printf("Starting Secgo-Mall server on %s\n", addr)

	// 启动服务器，监听在8080端口
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
