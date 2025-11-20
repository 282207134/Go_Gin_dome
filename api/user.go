package api

import (
	"net/http"
	"strconv"

	"github.com/example/gin-learning/db"
	"github.com/example/gin-learning/models"
	"github.com/gin-gonic/gin"
)

// GetUsers 获取所有用户
// GET /api/v1/users
func GetUsers(c *gin.Context) {
	var users []models.User

	// 从数据库查询所有用户
	// db.DB.Find() 返回找到的记录数和错误信息
	result := db.DB.Find(&users)

	if result.Error != nil {
		// 数据库查询出错
		ErrorResponse(c, http.StatusInternalServerError, 500, "查询用户失败")
		return
	}

	// 返回成功响应
	SuccessListResponse(c, users, int64(len(users)))
}

// GetUserByID 根据 ID 获取用户详情
// GET /api/v1/users/:id
func GetUserByID(c *gin.Context) {
	// 从 URL 参数中获取用户 ID
	idStr := c.Param("id")
	// 将字符串转换为 uint 类型
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "无效的用户ID")
		return
	}

	var user models.User
	// 根据 ID 查询用户
	result := db.DB.First(&user, uint(id))

	if result.Error != nil {
		// 未找到用户
		ErrorResponse(c, http.StatusNotFound, 404, "用户不存在")
		return
	}

	// 返回成功响应
	SuccessResponse(c, user, "获取成功")
}

// CreateUser 创建新用户
// POST /api/v1/users
func CreateUser(c *gin.Context) {
	var req models.CreateUserRequest

	// 绑定 JSON 请求体到结构体
	// binding:"required" 标签会自动验证必填字段
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "请求参数错误: "+err.Error())
		return
	}

	// 创建 User 模型实例
	user := models.User{
		Name:    req.Name,
		Email:   req.Email,
		Age:     req.Age,
		Phone:   req.Phone,
		Address: req.Address,
	}

	// 保存到数据库
	if result := db.DB.Create(&user); result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "创建用户失败")
		return
	}

	// 返回创建成功的用户信息
	SuccessResponse(c, user, "用户创建成功")
}

// UpdateUser 更新用户信息
// PUT /api/v1/users/:id
func UpdateUser(c *gin.Context) {
	// 获取用户 ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "无效的用户ID")
		return
	}

	var req models.UpdateUserRequest
	// 绑定请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "请求参数错误: "+err.Error())
		return
	}

	var user models.User
	// 先查询用户是否存在
	if result := db.DB.First(&user, uint(id)); result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, 404, "用户不存在")
		return
	}

	// 使用 Updates 方法更新用户信息
	// 只更新请求体中提供的字段（即使为零值也会更新）
	if result := db.DB.Model(&user).Updates(req); result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "更新用户失败")
		return
	}

	// 返回更新后的用户信息
	SuccessResponse(c, user, "用户更新成功")
}

// DeleteUser 删除用户
// DELETE /api/v1/users/:id
func DeleteUser(c *gin.Context) {
	// 获取用户 ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, 400, "无效的用户ID")
		return
	}

	// 查询用户是否存在
	var user models.User
	if result := db.DB.First(&user, uint(id)); result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, 404, "用户不存在")
		return
	}

	// 执行软删除（GORM 会自动将 DeletedAt 设置为当前时间）
	if result := db.DB.Delete(&user); result.Error != nil {
		ErrorResponse(c, http.StatusInternalServerError, 500, "删除用户失败")
		return
	}

	// 返回删除成功的消息
	SuccessResponse(c, nil, "用户删除成功")
}
