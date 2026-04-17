package dto

// PageQuery 通用分页请求参数
type PageQuery struct {
	Page int `form:"page" binding:"required,min=1"`         // 页码
	Size int `form:"size" binding:"required,min=1,max=100"` // 每页条数，最大100
}

// PageResult 通用分页响应结构
type PageResult struct {
	Data      interface{} `json:"data"`       // 当前页数据
	Total     int64       `json:"total"`      // 总记录数
	Page      int         `json:"page"`       // 当前页
	Size      int         `json:"size"`       // 每页条数
	TotalPage int         `json:"total_page"` // 总页数
}
