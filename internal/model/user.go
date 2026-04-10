package model

import "time"

// User 定义了用户模型，包含ID、用户名、邮箱和密码等字段
type User struct {
	Uid       uint      `gorm:"primaryKey;column:uid;autoIncrement" json:"uid"`            // 用户ID，主键
	Username  string    `gorm:"column:username;type:varchar(20);not null" json:"username"` // 用户名，唯一且不能为空
	Email     string    `gorm:"column:email;type:varchar(100);uniqueIndex" json:"email"`
	Phone     string    `gorm:"column:phone;type:varchar(20);uniqueIndex" json:"phone"`
	Password  string    `gorm:"column:password;type:varchar(255);not null" json:"-"` // json:"-" 在接口返回 JSON 时自动隐藏密码
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`  // 注册时间，GORM 会在插入时自动填充当前时间
}

// TableName 明确指定 GORM 映射的数据库表名为 user
func (User) TableName() string {
	return "user"
}
