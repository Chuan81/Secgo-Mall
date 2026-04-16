package dto

// GetOrderListRequest 获取全部订单列表请求
type GetOrderListRequest struct {
}

// GetOrderByUserIDRequest 根据用户ID查询订单列表
type GetOrderByUserIDRequest struct {
	UserID uint `form:"user_id" binding:"required"`
}

// MockPayCallBackRequest 模拟支付回调请求
type MockPayCallBackRequest struct {
	OrderId uint `json:"order_id" binding:"required"`
}

// CancelOrderRequest 取消订单请求
type CancelOrderRequest struct {
	OrderId uint `json:"order_id" binding:"required"`
}

// RefundOrderRequest 管理员退款请求
type RefundOrderRequest struct {
	OrderId uint `json:"order_id" binding:"required"`
}
