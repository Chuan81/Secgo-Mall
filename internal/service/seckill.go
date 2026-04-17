package service

import (
	"errors"
	"log/slog"
	"time"

	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/cache"
	"github.com/Chuan81/secgo-mall/internal/model"
	"github.com/Chuan81/secgo-mall/internal/mq"
	"github.com/Chuan81/secgo-mall/internal/repository"
)

// CreateSeckill 创建秒杀活动
func CreateSeckill(req *dto.CreateSeckillRequest) (*model.Seckill, error) {
	// 校验商品是否存在
	_, err := repository.GetProductByID(req.ProductID)
	if err != nil {
		return nil, errors.New("product not found")
	}

	// 根据时间自动设置状态
	now := time.Now()
	startTime := time.Unix(req.StartTime, 0)
	endTime := time.Unix(req.EndTime, 0)

	var status int
	if now.Before(startTime) {
		status = 0 // 未开始
	} else if now.After(endTime) {
		status = 2 // 已结束
	} else {
		status = 1 // 进行中
	}

	// 创建秒杀活动
	seckill := &model.Seckill{
		ProductId: req.ProductID,
		Name:      req.Name,
		Price:     req.Price,
		Stock:     req.Stock,
		StartTime: time.Unix(req.StartTime, 0),
		EndTime:   time.Unix(req.EndTime, 0),
		Status:    status, // 未开始
	}

	if err := repository.CreateSeckill(seckill); err != nil {
		return nil, err
	}

	// Redis库存预热
	cache.PreloadStock(seckill.SeckillId, seckill.Stock)

	return seckill, nil
}

// GetActiveSeckillList 获取活跃的秒杀活动列表
func GetActiveSeckillList() ([]*model.Seckill, error) {
	return repository.GetActiveSeckillList()
}

// GetAllSeckillList 获取历史秒杀活动列表
func GetAllSeckillList() ([]*model.Seckill, error) {
	return repository.GetAllSeckillList()
}

// SeckillPurchase 秒杀活动下单逻辑
// 返回值 1: 成功, 0: 库存不足, -1: 系统错误, -2: 活动未开始, -3: 活动已结束
func SeckillPurchase(seckillId, userId uint) (int, error) {
	// 校验秒杀活动是否存在
	seckill, err := repository.GetSeckillByID(seckillId)
	if err != nil {
		return -1, errors.New("seckill not found")
	}

	// 获取当前时间
	now := time.Now()

	// 校验秒杀活动是否正在进行
	if now.Before(seckill.StartTime) {
		return -2, errors.New("seckill not started")
	}
	if now.After(seckill.EndTime) {
		return -3, errors.New("seckill ended")
	}

	// 调用Lua脚本原子扣减Redis库存
	result, err := cache.DeductStock(seckillId)
	if err != nil {
		return -1, err
	}
	// 库存不足
	if result == 0 {
		return 0, errors.New("stock not enough")
	}
	// 库存未初始化
	if result == -1 {
		return -1, errors.New("stock not initialized")
	}

	// 扣减成功，发送订单消息到MQ
	orderMsg := &mq.OrderMessage{
		UserId:    userId,
		SeckillId: seckillId,
		ProductId: seckill.ProductId,
		Amount:    seckill.Price,
	}
	if err := mq.SendOrderMessage(orderMsg); err != nil {
		// MQ 发送失败日志告警（库存已扣，不应回滚）
		// 原：println("MQ send failed:", err.Error())
		slog.Warn("MQ send failed",
			"seckill_id", seckillId,
			"user_id", userId,
			"error", err.Error(),
		)
	}

	return 1, nil // 返回订单创建成功信息

	// // 无缓存测试部分：
	// // 跳过 Redis，直接 UPDATE MySQL
	// tx := repository.DB.Begin()
	// result := tx.Model(&model.Seckill{}).
	// 	Where("seckill_id = ? AND stock > 0", seckillId).
	// 	Update("stock", gorm.Expr("stock - 1"))
	// tx.Commit()

	// if result.RowsAffected == 0 {
	// 	return 0, errors.New("stock not enough")
	// }

	// // 不发 MQ，直接返回
	// return 1, nil
}

func GetActiveSeckillListPaginated(page, size int) ([]*model.Seckill, int64, error) {
	return repository.GetActiveSeckillListPaginated(page, size)
}

func GetAllSeckillListPaginated(page, size int) ([]*model.Seckill, int64, error) {
	return repository.GetAllSeckillListPaginated(page, size)
}
