package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogMiddleware 请求日志中间件
// 用于记录每个请求的信息，包括方法、路径、响应时间等
func RequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		startTime := time.Now()

		// 获取请求信息
		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()

		// 继续处理请求
		c.Next()

		// 记录响应信息
		statusCode := c.Writer.Status()
		latency := time.Since(startTime)

		// 根据状态码判断请求是否成功
		statusText := "SUCCESS"
		if statusCode >= 400 {
			statusText = "ERROR"
		}

		// 输出包含客户端IP的日志，格式化输出
		fmt.Printf(
			"[%s] %s | %d | %13v | %s | %s %s\n",
			statusText,
			time.Now().Format("2006-01-02 15:04:05"),
			statusCode,
			latency,
			clientIP,
			method,
			path,
		)
	}
}
