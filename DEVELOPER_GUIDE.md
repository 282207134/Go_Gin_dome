# 开发者指南

这是一份给开发者的完整指南，包含开发、测试、部署等所有内容。

## 📖 文档索引

本项目包含以下文档，根据需要阅读：

| 文档 | 适用人群 | 内容 |
|------|---------|------|
| [README.md](README.md) | 所有人 | 项目概况和特点 |
| [QUICK_START.md](QUICK_START.md) | 快速上手 | 5 分钟快速开始 |
| [API_DOCS.md](API_DOCS.md) | API 使用者 | 完整的 API 文档 |
| [LEARNING_GUIDE.md](LEARNING_GUIDE.md) | 学习者 | 详细的学习指南 |
| [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) | 开发者 | 项目结构详解 |
| [DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md) | 开发者 | 本文件，开发指南 |

## 🚀 开发环境设置

### 要求

- Go 1.21 或更高版本
- Git
- 可选：Make（用于快速命令执行）
- 可选：Docker（用于容器化）

### 初始化项目

```bash
# 克隆或进入项目目录
cd gin-learning-project

# 下载依赖
go mod download

# 或使用 make
make install
```

### 检查环境

```bash
go version
go env

# 查看项目结构
tree -L 2 -I 'vendor|.git'
```

## 🎯 开发工作流

### 1. 启动开发服务器

**方式 1：直接运行**
```bash
go run main.go
```

**方式 2：使用 Make**
```bash
make run
```

**方式 3：使用自定义端口**
```bash
PORT=3000 go run main.go
```

### 2. 测试 API

**在另一个终端运行：**

```bash
# 使用测试脚本
bash test_api.sh

# 或手动使用 curl
curl http://localhost:8080/api/v1/health
```

### 3. 代码修改流程

```
1. 修改代码
   ↓
2. 保存文件（应用会自动重启，如使用热加载）
   ↓
3. 使用 curl 或脚本测试
   ↓
4. 根据测试结果调整
   ↓
5. 完成
```

## 📝 添加新功能

### 添加新的数据模型

**步骤 1：创建模型文件**

在 `models/` 目录中创建新文件，例如 `models/order.go`：

```go
package models

import "gorm.io/gorm"

// Order 订单模型
type Order struct {
    ID        uint      // 订单 ID
    OrderNo   string    // 订单号
    UserID    uint      // 用户 ID（外键）
    TotalPrice float64  // 总价
    Status    string    // 订单状态
    CreatedAt int64     // 创建时间
    UpdatedAt int64     // 更新时间
    DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (Order) TableName() string {
    return "orders"
}

// 请求结构体
type CreateOrderRequest struct {
    UserID     uint    `json:"user_id" binding:"required"`
    TotalPrice float64 `json:"total_price" binding:"required,min=0"`
}
```

**步骤 2：添加数据库迁移**

编辑 `db/database.go`，在 `migrateDB()` 函数中添加：

```go
func migrateDB() {
    // ... 现有的迁移代码 ...
    
    // 新增
    if err := DB.AutoMigrate(&models.Order{}); err != nil {
        log.Fatalf("Order 表迁移失败: %v", err)
    }
}
```

**步骤 3：创建 API 处理函数**

在 `api/` 中创建 `order.go`：

```go
package api

import (
    "github.com/example/gin-learning/db"
    "github.com/example/gin-learning/models"
    "github.com/gin-gonic/gin"
    "net/http"
)

func CreateOrder(c *gin.Context) {
    var req models.CreateOrderRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        ErrorResponse(c, http.StatusBadRequest, 400, "参数错误")
        return
    }
    
    order := models.Order{
        UserID:     req.UserID,
        TotalPrice: req.TotalPrice,
        Status:     "pending",
    }
    
    if result := db.DB.Create(&order); result.Error != nil {
        ErrorResponse(c, http.StatusInternalServerError, 500, "创建失败")
        return
    }
    
    SuccessResponse(c, order, "订单创建成功")
}
```

**步骤 4：注册路由**

编辑 `main.go`，在路由中添加：

```go
orderRoutes := apiGroup.Group("/orders")
{
    orderRoutes.POST("", api.CreateOrder)
    // ... 其他路由
}
```

### 添加新的中间件

**步骤 1：创建中间件文件**

在 `middleware/` 中创建 `auth.go`：

```go
package middleware

import (
    "github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 检查请求头
        token := c.GetHeader("Authorization")
        
        if token == "" {
            c.JSON(401, gin.H{"error": "未授权"})
            c.Abort()
            return
        }
        
        // 验证 token（简化示例）
        if token != "Bearer valid-token" {
            c.JSON(401, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

**步骤 2：在 main.go 中使用**

```go
// 创建受保护的路由组
protected := apiGroup.Group("")
protected.Use(middleware.AuthMiddleware())
{
    protected.DELETE("/users/:id", api.DeleteUser)
    // ... 其他需要认证的路由
}
```

## 🧪 测试

### 单元测试

创建 `api_test.go`：

```go
package api

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestHealthCheck(t *testing.T) {
    // 测试健康检查端点
    // 实现测试逻辑
}
```

### 集成测试

```bash
# 运行完整的测试套件
bash test_api.sh
```

### 手动测试

```bash
# 测试单个端点
curl -X GET http://localhost:8080/api/v1/health

# 测试 POST 请求
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"test","email":"test@example.com","age":25}'
```

## 📦 构建和部署

### 本地构建

```bash
# 使用 go build
go build -o gin-app

# 或使用 make
make build

