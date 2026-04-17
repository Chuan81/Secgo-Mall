package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/Chuan81/secgo-mall/internal/api/handlers"
	"github.com/Chuan81/secgo-mall/internal/cache"
	"github.com/Chuan81/secgo-mall/internal/middleware"
	"github.com/Chuan81/secgo-mall/internal/mq"
	database "github.com/Chuan81/secgo-mall/internal/repository"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/Chuan81/secgo-mall/pkg/snowflake"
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
	if err := snowflake.Init(1, 1); err != nil {
		slog.Error("failed to init snowflake", "error", err.Error())
		os.Exit(1)
	}
	slog.Info("snowflake initialized", "datacenter", 1, "worker", 1)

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
	protected.Use(middleware.TraceID()) // 使用跟踪ID中间件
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
		// 获取订单详情
		protected.GET("/order/info/:id", handlers.GetOrderDetail)
		// 取消订单
		protected.POST("/order/cancel", handlers.CancelOrder)
		// 管理员退款
		protected.POST("/order/refund", middleware.RequireAdmin(), handlers.RefundOrder)
		// 模拟支付回调
		protected.POST("/pay/callback", handlers.MockPayCallBack)
		// 管理员根据用户ID获取订单列表
		protected.GET("/order/list/:user_id", middleware.RequireAdmin(), handlers.GetOrderByUserID)

		// 商品管理
		protected.GET("/product/info/:id", handlers.GetProductDetail)                          // 商品详情
		protected.PUT("/product/update", middleware.RequireAdmin(), handlers.UpdateProduct)    // 修改商品
		protected.DELETE("/product/delete", middleware.RequireAdmin(), handlers.DeleteProduct) // 删除商品（软删除）

		// 用户
		protected.PUT("/user/password", handlers.UpdatePassword) // 修改密码
	}

	// 注册一个健康检查的路由，用来测试服务是否正常运行
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
			"service": "secgo-mall is up and running",
		})
	})

	addr := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)

	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// goroutine中启动HTTP服务
	go func() {
		slog.Info("Secgo-Mall server starting", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Secgo-Mall server error", "error", err.Error())
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Secgo-Mall server shutting down")

	// 给现有请求最多 5 秒超时完成
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 关闭 HTTP 服务（停止接收新请求，等待已有请求处理完毕）
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "error", err.Error())
	}

	// 关闭数据库连接
	sqlDB, err := database.DB.DB()
	if err == nil {
		sqlDB.Close()
		slog.Info("database connection closed")
	}

	// 关闭 RabbitMQ Channel
	if mq.Channel != nil {
		mq.Channel.Close()
		slog.Info("RabbitMQ channel closed")
	}

	slog.Info("server exited")

	// // 启动服务器，监听在8080端口
	// if err := r.Run(addr); err != nil {
	// 	log.Fatalf("Failed to start server: %v", err)
	// }
}
