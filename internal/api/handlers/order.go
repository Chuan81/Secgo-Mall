package handlers

import (
	"strconv"

	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/gin-gonic/gin"
)

// GetOrderList 获取当前登录用户的订单列表
func GetOrderList(c *gin.Context) {
	uid, _ := c.Get("uid")

	orderList, err := service.GetOrderList(uid.(uint))
	if err != nil {
		response.Fail(c, 500, "failed to get order list")
		return
	}

	response.Sucess(c, orderList)
}

// GetOrderByUserID 根据用户ID查询订单列表(管理员用)
func GetOrderByUserID(c *gin.Context) {
	var req dto.GetOrderByUserIDRequest
	if uid, err := strconv.Atoi(c.Param("user_id")); err == nil {
		req.UserID = uint(uid)
	} else {
		response.Fail(c, 400, "invalid parameters")
		return
	}

	orderList, err := service.GetOrderList(req.UserID)
	if err != nil {
		response.Fail(c, 500, "failed to get order list")
		return
	}

	response.Sucess(c, orderList)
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
