package service

import (
	"errors"

	"github.com/Chuan81/secgo-mall/config"
	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/model"
	"github.com/Chuan81/secgo-mall/internal/repository"
	"github.com/Chuan81/secgo-mall/pkg/jwtx"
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

func Login(req *dto.LoginRequest) (*model.User, string, error) {
	// 根据用户名查询用户
	user, err := repository.GetUserByUsername(req.Username)
	if err != nil {
		return nil, "", errors.New("User not found")
	}

	// bcrypt验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, "", errors.New("invalid password")
	}

	// 传参生成JWT token
	token, err := jwtx.GenerateToken(user.Uid, user.Username, user.Role, config.GlobalConfig.JWT.Secret, config.GlobalConfig.JWT.Expire)
	if err != nil {
		return nil, "", errors.New("failed to generate token")
	}

	return user, token, nil
}

// UpdatePassword 修改密码
func UpdatePassword(uid uint, oldPwd, newPwd string) error {
	userId, err := repository.GetUserIdByUid(uid)
	if err != nil {
		return errors.New("user not found")
	}

	// 校验旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(userId.Password), []byte(oldPwd)); err != nil {
		return errors.New("old password incorrect")
	}

	// 哈希新密码
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 更新密码
	return repository.UpdatePassword(userId.Uid, string(hashed))
}
