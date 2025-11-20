package api

import (
	"net/http"
	"strconv"

	"github.com/example/gin-learning/db"
	"github.com/example/gin-learning/models"
	"github.com/gin-gonic/gin"
)

// GetProducts 获取所有产品
// GET /api/v1/products
func GetProducts(c *gin.Context) {
	var products []models.Product

	// 从数据库查询所有产品（只查询未被删除的）
	result := db.DB.Find(&products)

	if result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "查询产品失败")
		return
	}

	SuccessListResponse(c, products, int64(len(products)))
}

// GetProductByID 根据 ID 获取产品详情
// GET /api/v1/products/:id
func GetProductByID(c *gin.Context) {
	// 从 URL 参数中获取产品 ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "无效的产品ID")
		return
	}

	var product models.Product
	// 根据 ID 查询产品
	result := db.DB.First(&product, uint(id))

	if result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, 404, "产品不存在")
		return
	}

	SuccessResponse(c, product, "获取成功")
}

// CreateProduct 创建新产品
// POST /api/v1/products
func CreateProduct(c *gin.Context) {
	var req models.CreateProductRequest

	// 绑定并验证 JSON 请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "请求参数错误: "+err.Error())
		return
	}

	// 创建 Product 模型实例
	product := models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		Status:      req.Status,
	}

	// 如果未指定状态，默认为 active
	if product.Status == "" {
		product.Status = "active"
	}

	// 保存到数据库
	if result := db.DB.Create(&product); result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "创建产品失败")
		return
	}

	SuccessResponse(c, product, "产品创建成功")
}

// UpdateProduct 更新产品信息
// PUT /api/v1/products/:id
func UpdateProduct(c *gin.Context) {
	// 获取产品 ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "无效的产品ID")
		return
	}

	var req models.UpdateProductRequest
	// 绑定请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "请求参数错误: "+err.Error())
		return
	}

	var product models.Product
	// 先查询产品是否存在
	if result := db.DB.First(&product, uint(id)); result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, 404, "产品不存在")
		return
	}

	// 更新产品信息
	if result := db.DB.Model(&product).Updates(req); result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "更新产品失败")
		return
	}

	SuccessResponse(c, product, "产品更新成功")
}

// DeleteProduct 删除产品
// DELETE /api/v1/products/:id
func DeleteProduct(c *gin.Context) {
	// 获取产品 ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "无效的产品ID")
		return
	}

	// 查询产品是否存在
	var product models.Product
	if result := db.DB.First(&product, uint(id)); result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, 404, "产品不存在")
		return
	}

	// 执行软删除
	if result := db.DB.Delete(&product); result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "删除产品失败")
		return
	}

	SuccessResponse(c, nil, "产品删除成功")
}
