package service

import (
	"errors"
	"log/slog"
	"time"

	"github.com/Chuan81/secgo-mall/internal/model"
	"github.com/Chuan81/secgo-mall/internal/repository"
)

// GetOrderList 获取用户订单列表
func GetOrderList(userId uint) ([]*model.Order, error) {
	return repository.GetOrderByUserID(userId)
}

// PayCallBack 模拟订单支付回调
func PayCallBack(orderId uint) error {
	// 校验订单是否存在
	order, err := repository.GetOrderByID(orderId)
	if err != nil {
		return errors.New("order not found")
	}

	// 更新订单状态为已支付
	if order.Status != 0 {
		return errors.New("order already paid")
	}

	return repository.UpdateOrderStatus(orderId, 1) // 1: 已支付
}

// CancelOrder 取消订单
func CancelOrder(orderId uint, userId uint) error {
	// 校验订单是否存在
	order, err := repository.GetOrderByID(orderId)
	if err != nil {
		return errors.New("order not found")
	}

	// 校验订单是否属于当前用户
	if order.UserId != userId {
		return errors.New("permisson denied")
	}

	// 校验订单状态是否为未支付
	if order.Status != 0 {
		return errors.New("only unpay order can be canceled")
	}

	// 更新订单状态为已取消
	return repository.UpdateOrderStatus(orderId, 2) // 2: 已取消
}

// RefundOrder 管理员退款(admin only)
func RefundOrder(orderId uint) error {
	order, err := repository.GetOrderByID(orderId)
	if err != nil {
		return errors.New("order not found")
	}

	if order.Status != 1 {
		return errors.New("only paid order can be refunded")
	}

	// 退款应退库存，这里暂不实现
	return repository.UpdateOrderStatus(orderId, 3) // 3: 已退款
}

// TimeoutCancelJob 定时任务：每分钟扫一次超时未付款订单并取消
func TimeoutCancelJob() {
	orders, err := repository.GetUnpaidOrdersOlderThan(time.Minute)
	if err != nil {
		return
	}

	for _, order := range orders {
		if err := repository.UpdateOrderStatus(order.OrderId, 2); err != nil {
			slog.Error("cancel order failed", "order_id", order.OrderId, "error", err.Error())
		} else {
			slog.Info("cancel order success", "order_id", order.OrderId)
		}
	}
}

// GetOrderListPaginated 分页获取用户订单列表
func GetOrderListPaginated(userId uint, page, size int) ([]*model.Order, int64, error) {
	return repository.GetOrderListPaginated(userId, page, size)
}

// GetOrderListByUserIDPaginated 根据用户ID分页获取用户订单列表
func GetOrderListByUserIDPaginated(userId uint, page, size int) ([]*model.Order, int64, error) {
	return repository.GetOrderListByUserIDPaginated(userId, page, size)
}

// GetOrderDetail 获取订单详情
func GetOrderDetail(orderId uint) (*model.Order, error) {
	return repository.GetOrderByID(orderId)
}
