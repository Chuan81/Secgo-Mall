package model

import (
	"time"

	"gorm.io/gorm"
)

// Product 定义了商品的结构体，包含商品ID、名称、描述、价格、库存数量和创建时间等字段
type Product struct {
	ProductId   uint           `gorm:"primaryKey;column:product_id;autoIncrement" json:"product_id"` // 商品ID，主键，自增
	Name        string         `gorm:"column:name;type:varchar(100);not null" json:"name"`           // 商品名称，字符串类型，最大长度100，不能为空
	Description string         `gorm:"column:description;type:text" json:"description"`              // 商品描述，文本类型
	Price       float64        `gorm:"column:price;type:decimal(10,2);not null" json:"price"`        // 商品价格，十进制类型，精度10位，小数点后2位，不能为空
	Stock       int            `gorm:"column:stock;type:int;not null" json:"stock"`                  // 商品库存数量，整数类型，不能为空
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`           // 商品创建时间，自动设置为当前时间
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`                             // 商品删除时间(软删除)
}

func (Product) TableName() string {
	return "product" // 指定数据库表名为 "product"
}
