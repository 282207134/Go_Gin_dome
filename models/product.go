package models

import "gorm.io/gorm"

// Product 产品模型
// 定义了产品表的结构，对应数据库中的 products 表
type Product struct {
	// ID 产品唯一标识，主键，自增
	ID uint `gorm:"primaryKey" json:"id"`
	// Name 产品名称
	Name string `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	// Description 产品描述
	Description string `gorm:"type:text" json:"description"`
	// Price 产品价格
	Price float64 `gorm:"type:decimal(10,2);not null" json:"price" binding:"required,min=0"`
	// Stock 库存数量
	Stock int `gorm:"type:int;default:0" json:"stock" binding:"min=0"`
	// Category 产品类别
	Category string `gorm:"type:varchar(50)" json:"category"`
	// Status 产品状态 (active, inactive)
	Status string `gorm:"type:varchar(20);default:active" json:"status"`
	// CreatedAt 创建时间
	CreatedAt int64 `gorm:"autoCreateTime:milli" json:"created_at"`
	// UpdatedAt 更新时间
	UpdatedAt int64 `gorm:"autoUpdateTime:milli" json:"updated_at"`
	// DeletedAt 软删除时间
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定模型对应的表名
func (Product) TableName() string {
	return "products"
}

// CreateProductRequest 创建产品的请求体结构
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Stock       int     `json:"stock" binding:"min=0"`
	Category    string  `json:"category"`
	Status      string  `json:"status" binding:"omitempty,oneof=active inactive"`
}

// UpdateProductRequest 更新产品的请求体结构
type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"omitempty,min=0"`
	Stock       int     `json:"stock" binding:"omitempty,min=0"`
	Category    string  `json:"category"`
	Status      string  `json:"status" binding:"omitempty,oneof=active inactive"`
}
