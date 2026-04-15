package model

import (
	"time"
)

// User 对应数据库中的 user 表
type User struct {
	Uid       uint      `gorm:"primaryKey;column:uid;autoIncrement" json:"uid"`
	Username  string    `gorm:"column:username;type:varchar(20);not null" json:"username"` // 用户名，唯一且不能为空
	Email     string    `gorm:"column:email;type:varchar(100);uniqueIndex" json:"email"`
	Phone     string    `gorm:"column:phone;type:varchar(20);uniqueIndex" json:"phone"`
	Password  string    `gorm:"column:password;type:varchar(255);not null" json:"-"`   // json:"-" 在接口返回 JSON 时自动隐藏密码
	Role      string    `gorm:"column:role;type:varchar(20);default:user" json:"role"` // admin / user
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`    // 注册时间，GORM 会在插入时自动填充当前时间
}

// TableName 明确指定 GORM 映射的数据库表名为 user
func (User) TableName() string {
	return "user"
}
