package service

import (
	"errors"

	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/model"
	"github.com/Chuan81/secgo-mall/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

func Register(req *dto.RegisterRequest) (*model.User, error) {
	// 检查用户名是否已存在
	if _, err := repository.GetUserByUsername(req.Username); err == nil {
		return nil, errors.New("username already exists")
	}

	// 检查邮箱是否已存在
	if _, err := repository.GetUserByEmail(req.Email); err == nil {
		return nil, errors.New("email already exists")
	}

	// 检查手机号是否已存在
	if _, err := repository.GetUserByPhone(req.Phone); err == nil {
		return nil, errors.New("phone number already exists")
	}

	// bcrypt 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashedPassword),
	}
	if err := repository.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}
