package dto

// RegisterRequest 定义了用户注册请求的DTO结构体，包含用户名、邮箱、手机号和密码等字段
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`  // 用户名，必填，长度限制为3-20个字符
	Email    string `json:"email" binding:"required,email"`            // 邮箱，必填，必须是有效的邮箱格式
	Phone    string `json:"phone" binding:"required,e164"`             // 手机号，必填，必须符合E.164国际电话号码格式
	Password string `json:"password" binding:"required,min=6,max=255"` // 密码，必填，长度限制为6-255个字符
}

// LoginRequest 定义了用户登录请求的DTO结构体，包含用户名和密码字段
type LoginRequest struct {
	Username string `json:"username" binding:"required"` // 用户名，必填
	Password string `json:"password" binding:"required"` // 密码，必填
}

// UpdatePasswordRequest 修改密码
type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
