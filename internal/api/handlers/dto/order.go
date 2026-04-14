package dto

// GetOrderListRequest 获取全部订单列表请求
type GetOrderListRequest struct {
}

// GetOrderByUserIDRequest 根据用户ID查询订单列表
type GetOrderByUserIDRequest struct {
	UserID uint `form:"user_id" binding:"required"`
}
