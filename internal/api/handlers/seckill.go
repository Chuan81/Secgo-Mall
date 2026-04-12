package handlers

import (
	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/gin-gonic/gin"
)

// CreateSeckill 创建秒杀活动
func CreateSeckill(c *gin.Context) {
	var req dto.CreateSeckillRequest

	// 绑定请求参数到DTO结构体，并进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request parameters: "+err.Error())
		return
	}

	// 调用服务层的创建秒杀活动逻辑
	seckill, err := service.CreateSeckill(&req)
	if err != nil {
		response.Fail(c, 500, "create seckill failed: "+err.Error())
		return
	}

	// 创建成功，返回秒杀活动信息
	response.Sucess(c, seckill)
}

// GetActiveSeckillList 获取活跃的秒杀活动列表
func GetActiveSeckillList(c *gin.Context) {
	// 调用服务层的获取活跃秒杀活动列表逻辑
	activeSeckillList, err := service.GetActiveSeckillList()
	if err != nil {
		response.Fail(c, 500, "failed to get active seckill list")
		return
	}

	// 获取成功，返回秒杀活动列表
	response.Sucess(c, activeSeckillList)
}

// GetAllSeckillList 获取所有的秒杀活动列表
func GetAllSeckillList(c *gin.Context) {
	// 调用服务层的获取所有秒杀活动列表逻辑
	allSeckillList, err := service.GetAllSeckillList()
	if err != nil {
		response.Fail(c, 500, "failed to get all seckill list")
		return
	}

	// 获取成功，返回秒杀活动列表
	response.Sucess(c, allSeckillList)
}

// SeckillPurchase 秒杀活动下单
func SeckillPurchase(c *gin.Context) {
	var req dto.SeckillPurchaseRequest

	// 绑定请求参数到DTO结构体，并进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid parameters")
		return
	}

	uid, _ := c.Get("uid") // 获取下单用户的UID

	// 调用服务层的秒杀活动下单逻辑
	code, err := service.SeckillPurchase(req.SeckillID, uid.(uint))
	if err != nil {
		response.Fail(c, code, "seckill purchase failed: "+err.Error())
		return
	}

	// 下单成功，返回处理中信息
	response.Sucess(c, gin.H{"message": "purchase success, order is being processed"})
}
