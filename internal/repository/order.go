package repository

import (
	"github.com/Chuan81/secgo-mall/internal/model"
)

// CreateOrder 创建订单
func CreateOrder(order *model.Order) error {
	return DB.Create(order).Error
}

// GetOrderByID 根据ID获取订单
func GetOrderByID(id uint) (*model.Order, error) {
	var order model.Order
	err := DB.First(&order, id).Error
	return &order, err
}

// GetOrderByUserID 根据用户ID获取订单列表
func GetOrderByUserID(userId uint) ([]*model.Order, error) {
	var orders []*model.Order
	err := DB.Where("user_id = ?", userId).Find(&orders).Error
	return orders, err
}

// UpdateOrderStatus 更新订单状态
func UpdateOrderStatus(orderId uint, status int) error {
	return DB.Model(&model.Order{}).Where("order_id = ?", orderId).Update("status", status).Error
}
