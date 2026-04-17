package repository

import "github.com/Chuan81/secgo-mall/internal/model"

// CreateUser 创建一个新的用户记录
func CreateUser(user *model.User) error {
	return DB.Create(user).Error
}

// GetUserByEmail 根据邮箱查询用户
func GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByPhone 根据手机号查询用户
func GetUserByPhone(phone string) (*model.User, error) {
	var user model.User
	err := DB.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername 根据用户名查询用户
func GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserIdByUid 根据UID获取用户
func GetUserIdByUid(uid uint) (*model.User, error) {
	var user model.User
	err := DB.First(&user, uid).Error
	return &user, err
}

// UpdatePassword 更新用户密码
func UpdatePassword(uid uint, hashedPwd string) error {
	return DB.Model(&model.User{}).Where("uid = ?", uid).Update("password", hashedPwd).Error
}
