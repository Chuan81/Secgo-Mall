package handlers

import (
	"github.com/Chuan81/secgo-mall/internal/api/handlers/dto"
	"github.com/Chuan81/secgo-mall/internal/service"
	"github.com/Chuan81/secgo-mall/pkg/response"
	"github.com/gin-gonic/gin"
)

// CreateProduct 创建商品
func CreateProduct(c *gin.Context) {
	var req dto.CreateProductRequest

	// 绑定请求参数到DTO结构体，并进行验证
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "invalid request parameters: "+err.Error())
		return
	}

	// 调用服务层的创建商品逻辑
	product, err := service.CreateProduct(&req)
	if err != nil {
		response.Fail(c, 500, "create product failed: "+err.Error())
		return
	}

	// 创建成功，返回商品信息
	response.Sucess(c, product)
}

// // GetProductList 获取商品列表
// func GetProductList(c *gin.Context) {
// 	// 调用服务层的获取商品列表逻辑
// 	productList, err := service.GetProductList()
// 	if err != nil {
// 		response.Fail(c, 500, "failed to get product list")
// 		return
// 	}

// 	// 获取成功，返回商品列表
// 	response.Sucess(c, productList)
// }

// GetProductList 获取商品列表（支持分页）
func GetProductList(c *gin.Context) {
	var req dto.PageQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, "invalid page or size params")
		return
	}

	products, total, err := service.GetProductListPaginated(req.Page, req.Size)
	if err != nil {
		response.Fail(c, 500, "failed to get product list")
		return
	}

	response.Sucess(c, gin.H{
		"data":  products,
		"total": total,
		"page":  req.Page,
		"size":  req.Size,
	})
}
