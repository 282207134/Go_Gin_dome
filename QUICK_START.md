# 快速开始指南

## 5 分钟快速启动项目

### 步骤 1：安装依赖

```bash
go mod download
```

### 步骤 2：配置环境（可选）

如果需要自定义配置，可以复制环境配置文件：

```bash
# 复制配置文件
cp .env.example .env

# 编辑配置文件（可选）
# 详细配置指南请查看：KEYS_SETUP_GUIDE.md
```

### 步骤 3：运行应用

```bash
go run main.go
```

你应该看到类似的输出：
```
数据库连接成功
数据库迁移完成
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
[GIN-debug] Loaded HTML Templates (0): 
...
[GIN-debug] Listening and serving HTTP on :8080
```

### 步骤 3：测试 API

在另一个终端窗口执行：

```bash
# 健康检查
curl http://localhost:8080/api/v1/health
```

应返回：
```json
{
  "code": 0,
  "message": "服务运行正常",
  "data": {
    "status": "ok"
  }
}
```

## 常用命令

### 创建用户

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "age": 28,
    "phone": "13800138000",
    "address": "北京市"
  }'
```

### 获取所有用户

```bash
curl http://localhost:8080/api/v1/users
```

### 获取单个用户

```bash
# 将 1 替换为实际的用户 ID
curl http://localhost:8080/api/v1/users/1
```

### 更新用户

```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "age": 29,
    "phone": "13800138001"
  }'
```

### 删除用户

```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

### 创建产品

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "iPhone 15",
    "description": "苹果最新旗舰手机",
    "price": 7999.00,
    "stock": 50,
    "category": "电子产品",
    "status": "active"
  }'
```

### 获取所有产品

```bash
curl http://localhost:8080/api/v1/products
```

## 项目配置

### 修改端口

```bash
# 方式 1：环境变量
export PORT=3000
go run main.go

# 方式 2：直接在 config/config.go 中修改
```

### 修改数据库

```bash
# 修改数据库文件位置
export DB_PATH=./data/my-app.db
go run main.go
```

## 文件说明

| 文件 | 说明 |
|------|------|
| README.md | 项目总体说明和特点 |
| API_DOCS.md | 完整的 API 文档，包含所有端点说明 |
| LEARNING_GUIDE.md | 详细的学习指南，包含核心概念讲解 |
| KEYS_SETUP_GUIDE.md | 密钥配置获取指南，说明如何获取各种密钥 |
| QUICK_START.md | 本文件，5分钟快速开始指南 |
| main.go | 应用入口 |
| config/ | 配置文件 |
| models/ | 数据模型定义 |
| api/ | API 处理函数 |
| middleware/ | 中间件 |
| db/ | 数据库相关 |

## 下一步

1. **查看完整文档**：打开 `README.md` 了解项目概况
2. **学习 API 文档**：查看 `API_DOCS.md` 了解所有 API 端点
3. **系统学习**：按照 `LEARNING_GUIDE.md` 逐步学习
4. **配置密钥**：查看 `KEYS_SETUP_GUIDE.md` 了解如何获取所需密钥
5. **修改代码**：尝试修改代码，增加新功能

## 遇到问题？

### 问题：`go: package github.com/example/gin-learning: invalid import path`

**解决方案**：
1. 确保 `go.mod` 存在
2. 运行 `go mod tidy` 清理依赖

### 问题：端口已被占用

**解决方案**：
```bash
# 使用其他端口
export PORT=3000
go run main.go
```

### 问题：数据库文件损坏

**解决方案**：
```bash
# 删除数据库文件，重新运行会自动创建
rm app.db
go run main.go
```

## 构建可执行文件

```bash
# 构建
go build -o gin-app

# 运行可执行文件
./gin-app
```

## 了解更多

- 详细文档：[README.md](README.md)
- API 文档：[API_DOCS.md](API_DOCS.md)
- 学习指南：[LEARNING_GUIDE.md](LEARNING_GUIDE.md)
- 密钥配置指南：[KEYS_SETUP_GUIDE.md](KEYS_SETUP_GUIDE.md)
- Gin 官网：https://gin-gonic.com/

---

**祝你使用愉快！** 🎉
