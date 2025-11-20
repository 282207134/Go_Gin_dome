# Gin 框架学习项目

这是一个为初学者设计的 **Gin Web 框架学习项目**，包含完整的中文注释和详细的中文文档。通过这个项目，你可以学习 Gin 框架的核心概念和最佳实践。

## 📚 项目特点

- ✅ **完整的中文注释** - 所有代码都有详细的中文注释，易于理解
- ✅ **结构清晰** - 遵循标准的 Go 项目结构组织
- ✅ **功能完整** - 包含用户和产品 CRUD 操作的完整示例
- ✅ **生产就绪** - 包含中间件、错误处理、CORS 等常见功能
- ✅ **数据库集成** - 使用 GORM 和 SQLite 进行数据持久化
- ✅ **详细文档** - 包含使用指南和 API 文档

## 🏗️ 项目结构

```
.
├── main.go              # 应用程序入口
├── go.mod              # Go 模块定义
├── go.sum              # 依赖版本锁定文件
├── README.md           # 项目说明（本文件）
├── API_DOCS.md         # API 详细文档
├── LEARNING_GUIDE.md   # 学习指南
├── KEYS_SETUP_GUIDE.md # 密钥配置获取指南
├── QUICK_START.md      # 快速开始指南
├── config/             # 配置文件
│   └── config.go       # 应用配置
├── db/                 # 数据库相关
│   └── database.go     # 数据库初始化
├── models/             # 数据模型
│   ├── user.go         # 用户模型
│   └── product.go      # 产品模型
├── api/                # API 处理函数
│   ├── response.go     # 统一响应格式
│   ├── common.go       # 通用处理函数
│   ├── user.go         # 用户 API 处理
│   └── product.go      # 产品 API 处理
├── middleware/         # 中间件
│   ├── cors.go         # CORS 中间件
│   └── logger.go       # 日志中间件
└── public/             # 静态文件目录（可选）
```

## 🚀 快速开始

### 前置要求

- Go 1.21 或更高版本
- Git

### 安装依赖

```bash
# 下载项目依赖
go mod download

# 或者安装依赖
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
go get -u gorm.io/driver/sqlite
```

### 运行项目

```bash
# 开发模式运行
go run main.go

# 或者构建并运行
go build -o gin-app
./gin-app
```

默认情况下，应用会在 `http://localhost:8080` 启动。

### 测试 API

```bash
# 健康检查
curl http://localhost:8080/api/v1/health

# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "age": 28,
    "phone": "13800138000",
    "address": "北京市朝阳区"
  }'

# 获取所有用户
curl http://localhost:8080/api/v1/users

# 获取单个用户
curl http://localhost:8080/api/v1/users/1
```

## ⚙️ 环境配置

可以通过环境变量配置应用：

```bash
# 设置端口（默认 8080）
export PORT=3000

# 设置环境（dev 或 prod，默认 dev）
export ENV=prod

# 设置数据库路径（默认 ./app.db）
export DB_PATH=./data/app.db

go run main.go
```

### 🔑 密钥配置

项目需要一些密钥和配置信息才能正常运行，包括 JWT 密钥、Redis 凭据等。详细的获取指南请查看 [**密钥配置获取指南**](KEYS_SETUP_GUIDE.md)。

该指南包含：
- JWT 密钥生成方法
- Redis 服务获取和配置
- 第三方服务 API 密钥获取
- 安全最佳实践

## 📖 核心概念学习

### 1. 路由管理

Gin 提供简洁的路由定义方式：

```go
// 基础路由
r.GET("/path", handler)
r.POST("/path", handler)
r.PUT("/path", handler)
r.DELETE("/path", handler)

// 路由组
api := r.Group("/api/v1")
userRoutes := api.Group("/users")
{
    userRoutes.GET("", getAllUsers)
    userRoutes.POST("", createUser)
}
```

### 2. 中间件

中间件用于处理横切关注点（如日志、认证、CORS 等）：

```go
// 全局中间件
r.Use(middleware.CORSMiddleware())
r.Use(middleware.RequestLogMiddleware())

// 路由组中间件
protected := r.Group("/api")
protected.Use(authMiddleware())
```

### 3. 请求处理

