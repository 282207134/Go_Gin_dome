package models

import "gorm.io/gorm"

// User 用户模型
// 定义了用户表的结构，对应数据库中的 users 表
type User struct {
	// ID 用户唯一标识，主键，自增
	ID uint `gorm:"primaryKey" json:"id"`
	// Name 用户名称
	Name string `gorm:"type:varchar(100);not null" json:"name" binding:"required"`
	// Email 用户邮箱，唯一约束
	Email string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email" binding:"required,email"`
	// Age 用户年龄
	Age int `gorm:"type:int" json:"age" binding:"min=0,max=150"`
	// Phone 电话号码
	Phone string `gorm:"type:varchar(20)" json:"phone"`
	// Address 用户地址
	Address string `gorm:"type:varchar(255)" json:"address"`
	// CreatedAt 创建时间，GORM 会自动管理
	CreatedAt int64 `gorm:"autoCreateTime:milli" json:"created_at"`
	// UpdatedAt 更新时间，GORM 会自动管理
	UpdatedAt int64 `gorm:"autoUpdateTime:milli" json:"updated_at"`
	// DeletedAt 软删除时间，GORM 使用软删除机制
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定模型对应的表名
func (User) TableName() string {
	return "users"
}

// CreateUserRequest 创建用户的请求体结构
type CreateUserRequest struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Age     int    `json:"age" binding:"min=0,max=150"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

// UpdateUserRequest 更新用户的请求体结构
type UpdateUserRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email" binding:"omitempty,email"`
	Age     int    `json:"age" binding:"omitempty,min=0,max=150"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}
