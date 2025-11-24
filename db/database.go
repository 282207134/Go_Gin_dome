package db

import (
	"log"

	"github.com/example/gin-learning/config"
	"github.com/example/gin-learning/models"
	sqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() {
	var err error
	// 使用 SQLite 作为数据库
	// 如果文件不存在，GORM 会自动创建
	DB, err = gorm.Open(sqlite.Open(config.AppConfig.DBPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	log.Println("数据库连接成功")

	// 自动迁移（创建表结构）
	migrateDB()
}

// migrateDB 执行数据库迁移
// 这会根据模型结构自动创建或更新表
func migrateDB() {
	// 迁移 User 模型
	if err := DB.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("User 表迁移失败: %v", err)
	}

	// 迁移 Product 模型
	if err := DB.AutoMigrate(&models.Product{}); err != nil {
		log.Fatalf("Product 表迁移失败: %v", err)
	}

	log.Println("数据库迁移完成")
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
