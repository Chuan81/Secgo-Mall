package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建一个带默认中间件(Logger 和 Recovery) 的路由器
	r := gin.Default()

	// 注册一个健康检查的路由，用来测试服务是否正常运行
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"massage": "pong",
			"service": "secgo-mall is up and running",
		})
	})

	log.Println("Starting Secgo-Mall server on :8080")

	// 启动服务器，监听在8080端口
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
