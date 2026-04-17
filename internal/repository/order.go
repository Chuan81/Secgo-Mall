package repository

import (
	"time"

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

// GetOrderListPaginated 分页获取用户订单列表
func GetOrderListPaginated(userId uint, page, size int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64

	query := DB.Model(&model.Order{}).Where("user_id = ?", userId)
	query.Count(&total)

	offset := (page - 1) * size
	err := query.Offset(offset).Limit(size).Order("created_at DESC").Find(&orders).Error
	return orders, total, err
}

// GetOrderListPaginated 根据用户ID分页获取用户订单列表
func GetOrderListByUserIDPaginated(userId uint, page, size int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64

	query := DB.Model(&model.Order{}).Where("user_id = ?", userId)
	query.Count(&total)

	offset := (page - 1) * size
	err := query.Offset(offset).Limit(size).Order("created_at DESC").Find(&orders).Error
	return orders, total, err
}

// UpdateOrderStatus 更新订单状态
func UpdateOrderStatus(orderId uint, status int) error {
	return DB.Model(&model.Order{}).Where("order_id = ?", orderId).Update("status", status).Error
}

// GetUnpaidOrdersOlderThan 查询超时未支付的订单
func GetUnpaidOrdersOlderThan(threshold time.Duration) ([]*model.Order, error) {
	var orders []*model.Order
	cutoff := time.Now().Add(-threshold)
	err := DB.Where("status = ? AND updated_at < ?", 0, cutoff).Find(&orders).Error
	return orders, err
}
