package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构体
// 所有 API 响应都使用这个结构来返回数据
type Response struct {
	// Code 业务状态码
	Code int `json:"code"`
	// Message 状态消息
	Message string `json:"message"`
	// Data 响应数据，可以是任意类型
	Data interface{} `json:"data"`
}

// SuccessResponse 成功响应
// 当 API 调用成功时使用
func SuccessResponse(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: message,
		Data:    data,
	})
}

// ErrorResponse 错误响应
// 当 API 调用失败时使用
// code: 业务错误码 (1-业务错误, 400-参数错误, 404-未找到, 500-服务器错误)
func ErrorResponse(c *gin.Context, statusCode int, code int, message string) {
	c.JSON(statusCode, Response{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// ListResponse 列表响应结构体
// 用于返回分页数据
type ListResponse struct {
	// Items 数据项
	Items interface{} `json:"items"`
	// Total 数据总数
	Total int64 `json:"total"`
}

// SuccessListResponse 成功的列表响应
func SuccessListResponse(c *gin.Context, items interface{}, total int64) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "获取成功",
		Data: ListResponse{
			Items: items,
			Total: total,
		},
	})
}
