package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/Chuan81/secgo-mall/internal/api/handlers"
	"github.com/Chuan81/secgo-mall/internal/cache"
	"github.com/Chuan81/secgo-mall/internal/middleware"
	"github.com/Chuan81/secgo-mall/internal/mq"
	database "github.com/Chuan81/secgo-mall/internal/repository"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 初始化slog
	// 设置默认日志处理器为 JSON 格式，输出到标准输出
	// 设置日志级别为 INFO
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	slog.Info("starting server", "port", config.GlobalConfig.Server.Port)

	// 初始化数据库连接
	database.InitMySQL()

	// 初始化Redis连接
	cache.InitRedis()

	// 初始化RabbitMQ并启动消费者
	mq.InitRabbitMQ()
	mq.StartConsumer()
	mq.SetDB(database.DB)

	// 定时任务：每分钟扫一次超时未付款订单并取消
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		for range ticker.C {
			// 定时任务：每分钟扫一次超时未付款订单并取消
			service.TimeoutCancelJob()
		}
	}()

	// 使用全局配置设置Gin的运行模式
	gin.SetMode(config.GlobalConfig.Server.Mode)

	// 创建一个带默认中间件(Logger 和 Recovery) 的路由器
	r := gin.Default()

	// 无需鉴权的公共路由
	r.POST("/api/user/register", handlers.Register)
	r.POST("/api/user/login", handlers.Login)

	// 需要鉴权的私有路由
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth()) // 使用JWT鉴权中间件
	{
		// 在这里定义需要鉴权的路由
		protected.GET("/user/info", func(c *gin.Context) {
			uid, _ := c.Get("uid")
			username, _ := c.Get("username")
			role, _ := c.Get("role")
			response.Sucess(c, gin.H{
				"uid":      uid,
				"username": username,
				"role":     role,
			})
		})

		// 获取商品列表
		protected.GET("/product/list", handlers.GetProductList)
		// 管理员创建商品
		protected.POST("/product/create", middleware.RequireAdmin(), handlers.CreateProduct)

		// 下单
		// 抢购接口限流：每秒最多5次
		protected.POST("/seckill/purchase", middleware.RateLimit(5), handlers.SeckillPurchase)
		// 获取用户现在可以参加的秒杀活动列表
		protected.GET("/seckill/list/active", handlers.GetActiveSeckillList)
		// 获取历史秒杀活动列表
		protected.GET("/seckill/list/all", handlers.GetAllSeckillList)
		// 管理员创建秒杀活动
		protected.POST("/seckill/create", middleware.RequireAdmin(), handlers.CreateSeckill)

		// 用户获取名下订单列表
		protected.GET("/order/list", handlers.GetOrderList)
		// 取消订单
		protected.POST("/order/cancel", handlers.CancelOrder)
		// 管理员退款
		protected.POST("/order/refund", middleware.RequireAdmin(), handlers.RefundOrder)
		// 模拟支付回调
		protected.POST("/pay/callback", handlers.MockPayCallBack)
		// 管理员根据用户ID获取订单列表
		protected.GET("/order/list/:user_id", middleware.RequireAdmin(), handlers.GetOrderByUserID)
	}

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
