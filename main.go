package main

import (
	"github.com/example/gin-learning/api"
	"github.com/example/gin-learning/config"
	"github.com/example/gin-learning/db"
	"github.com/example/gin-learning/middleware"
	"github.com/gin-gonic/gin"
)

// init 函数在 main 函数之前执行
// 用于初始化应用的各种组件
func init() {
	// 初始化数据库
	db.InitDB()
}

// main 是程序的入口点
func main() {
	// 创建 Gin 引擎实例
	// gin.Default() 包含了Logger和Recovery两个中间件
	r := gin.Default()

	// 注册全局中间件
	r.Use(middleware.CORSMiddleware())      // CORS 中间件 (跨域资源共享)
	r.Use(middleware.RequestLogMiddleware()) // 请求日志中间件

	// 设置静态文件路由（例如前端资源）
	r.Static("/public", "./public")

	// 注册API路由组
	apiGroup := r.Group("/api/v1")
	{
		// 用户相关路由
		userRoutes := apiGroup.Group("/users")
		{
			userRoutes.GET("", api.GetUsers)           // 获取所有用户
			userRoutes.GET("/:id", api.GetUserByID)    // 根据ID获取用户
			userRoutes.POST("", api.CreateUser)        // 创建用户
			userRoutes.PUT("/:id", api.UpdateUser)     // 更新用户
			userRoutes.DELETE("/:id", api.DeleteUser)  // 删除用户
		}

		// 产品相关路由
		productRoutes := apiGroup.Group("/products")
		{
			productRoutes.GET("", api.GetProducts)         // 获取所有产品
			productRoutes.GET("/:id", api.GetProductByID)  // 根据ID获取产品
			productRoutes.POST("", api.CreateProduct)      // 创建产品
			productRoutes.PUT("/:id", api.UpdateProduct)   // 更新产品
			productRoutes.DELETE("/:id", api.DeleteProduct) // 删除产品
		}

		// 健康检查路由
		apiGroup.GET("/health", api.HealthCheck)
	}

	// 处理404错误
	r.NoRoute(api.NotFound)

	// 启动服务器，监听在指定端口
	serverPort := ":" + config.AppConfig.Port
	r.Run(serverPort)
}
