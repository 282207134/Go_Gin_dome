// 这是一个简单的 Gin 服务器示例
// 展示 Gin 框架的基本用法
// 运行: go run examples/simple_server.go

package main

import (
	"github.com/gin-gonic/gin"
)

// 简单的处理函数示例
func helloHandler(c *gin.Context) {
	// 获取查询参数
	name := c.DefaultQuery("name", "世界")
	
	// 返回 JSON 响应
	c.JSON(200, gin.H{
		"message": "你好，" + name + "！",
	})
}

// 获取路径参数示例
func getUserHandler(c *gin.Context) {
	// 获取 URL 路径中的参数
	userID := c.Param("id")
	
	c.JSON(200, gin.H{
		"user_id": userID,
		"name":    "张三",
		"email":   "zhangsan@example.com",
	})
}

// 获取 POST 请求体示例
func createUserHandler(c *gin.Context) {
	// 定义期望的请求数据结构
	type UserRequest struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}
	
	var req UserRequest
	
	// 绑定 JSON 请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		// 参数验证失败
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	
	// 参数验证成功，处理请求
	c.JSON(200, gin.H{
		"message": "用户创建成功",
		"user": gin.H{
			"id":    1,
			"name":  req.Name,
			"email": req.Email,
		},
	})
}

func main() {
	// 创建 Gin 引擎实例
	r := gin.Default()
	
	// 定义简单的 GET 路由
	r.GET("/hello", helloHandler)
	
	// 定义带路径参数的 GET 路由
	r.GET("/users/:id", getUserHandler)
	
	// 定义 POST 路由
	r.POST("/users", createUserHandler)
	
	// 启动服务器（监听 8080 端口）
	r.Run(":8080")
}
