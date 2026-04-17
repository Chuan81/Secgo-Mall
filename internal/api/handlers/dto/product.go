package dto

// CreateProductRequest 定义了创建商品请求的DTO结构体
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required"`        // 商品名称，必填
	Description string  `json:"description"`                    // 商品描述
	Price       float64 `json:"price" binding:"required,gt=0"`  // 商品价格，必填，必须大于0
	Stock       int     `json:"stock" binding:"required,gte=0"` // 商品库存，必填，必须大于等于0
}

// UpdateProductRequest 管理员修改商品
type UpdateProductRequest struct {
	ProductId uint    `json:"product_id" binding:"required"`
	Name      string  `json:"name"`
	Desc      string  `json:"description"`
	Price     float64 `json:"price"`
	Stock     int     `json:"stock"`
}

// DeleteProductRequest 删除商品(软删除)
type DeleteProductRequest struct {
	ProductId uint `json:"product_id" binding:"required"`
}
