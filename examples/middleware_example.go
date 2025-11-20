// 这是一个中间件示例
// 展示如何在 Gin 中使用中间件
// 中间件可以用于日志、认证、CORS 等场景

package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 自定义日志中间件
// 记录每个请求的信息
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		startTime := time.Now()
		
		// 获取请求信息
		method := c.Request.Method
		path := c.Request.URL.Path
		ip := c.ClientIP()
		
		// 继续处理请求链
		c.Next()
		
		// 获取响应信息
		statusCode := c.Writer.Status()
		latency := time.Since(startTime)
		
		// 输出日志
		log.Printf("[%s] %s %s %d %v", ip, method, path, statusCode, latency)
	}
}

// Auth 认证中间件
// 检查请求是否携带有效的 token
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头中获取 token
		token := c.GetHeader("Authorization")
		
		// 检查 token 是否存在和有效
		if token == "" {
			c.JSON(401, gin.H{"error": "缺少 Authorization 头"})
			c.Abort()  // 中止请求处理
			return
		}
		
		if token != "Bearer valid-token" {
			c.JSON(401, gin.H{"error": "无效的 token"})
			c.Abort()
			return
		}
		
		// token 有效，继续处理请求
		c.Next()
	}
}

// CORS 中间件
// 处理跨域资源共享
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置 CORS 响应头
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		// 如果是 OPTIONS 请求（预检请求），直接返回
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}

// RequestID 中间件
// 为每个请求生成一个唯一的 ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成唯一 ID（实际项目中应使用 UUID）
		requestID := fmt.Sprintf("%d", time.Now().UnixNano())
		
		// 将 ID 存储在上下文中
		c.Set("requestID", requestID)
		
		// 在响应头中包含 ID
		c.Header("X-Request-ID", requestID)
		
		c.Next()
	}
}

// 示例处理函数
func publicHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "这是公开路由",
	})
}

func protectedHandler(c *gin.Context) {
	// 获取中间件设置的 requestID
	requestID, _ := c.Get("requestID")
	
	c.JSON(200, gin.H{
		"message":    "这是受保护的路由",
		"request_id": requestID,
	})
}

func middlewareExample() {
	r := gin.Default()
	
	// 注册全局中间件（应用于所有路由）
	r.Use(Logger())      // 日志中间件
	r.Use(CORS())        // CORS 中间件
	r.Use(RequestID())   // 请求 ID 中间件
	
	// 公开路由（不需要认证）
	r.GET("/public", publicHandler)
	
	// 创建需要认证的路由组
	protected := r.Group("/protected")
	{
		// 为此路由组添加认证中间件
		protected.Use(Auth())
		
		protected.GET("/data", protectedHandler)
	}
	
	// 启动服务器
	r.Run(":8080")
}

// 注意：这是一个示例文件
// 要运行这个示例，需要改变包名或将函数名改为 main
// 实际项目中请参考项目的中间件实现
