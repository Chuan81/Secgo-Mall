package service

import (
	"github.com/Chuan81/secgo-mall/internal/model"
	"github.com/Chuan81/secgo-mall/internal/repository"
)

// GetOrderList 获取用户订单列表
func GetOrderList(userId uint) ([]*model.Order, error) {
	return repository.GetOrderByUserID(userId)
}