# 运行构建的应用
./gin-app
```

### 交叉编译

```bash
# Linux 版本
make build-linux

# Windows 版本
make build-windows

# macOS 版本
make build-darwin
```

### Docker 部署

**构建 Docker 镜像：**
```bash
docker build -t gin-app:latest .
```

**运行容器：**
```bash
docker run -p 8080:8080 gin-app:latest
```

**使用 Docker Compose：**

创建 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - ENV=prod
    volumes:
      - ./data:/app/data
```

运行：
```bash
docker-compose up
```

## 🔍 调试技巧

### 1. 使用日志

```go
import "log"

// 打印日志
log.Println("调试信息:", variable)
log.Printf("详细信息: %+v\n", variable)
```

### 2. 使用 Postman

- 下载 [Postman](https://www.postman.com/)
- 导入 API 集合
- 进行交互式测试

### 3. 使用 VS Code 调试

在 `.vscode/launch.json` 中添加：

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch",
            "type": "go",
            "request": "launch",
            "mode": "debug",
            "program": "${fileDirname}",
            "env": {},
            "args": []
        }
    ]
}
```

### 4. 使用 go run 的 -x 参数

```bash
go run -x main.go  # 显示详细的执行过程
```

## 🛠️ 常见任务

### 清理项目

```bash
# 删除生成的文件
make clean

# 删除 go.sum（会重新生成）
rm go.sum
```

### 格式化代码

```bash
# 格式化所有 Go 文件
make fmt

# 或
go fmt ./...
```

### 检查代码

```bash
# 使用 go vet
go vet ./...

# 使用 golangci-lint
make lint
```

### 更新依赖

```bash
# 检查可用的更新
go list -u -m all

# 更新特定依赖
go get -u github.com/gin-gonic/gin

# 更新所有依赖
go get -u ./...

# 清理依赖
go mod tidy
```

## 📊 性能优化

### 1. 启用 HTTPS

修改 `main.go`：

```go
r.RunTLS(":443", "/path/to/cert.pem", "/path/to/key.pem")
```

### 2. 启用 Gzip 压缩

```go
import "github.com/gin-contrib/gzip"

r.Use(gzip.Gzip(gzip.DefaultCompression))
```

### 3. 连接池配置

在 `db/database.go` 中：

```go
sqlDB, _ := DB.DB()
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
sqlDB.SetConnMaxLifetime(time.Hour)
```

### 4. 缓存策略

```go
import "github.com/gin-contrib/cache"
import "github.com/gin-contrib/cache/persistence"

// 使用内存缓存
store := persistence.NewInMemoryStore(time.Minute)
r.GET("/users", cache.CachePage(store, time.Minute, api.GetUsers))
```

## 🔒 安全建议

### 1. 输入验证

始终验证用户输入：

```go
type User struct {
    Name  string `json:"name" binding:"required,min=2,max=50"`
    Email string `json:"email" binding:"required,email"`
    Age   int    `json:"age" binding:"min=0,max=150"`
}
```

### 2. SQL 注入防护

使用 GORM 的参数化查询：

```go
// ✓ 正确
var user User
db.Where("email = ?", email).First(&user)

// ✗ 错误
db.Where("email = '" + email + "'").First(&user)
```

### 3. 认证和授权

实现 JWT 认证：

```go
import "github.com/golang-jwt/jwt"

func generateToken(userID uint) string {
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": userID,
        "exp": time.Now().Add(24 * time.Hour).Unix(),
    })
    tokenString, _ := token.SignedString([]byte("secret"))
    return tokenString
}
```

### 4. 环境变量

使用 `.env` 文件管理敏感信息：

```bash
# .env
DB_PASSWORD=secure-password
JWT_SECRET=your-secret-key
```

## 📚 推荐资源

- [Gin 官方文档](https://gin-gonic.com/)
- [GORM 完整指南](https://gorm.io/)
- [Go 最佳实践](https://go.dev/doc/)
- [REST API 设计最佳实践](https://restfulapi.net/)
- [OWASP Web 安全](https://owasp.org/www-project-top-ten/)

## ❓ 常见问题

### Q: 如何修改数据库？

A: 在 `config/config.go` 中修改 `DBPath`，或设置环境变量 `DB_PATH`。

### Q: 如何添加 HTTPS？

A: 使用 `r.RunTLS()` 而不是 `r.Run()`，需要证书文件。

### Q: 如何处理并发请求？

A: Gin 天生支持并发，但需要确保数据库连接池配置正确。

### Q: 如何实现日志持久化？

A: 使用第三方库如 `logrus` 或 `zap`。

### Q: 如何做性能测试？

A: 使用 `wrk` 或 `ab` 工具进行负载测试。

## 🎓 学习路径

```
初级阶段
  ↓
了解 HTTP 和 REST 概念
  ↓
学习 Gin 基础（路由、中间件）
  ↓
中级阶段
  ↓
学习数据库操作（GORM）
  ↓
实现 CRUD 操作
  ↓
高级阶段
  ↓
认证和授权
  ↓
性能优化
  ↓
安全加固
  ↓
部署上线
```

## 💡 最佳实践

1. **代码组织**：按功能模块组织代码
2. **错误处理**：总是检查错误，提供有意义的错误信息
3. **测试**：编写单元测试和集成测试
4. **文档**：编写清晰的注释和文档
5. **版本控制**：使用 Git 管理代码版本
6. **安全**：验证输入，保护敏感信息
7. **性能**：监控性能指标，及时优化
8. **日志**：记录重要事件和错误

---

**祝开发愉快！如有问题，查看相关文档或官方资源。** 🚀
