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
