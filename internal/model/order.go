package model

import "time"

// Order 定义了订单的结构体，包含订单ID、用户ID、商品ID、秒杀活动ID、订单金额、订单状态、创建时间和更新时间等字段
type Order struct {
	OrderId   uint    `gorm:"primaryKey;column:order_id;autoIncrement" json:"order_id"` // 订单ID，主键，自增
	UserId    uint    `gorm:"column:user_id;not null" json:"user_id"`                   // 关联的用户ID，不能为空
	ProductId uint    `gorm:"column:product_id;not null" json:"product_id"`             // 关联的商品ID，不能为空
	SeckillId uint    `gorm:"column:seckill_id;not null" json:"seckill_id"`             // 关联的秒杀活动ID，不能为空
	Amount    float64 `gorm:"column:amount;type:decimal(10,2);not null" json:"amount"`  // 订单金额，十进制类型，精度10位，小数点后2位，不能为空
	Status    int     `gorm:"column:status;type:int;default:0" json:"status"`           // 订单状态，整数类型，不能为空
	// （0：待支付，1：已支付，2：已取消，3：已退款）
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"` // 订单创建时间，自动设置为当前时间
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"` // 订单更新时间，自动设置为当前时间
}

func (Order) TableName() string {
	return "order" // 指定数据库表名为 "order"
}
