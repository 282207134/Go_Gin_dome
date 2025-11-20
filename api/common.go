package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck 健康检查端点
// 用于检查服务器是否正常运行
// GET /api/v1/health
func HealthCheck(c *gin.Context) {
	SuccessResponse(c, gin.H{
		"status": "ok",
	}, "服务运行正常")
}

// NotFound 404 错误处理
// 当访问不存在的路由时调用
func NotFound(c *gin.Context) {
	ErrorResponse(c, http.StatusNotFound, 404, "请求的资源不存在")
}
