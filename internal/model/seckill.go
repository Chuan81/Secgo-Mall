package model

import (
	"time"

	"gorm.io/gorm"
)

// Seckill 定义了秒杀活动的结构体，包含秒杀活动ID、关联的商品ID、秒杀活动名称、库存数量、开始时间、结束时间、状态和创建时间等字段
type Seckill struct {
	SeckillId uint      `gorm:"primaryKey;column:seckill_id;autoIncrement" json:"seckill_id"` // 秒杀活动ID，主键，自增
	ProductId uint      `gorm:"column:product_id;not null" json:"product_id"`                 // 关联的商品ID，不能为空
	Name      string    `gorm:"column:name;type:varchar(200);not null" json:"name"`           // 秒杀活动名称，字符串类型，最大长度200，不能为空
	Price     float64   `gorm:"column:price;type:decimal(10,2);not null" json:"price"`        // 秒杀价格，十进制类型，精度10位，小数点后2位，不能为空
	Stock     int       `gorm:"column:stock;not null" json:"stock"`                           // 秒杀活动库存数量，不能为空
	StartTime time.Time `gorm:"column:start_time;not null" json:"start_time"`                 // 秒杀活动开始时间，不能为空
	EndTime   time.Time `gorm:"column:end_time;not null" json:"end_time"`                     // 秒杀活动结束时间，不能为空
	Status    int       `gorm:"column:status;type:int;default:0" json:"status"`               // 秒杀活动状态，整数类型，不能为空
	// （0：未开始，1：进行中，2：已结束）
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"` // 秒杀活动创建时间，自动设置为当前时间
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`                   // 秒杀活动删除时间(软删除)
}

func (Seckill) TableName() string {
	return "seckill" // 指定数据库表名为 "seckill"
}
