# 项目结构详解

这个文档详细解释了项目的每个文件和目录的作用。

## 📁 完整的项目目录结构

```
gin-learning-project/
├── main.go                 # 应用程序入口文件
├── go.mod                  # Go 模块定义
├── go.sum                  # 依赖版本锁定（自动生成）
├── .gitignore             # Git 忽略文件配置
├── app.db                 # SQLite 数据库文件（运行后自动生成）
│
├── README.md              # 项目总体说明
├── QUICK_START.md         # 5 分钟快速开始
├── API_DOCS.md            # 完整的 API 文档
├── LEARNING_GUIDE.md      # 详细的学习指南
├── PROJECT_STRUCTURE.md   # 本文件，项目结构说明
│
├── config/                # 📁 配置模块
│   └── config.go          # 应用配置管理
│
├── models/                # 📁 数据模型模块
│   ├── user.go            # 用户模型定义
│   └── product.go         # 产品模型定义
│
├── db/                    # 📁 数据库模块
│   └── database.go        # 数据库初始化和迁移
│
├── api/                   # 📁 API 处理模块
│   ├── response.go        # 统一响应格式定义
│   ├── common.go          # 通用 API 处理函数
│   ├── user.go            # 用户相关 API 处理
│   └── product.go         # 产品相关 API 处理
│
├── middleware/            # 📁 中间件模块
│   ├── cors.go            # CORS 跨域中间件
│   └── logger.go          # 请求日志中间件
│
├── examples/              # 📁 示例代码
│   ├── README.md          # 示例说明文档
│   ├── simple_server.go   # 简单服务器示例
│   ├── middleware_example.go    # 中间件示例
│   └── database_example.go      # 数据库操作示例
│
└── public/                # 📁 静态文件目录（可选）
    └── （存放 CSS、JS、图片等）
```

## 📄 核心文件详解

### 1. main.go
**应用程序入口**

```go
// 作用：
// - 初始化数据库
// - 创建 Gin 引擎
// - 注册所有路由
// - 启动 HTTP 服务器

// 包含的关键内容：
// - 中间件注册
// - 路由分组
// - 路由定义
// - 服务器启动
```

**调用关系：**
```
main()
  ├── init() → db.InitDB() → models 创建表
  ├── gin.Default() → 创建引擎
  ├── r.Use() → 注册全局中间件
  ├── r.Group() → 创建路由组
  │   ├── userRoutes → user API 处理
  │   └── productRoutes → product API 处理
  └── r.Run() → 启动服务
```

### 2. config/config.go
**应用配置管理**

```go
// 作用：
// - 定义应用配置结构
// - 从环境变量读取配置
// - 提供默认值

// 暴露的变量：
var AppConfig *Config

// 包含的配置项：
// - Port: 服务器端口（默认 8080）
// - Env: 运行环境（dev/prod）
// - DBPath: 数据库文件路径
```

**使用方式：**
```go
import "github.com/example/gin-learning/config"

port := config.AppConfig.Port
```

### 3. models/ 目录
**数据模型定义**

#### models/user.go
```go
// 定义 User 模型
// - 数据库表字段
// - 字段验证规则
// - 请求/响应结构体

type User struct {
    ID        uint      // 用户 ID（主键）
    Name      string    // 用户名
    Email     string    // 邮箱（唯一）
    Age       int       // 年龄
    Phone     string    // 电话
    Address   string    // 地址
    CreatedAt int64     // 创建时间
    UpdatedAt int64     // 更新时间
    DeletedAt DeletedAt // 删除时间（软删除）
}

// 相关结构体：
type CreateUserRequest struct { }  // 创建用户请求
type UpdateUserRequest struct { }  // 更新用户请求
```

#### models/product.go
```go
// 定义 Product 模型
// 结构类似于 User 模型

type Product struct {
    ID          uint
    Name        string
    Description string
    Price       float64
    Stock       int
    Category    string
    Status      string
    CreatedAt   int64
    UpdatedAt   int64
    DeletedAt   DeletedAt
}

// 相关结构体：
type CreateProductRequest struct { }
type UpdateProductRequest struct { }
```

### 4. db/database.go
**数据库初始化和管理**

```go
// 作用：
// - 建立数据库连接
// - 执行数据库迁移
// - 提供全局 DB 实例

// 全局变量：
var DB *gorm.DB

// 主要函数：
func InitDB()          // 初始化数据库
func migrateDB()       // 执行迁移
func CloseDB()         // 关闭连接
```

**初始化流程：**
```
InitDB()
  ├── 使用 SQLite 驱动连接数据库
  ├── 检查连接是否成功
  └── 执行迁移：
      ├── User 表迁移
      └── Product 表迁移
```

### 5. api/ 目录
**API 处理函数**

#### api/response.go
```go
// 定义统一的响应格式

type Response struct {
    Code    int         // 状态码（0=成功）
    Message string      // 消息
    Data    interface{} // 数据
}

// 辅助函数：
func SuccessResponse()      // 成功响应
func ErrorResponse()        // 错误响应
func SuccessListResponse()  // 列表响应
```