```go
func Handler(c *gin.Context) {
    // 获取查询参数
    name := c.Query("name")
    
    // 获取路径参数
    id := c.Param("id")
    
    // 获取 JSON 请求体
    var req struct {
        Name string `json:"name"`
    }
    c.ShouldBindJSON(&req)
    
    // 返回响应
    c.JSON(200, gin.H{"message": "success"})
}
```

### 4. 数据验证

Gin 支持结构体标签进行数据验证：

```go
type User struct {
    Name  string `binding:"required"`
    Email string `binding:"required,email"`
    Age   int    `binding:"min=0,max=150"`
}
```

### 5. 错误处理

```go
// 参数验证错误
if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(400, gin.H{"error": err.Error()})
    return
}

// 业务逻辑错误
result := db.DB.First(&user, id)
if result.Error != nil {
    c.JSON(404, gin.H{"error": "未找到"})
    return
}
```

## 🗄️ 数据库操作

本项目使用 GORM 和 SQLite。了解更多，查看以下操作示例：

### 创建记录

```go
user := models.User{Name: "张三", Email: "test@example.com"}
db.DB.Create(&user)
```

### 查询记录

```go
// 查询单条
var user models.User
db.DB.First(&user, id)

// 查询多条
var users []models.User
db.DB.Find(&users)

// 条件查询
db.DB.Where("age > ?", 18).Find(&users)
```

### 更新记录

```go
db.DB.Model(&user).Updates(updateData)
```

### 删除记录

```go
// 软删除（不真正删除，只标记删除）
db.DB.Delete(&user)

// 查询时自动排除已删除记录
```

## 📝 项目中的关键文件说明

### main.go

- 应用的入口点
- 初始化 Gin 引擎
- 注册路由和中间件
- 启动服务器

### config/config.go

- 应用配置管理
- 从环境变量读取配置
- 提供默认值

### models/

- 定义数据模型
- 用户模型（user.go）
- 产品模型（product.go）
- 请求/响应结构体定义

### api/

- 处理 HTTP 请求的逻辑
- response.go：统一的响应格式
- user.go：用户 CRUD 操作
- product.go：产品 CRUD 操作
- common.go：通用处理函数

### middleware/

- CORS 中间件：处理跨域请求
- 日志中间件：记录请求信息

### db/

- database.go：数据库初始化和迁移

## 🔍 学习要点

1. **了解 Gin 的基础**
   - 路由定义和处理
   - 中间件机制
   - 请求和响应处理

2. **掌握 Web 开发的最佳实践**
   - RESTful API 设计
   - 错误处理
   - 数据验证

3. **学习数据库操作**
   - GORM 的基本用法
   - 模型定义
   - 数据库迁移

4. **理解项目组织**
   - 清晰的代码结构
   - 分离的关注点
   - 易于维护的代码

## 📚 推荐阅读

- [Gin 官方文档](https://github.com/gin-gonic/gin)
- [GORM 官方文档](https://gorm.io/)
- [RESTful API 设计指南](https://restfulapi.net/)

## 💡 扩展建议

1. **添加认证与授权**
   - 实现 JWT 认证
   - 添加权限检查中间件

2. **添加分页和排序**
   - 列表 API 的分页支持
   - 排序功能

3. **添加缓存**
   - 使用 Redis 缓存热门数据

4. **添加单元测试**
   - 测试 API 端点
   - 测试业务逻辑

5. **部署优化**
   - Docker 容器化
   - 配置文件管理
   - 日志持久化

## 📄 许可证

本项目仅供学习使用。

## ❓ 常见问题

### Q: 如何修改数据库？
A: 修改 `config/config.go` 中的 `DBPath` 或设置环境变量 `DB_PATH`。

### Q: 如何添加新的 API？
A: 
1. 在 `models/` 中定义模型
2. 在 `api/` 中创建处理函数
3. 在 `main.go` 中注册路由

### Q: 如何处理认证？
A: 可以在 `middleware/` 中创建认证中间件，使用 JWT 或 Session。

### Q: 如何进行单元测试？
A: 使用 Go 标准库的 `testing` 包或 `testify` 库编写测试。

---

**祝你学习愉快！** 🎓
