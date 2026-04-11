package response

import "github.com/gin-gonic/gin"

type Response struct {
	Code int         `json:"code"`              // 状态码，0表示成功，非0表示错误
	Msg  string      `json:"message,omitempty"` // 错误信息，只有在Code非0时才会返回
	Data interface{} `json:"data,omitempty"`    // 业务数据，只有在Code为0时才会返回
}

// Sucess 是一个辅助函数，用于在接口成功时返回统一格式的JSON响应
func Sucess(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

// Fail 是一个辅助函数，用于在接口失败时返回统一格式的JSON响应
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(200, Response{
		Code: code,
		Msg:  msg,
	})
}