#### api/user.go
```go
// 用户相关 API 处理函数

func GetUsers()          // 获取所有用户
func GetUserByID()       // 根据 ID 获取用户
func CreateUser()        // 创建用户
func UpdateUser()        // 更新用户
func DeleteUser()        // 删除用户
```

#### api/product.go
```go
// 产品相关 API 处理函数

func GetProducts()       // 获取所有产品
func GetProductByID()    // 根据 ID 获取产品
func CreateProduct()     // 创建产品
func UpdateProduct()     // 更新产品
func DeleteProduct()     // 删除产品
```

#### api/common.go
```go
// 通用 API 处理函数

func HealthCheck()  // 健康检查
func NotFound()     // 404 处理
```

### 6. middleware/ 目录
**中间件**

#### middleware/cors.go
```go
// CORS（跨域资源共享）中间件
// 处理跨域请求

func CORSMiddleware() gin.HandlerFunc {
    // 设置 CORS 响应头
    // 允许跨域请求
}
```

#### middleware/logger.go
```go
// 请求日志中间件
// 记录每个请求的信息

func RequestLogMiddleware() gin.HandlerFunc {
    // 记录请求方法、路径、状态码、耗时
}
```

## 🔄 请求处理流程

以"创建用户"为例的完整流程：

```
1. HTTP 请求到达
   POST /api/v1/users
   Content-Type: application/json
   {
     "name": "张三",
     "email": "test@example.com",
     "age": 28
   }

2. 中间件处理（按顺序）
   ├── CORSMiddleware - 处理跨域
   ├── RequestLogMiddleware - 记录日志
   └── 继续

3. 路由匹配
   → router.Group("/api/v1")
   → Group("/users")
   → POST → CreateUser 处理函数

4. 处理函数（CreateUser）
   ├── 获取请求体
   ├── 验证数据
   │   ├── name 不为空
   │   ├── email 格式有效
   │   ├── age 在 0-150 范围
   │   └── 验证失败 → 返回 400 错误
   ├── 创建 User 对象
   ├── 保存到数据库
   │   ├── db.Create(&user)
   │   ├── 自动生成 ID
   │   ├── 自动记录创建时间
   │   └── 可能出错 → 返回 500 错误
   └── 返回成功响应

5. 返回响应
   {
     "code": 0,
     "message": "用户创建成功",
     "data": {
       "id": 1,
       "name": "张三",
       "email": "test@example.com",
       "age": 28,
       ...
     }
   }

6. 中间件返回处理
   ├── RequestLogMiddleware - 记录响应时间
   └── 响应返回给客户端
```

## 🎯 代码依赖关系

```
main.go
├── config.go          → 读取配置
├── db/database.go     → 初始化数据库
│   └── models/        → 使用模型定义
├── middleware/        → 使用中间件
└── api/               → 路由处理

api/
├── response.go        → 定义响应格式
├── user.go           → 使用 models 和 db
└── product.go        → 使用 models 和 db

models/
├── user.go           → 定义 User 模型
└── product.go        → 定义 Product 模型

middleware/
├── cors.go           → 实现 CORS 中间件
└── logger.go         → 实现日志中间件
```

## 📊 数据流向

```
客户端请求
    ↓
HTTP 服务器（Gin）
    ↓
中间件处理
    ↓
路由匹配
    ↓
处理函数
    ↓
验证输入
    ↓
数据库操作（GORM）
    ↓
SQLite 数据库
    ↓
构造响应
    ↓
返回给客户端
```

## 🔑 关键概念映射

| 概念 | 对应文件 | 说明 |
|------|---------|------|
| 配置管理 | config/ | 应用配置的集中管理 |
| 数据模型 | models/ | 定义业务实体的结构 |
| 数据持久化 | db/ | 数据库连接和操作 |
| API 接口 | api/ | HTTP 端点的实现 |
| 横切关注点 | middleware/ | 日志、认证、CORS 等 |
| 业务逻辑 | api/ | 各个 API 端点的实现 |
| 响应格式 | api/response.go | 统一的 API 响应 |

## 📈 扩展指南

### 添加新的模型

1. 在 `models/` 中创建新文件，定义模型
2. 在 `db/database.go` 的 `migrateDB()` 中添加迁移
3. 完成

### 添加新的 API 端点

1. 在 `api/` 中创建处理函数
2. 在 `main.go` 中注册路由
3. 完成

### 添加新的中间件

1. 在 `middleware/` 中创建中间件函数
2. 在 `main.go` 中使用 `r.Use()` 或 `group.Use()` 注册
3. 完成

## 🧪 测试文件位置建议

创建 `tests/` 目录存放测试文件：

```
tests/
├── api_test.go         # API 测试
├── db_test.go          # 数据库测试
└── middleware_test.go  # 中间件测试
```

---

**理解项目结构是开发的第一步。逐步阅读每个文件，你会对项目有深入的理解！** 🚀
