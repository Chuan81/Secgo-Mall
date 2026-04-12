package dto

// CreateSeckillRequest 定义了创建秒杀活动请求的DTO结构体
type CreateSeckillRequest struct {
	ProductID uint    `json:"product_id" binding:"required"` // ProductID 商品ID，关联到具体参与秒杀的商品，不能为空
	Name      string  `json:"name" binding:"required"`       // Name 秒杀活动名称，用于标识和展示活动，不能为空
	Price     float64 `json:"price" binding:"required,gt=0"` // Price 秒杀价格，单位通常为元，必须大于0（gt=0 表示 greater than 0）
	Stock     int     `json:"stock" binding:"required,gt=0"` // Stock 秒杀库存，表示可秒杀的商品数量，必须大于0（gt=0 表示 greater than 0）
	StartTime int64   `json:"start_time" binding:"required"` // StartTime 秒杀活动开始时间
	EndTime   int64   `json:"end_time" binding:"required"`   // EndTime 秒杀活动结束时间
}

// SeckillPurchaseRequest 定义了用户参与秒杀下单请求的DTO结构体
type SeckillPurchaseRequest struct {
	SeckillID uint `json:"seckill_id" binding:"required"` // 秒杀活动ID，必填
}
