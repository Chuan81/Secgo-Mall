package handlers

import (
	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req dto.RegisterRequest

	// 绑定请求参数到DTO结构体，并进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request parameters: "+err.Error())
		return
	}

	// 调用服务层的注册逻辑
	user, err := service.Register(&req)
	if err != nil {
		response.Fail(c, 500, "registration failed: "+err.Error())
		return
	}

	// 注册成功，返回用户信息（不包含密码）
	response.Sucess(c, gin.H{
		"uid":       user.Uid,
		"username":  user.Username,
		"email":     user.Email,
		"phone":     user.Phone,
		"createdAt": user.CreatedAt,
	})
}

func Login(c *gin.Context) {
	var req dto.LoginRequest

	// 绑定请求参数到DTO结构体，并进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request parameters: "+err.Error())
		return
	}

	// 调用服务层的登录逻辑
	user, token, err := service.Login(&req)
	if err != nil {
		response.Fail(c, 401, "login failed: "+err.Error())
		return
	}

	// 登录成功，返回用户信息（不包含密码）
	response.Sucess(c, gin.H{
		"uid":      user.Uid,
		"username": user.Username,
		"token":    token,
	})
}

func UpdatePassword(c *gin.Context) {
	var req dto.UpdatePasswordRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request")
		return
	}

	uid, _ := c.Get("uid")
	if err := service.UpdatePassword(uid.(uint), req.OldPassword, req.NewPassword); err != nil {
		response.Fail(c, 500, err.Error())
		return
	}

	response.Sucess(c, gin.H{"message": "password updated"})
}
