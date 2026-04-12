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
