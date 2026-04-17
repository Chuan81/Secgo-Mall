package service

import (
	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/model"
	"github.com/Chuan81/secgo-mall/internal/repository"
)

// 商品创建逻辑
func CreateProduct(req *dto.CreateProductRequest) (*model.Product, error) {
	// 创建商品
	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}
	return repository.CreateProduct(product)
}

// 商品列表获取逻辑
func GetProductList() ([]*model.Product, error) {
	return repository.GetProductList()
}

// GetProductListPaginated 分页获取商品列表
func GetProductListPaginated(page, size int) ([]*model.Product, int64, error) {
	return repository.GetProductListPaginated(page, size)
}

// GetProductDetail 获取商品详情
func GetProductDetail(id uint) (*model.Product, error) {
	return repository.GetProductByID(id)
}

// UpdateProduct 管理员修改商品
func UpdateProduct(req *dto.UpdateProductRequest) error {
	return repository.UpdateProduct(req.ProductId, req.Name, req.Desc, req.Price, req.Stock)
}

// DeleteProduct 管理员下架商品（软删除）
func DeleteProduct(id uint) error {
	return repository.DeleteProduct(id)
}
