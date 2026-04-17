package handlers

import (
	"strconv"

	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/gin-gonic/gin"
)

// // GetOrderList 获取当前登录用户的订单列表
// func GetOrderList(c *gin.Context) {
// 	uid, _ := c.Get("uid")

// 	orderList, err := service.GetOrderList(uid.(uint))
// 	if err != nil {
// 		response.Fail(c, 500, "failed to get order list")
// 		return
// 	}

// 	response.Sucess(c, orderList)
// }

// GetOrderList 获取当前用户订单列表（支持分页）
func GetOrderList(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, "invalid page or size params")
		return
	}

	uid, _ := c.Get("uid")
	orders, total, err := service.GetOrderListPaginated(uid.(uint), req.Page, req.Size)
	if err != nil {
		response.Fail(c, 500, "failed to get order list")
		return
	}

	response.Sucess(c, gin.H{
		"data":  orders,
		"total": total,
		"page":  req.Page,
		"size":  req.Size,
	})
}

// GetOrderByUserID 根据用户ID查询订单列表(管理员用)
func GetOrderByUserID(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, "invalid params")
		return
	}

	userIdStr := c.Param("user_id")
	userId, err := strconv.ParseUint(userIdStr, 10, 64)
	if err != nil {
		response.Fail(c, 400, "invalid user_id")
		return
	}

	orders, total, err := service.GetOrderListByUserIDPaginated(uint(userId), req.Page, req.Size)
	if err != nil {
		response.Fail(c, 500, "failed to get order list")
		return
	}

	response.Sucess(c, gin.H{
		"data":  orders,
		"total": total,
		"page":  req.Page,
		"size":  req.Size,
	})
}

// MockPayCallBack 模拟支付回调接口
func MockPayCallBack(c *gin.Context) {
	var req dto.MockPayCallBackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request")
		return
	}

	err := service.PayCallBack(req.OrderId)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}

	response.Sucess(c, gin.H{"message": "payment confirmed"})
}

// CancelOrder 取消订单
func CancelOrder(c *gin.Context) {
	var req dto.CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request")
		return
	}

	uid, _ := c.Get("uid")
	err := service.CancelOrder(req.OrderId, uid.(uint))
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}

	response.Sucess(c, gin.H{"message": "order canceled"})
}

// RefundOrder 管理员退款
func RefundOrder(c *gin.Context) {
	var req dto.RefundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request")
		return
	}

	err := service.RefundOrder(req.OrderId)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}

	response.Sucess(c, gin.H{"message": "refund success"})
}

// GetOrderDetail 获取订单详情
func GetOrderDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Fail(c, 400, "invalid order id")
		return
	}

	uid, _ := c.Get("uid")
	role, _ := c.Get("role")

	order, err := service.GetOrderDetail(uint(id))
	if err != nil {
		response.Fail(c, 404, "order not found")
		return
	}

	// 普通用户只能查自己的订单
	if role != "admin" && order.UserId != uid.(uint) {
		response.Fail(c, 403, "permission denied")
		return
	}

	response.Sucess(c, order)
}
