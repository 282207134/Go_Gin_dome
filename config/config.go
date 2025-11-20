package config

import (
	"os"
)

// AppConfig 应用程序配置结构体
type Config struct {
	// 应用端口
	Port string
	// 环境模式 (dev, prod)
	Env string
	// 数据库文件路径
	DBPath string
}

// AppConfig 全局应用配置实例
var AppConfig = &Config{
	Port:   getEnv("PORT", "8080"),           // 默认端口 8080
	Env:    getEnv("ENV", "dev"),              // 默认开发模式
	DBPath: getEnv("DB_PATH", "./app.db"),    // 默认数据库路径
}

// getEnv 从环境变量获取值，如果不存在则返回默认值
func getEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
