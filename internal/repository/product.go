package repository

import (
	"github.com/Chuan81/secgo-mall/internal/model"
)

// CreateProduct 创建商品
func CreateProduct(p *model.Product) (*model.Product, error) {
	// 这里我们使用Create方法来创建一个新的商品，如果创建失败会返回错误
	if err := DB.Create(p).Error; err != nil {
		return nil, err
	}

	// 如果创建成功，返回创建的商品信息
	return p, nil
}

// GetProductByID 根据ID获取商品
func GetProductByID(id uint) (*model.Product, error) {
	var product model.Product

	// 这里我们使用First方法来获取单个商品，如果没有找到会返回错误
	if err := DB.First(&product, id).Error; err != nil {
		return nil, err
	}

	// 如果找到了商品，返回商品信息
	return &product, nil
}

// GetProductList 获取商品列表
func GetProductList() ([]*model.Product, error) {
	var products []*model.Product
	err := DB.Find(&products).Error

	// 如果找到了商品，返回商品列表，否则返回错误
	return products, err
}

// GetProductListPaginated 分页获取商品列表
func GetProductListPaginated(page, size int) ([]*model.Product, int64, error) {
	var products []*model.Product
	var total int64

	// 查询总数
	DB.Model(&model.Product{}).Count(&total)

	// 查询当前页数据
	offset := (page - 1) * size
	err := DB.Offset(offset).Limit(size).Find(&products).Error
	return products, total, err
}

// UpdateProductStock 更新商品库存
func UpdateProductStock(id uint, stock int) error {
	// 这里我们使用Model方法来更新商品的库存，如果更新失败会返回错误
	return DB.Model(&model.Product{}).Where("id = ?", id).Update("stock", stock).Error
}

// UpdateProduct 管理员修改商品信息
func UpdateProduct(id uint, name string, desc string, price float64, stock int) error {
	updates := map[string]interface{}{}
	if name != "" {
		updates["name"] = name
	}
	if desc != "" {
		updates["description"] = desc
	}
	if price > 0 {
		updates["price"] = price
	}
	if stock >= 0 {
		updates["stock"] = stock
	}

	return DB.Model(&model.Product{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteProduct 软删除商品
func DeleteProduct(id uint) error {
	return DB.Delete(&model.Product{}, "product_id = ?", id).Error
}
