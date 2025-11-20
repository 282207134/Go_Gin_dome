# API 文档

完整的 API 接口文档，包括所有端点、请求/响应格式说明。

## 📌 基础信息

- **基础 URL**: `http://localhost:8080`
- **API 版本**: v1
- **内容类型**: `application/json`
- **响应格式**: JSON

## 📋 通用响应格式

所有 API 响应都遵循以下格式：

### 成功响应

```json
{
  "code": 0,
  "message": "操作成功的消息",
  "data": {}
}
```

### 错误响应

```json
{
  "code": 400,
  "message": "错误信息描述",
  "data": null
}
```

### 状态码说明

| Code | 说明 |
|------|------|
| 0 | 成功 |
| 1 | 业务错误 |
| 400 | 参数错误 |
| 404 | 资源不存在 |
| 500 | 服务器错误 |

## 🏥 健康检查

### 获取服务状态

检查服务器是否正常运行。

**请求**
```
GET /api/v1/health
```

**响应示例**
```json
{
  "code": 0,
  "message": "服务运行正常",
  "data": {
    "status": "ok"
  }
}
```

---

## 👥 用户接口

### 1. 获取所有用户

获取系统中所有用户的列表。

**请求**
```
GET /api/v1/users
```

**查询参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| 无 | - | - | - |

**响应示例**
```json
{
  "code": 0,
  "message": "获取成功",
  "data": {
    "items": [
      {
        "id": 1,
        "name": "张三",
        "email": "zhangsan@example.com",
        "age": 28,
        "phone": "13800138000",
        "address": "北京市朝阳区",
        "created_at": 1699420800000,
        "updated_at": 1699420800000
      },
      {
        "id": 2,
        "name": "李四",
        "email": "lisi@example.com",
        "age": 32,
        "phone": "13800138001",
        "address": "上海市浦东新区",
        "created_at": 1699507200000,
        "updated_at": 1699507200000
      }
    ],
    "total": 2
  }
}
```

**状态码**
- `200`: 成功

---

### 2. 获取单个用户

根据用户 ID 获取用户详情。

**请求**
```
GET /api/v1/users/:id
```

**路径参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| id | number | 是 | 用户 ID |

**响应示例**
```json
{
  "code": 0,
  "message": "获取成功",
  "data": {
    "id": 1,
    "name": "张三",
    "email": "zhangsan@example.com",
    "age": 28,
    "phone": "13800138000",
    "address": "北京市朝阳区",
    "created_at": 1699420800000,
    "updated_at": 1699420800000
  }
}
```

**错误响应**
```json
{
  "code": 404,
  "message": "用户不存在",
  "data": null
}
```

**状态码**
- `200`: 成功
- `404`: 用户不存在

---

### 3. 创建用户

创建一个新的用户。

**请求**
```
POST /api/v1/users
```

**请求头**
```
Content-Type: application/json
```

**请求体**

| 字段名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| name | string | 是 | 用户名称 |
| email | string | 是 | 用户邮箱（必须是有效的邮箱格式） |
| age | number | 否 | 用户年龄（0-150） |
| phone | string | 否 | 电话号码 |
| address | string | 否 | 用户地址 |

**请求示例**
```json
{
  "name": "王五",
  "email": "wangwu@example.com",
  "age": 25,
  "phone": "13800138002",
  "address": "深圳市南山区"
}
```

**响应示例**
```json
{
  "code": 0,
  "message": "用户创建成功",
  "data": {
    "id": 3,
    "name": "王五",
    "email": "wangwu@example.com",
    "age": 25,
    "phone": "13800138002",
    "address": "深圳市南山区",
    "created_at": 1699593600000,
    "updated_at": 1699593600000
  }
}
```

**错误响应**
```json
{
  "code": 400,
  "message": "请求参数错误: Key: 'CreateUserRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag",
  "data": null
}
```

**状态码**
- `200`: 成功
- `400`: 参数错误

---

### 4. 更新用户

更新用户的信息。

**请求**
```
PUT /api/v1/users/:id
```

**路径参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| id | number | 是 | 用户 ID |

**请求体（所有字段可选）**

| 字段名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| name | string | 否 | 用户名称 |
| email | string | 否 | 用户邮箱 |
| age | number | 否 | 用户年龄 |
| phone | string | 否 | 电话号码 |
| address | string | 否 | 用户地址 |

**请求示例**
```json
{
  "age": 26,
  "phone": "13800138003"
}
```

**响应示例**
```json
{
  "code": 0,
  "message": "用户更新成功",
  "data": {
    "id": 3,
    "name": "王五",
    "email": "wangwu@example.com",
    "age": 26,
    "phone": "13800138003",
    "address": "深圳市南山区",
    "created_at": 1699593600000,
    "updated_at": 1699680000000
  }
}
```

**状态码**
- `200`: 成功
- `404`: 用户不存在
- `400`: 参数错误

---

### 5. 删除用户

删除指定的用户（软删除）。

**请求**
```
DELETE /api/v1/users/:id
```

**路径参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| id | number | 是 | 用户 ID |

**响应示例**
```json
{
  "code": 0,
  "message": "用户删除成功",
  "data": null
}
```

**状态码**
- `200`: 成功
- `404`: 用户不存在

---

## 📦 产品接口

### 1. 获取所有产品

获取系统中所有产品的列表。

**请求**
```
GET /api/v1/products
```

**响应示例**
```json
{
  "code": 0,
  "message": "获取成功",
  "data": {
    "items": [
      {
        "id": 1,
        "name": "iPhone 15",
        "description": "苹果最新旗舰手机",
        "price": 7999.00,
        "stock": 50,
        "category": "电子产品",
        "status": "active",
        "created_at": 1699420800000,
        "updated_at": 1699420800000
      }
    ],
    "total": 1
  }
}
```

**状态码**
- `200`: 成功

---

### 2. 获取单个产品

根据产品 ID 获取产品详情。

**请求**
```
GET /api/v1/products/:id
```

**路径参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| id | number | 是 | 产品 ID |

**响应示例**
```json
{
  "code": 0,
  "message": "获取成功",
  "data": {
    "id": 1,
    "name": "iPhone 15",
    "description": "苹果最新旗舰手机",
    "price": 7999.00,
    "stock": 50,
    "category": "电子产品",
    "status": "active",
    "created_at": 1699420800000,
    "updated_at": 1699420800000
  }
}
```

**状态码**
- `200`: 成功
- `404`: 产品不存在

---

### 3. 创建产品

创建一个新的产品。

**请求**
```
POST /api/v1/products
```

**请求体**

| 字段名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| name | string | 是 | 产品名称 |
| description | string | 否 | 产品描述 |
| price | number | 是 | 产品价格（必须 > 0） |
| stock | number | 否 | 库存数量（默认 0） |
| category | string | 否 | 产品类别 |
| status | string | 否 | 产品状态（active/inactive，默认 active） |

**请求示例**
```json
{
  "name": "MacBook Pro",
  "description": "苹果专业级笔记本",
  "price": 12999.00,
  "stock": 20,
  "category": "电子产品",
  "status": "active"
}
```

**响应示例**
```json
{
  "code": 0,
  "message": "产品创建成功",
  "data": {
    "id": 2,
    "name": "MacBook Pro",
    "description": "苹果专业级笔记本",
    "price": 12999.00,
    "stock": 20,
    "category": "电子产品",
    "status": "active",
    "created_at": 1699680000000,
    "updated_at": 1699680000000
  }
}
```

**状态码**
- `200`: 成功
- `400`: 参数错误

---

### 4. 更新产品

更新产品的信息。

**请求**
```
PUT /api/v1/products/:id
```

**路径参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| id | number | 是 | 产品 ID |

**请求体（所有字段可选）**

| 字段名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| name | string | 否 | 产品名称 |
| description | string | 否 | 产品描述 |
| price | number | 否 | 产品价格 |
| stock | number | 否 | 库存数量 |
| category | string | 否 | 产品类别 |
| status | string | 否 | 产品状态 |

**请求示例**
```json
{
  "stock": 18,
  "price": 12899.00
}
```

**响应示例**
```json
{
  "code": 0,
  "message": "产品更新成功",
  "data": {
    "id": 2,
    "name": "MacBook Pro",
    "description": "苹果专业级笔记本",
    "price": 12899.00,
    "stock": 18,
    "category": "电子产品",
    "status": "active",
    "created_at": 1699680000000,
    "updated_at": 1699766400000
  }
}
```

**状态码**
- `200`: 成功
- `404`: 产品不存在
- `400`: 参数错误

---

### 5. 删除产品

删除指定的产品（软删除）。

**请求**
```
DELETE /api/v1/products/:id
```

**路径参数**

| 参数名 | 类型 | 必需 | 说明 |
|-------|------|------|------|
| id | number | 是 | 产品 ID |

**响应示例**
```json
{
  "code": 0,
  "message": "产品删除成功",
  "data": null
}
```

**状态码**
- `200`: 成功
- `404`: 产品不存在

---

## 📊 API 调用示例

### 使用 curl

```bash
# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "age": 28,
    "phone": "13800138000"
  }'

# 获取所有用户
curl http://localhost:8080/api/v1/users

# 更新用户
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "age": 29
  }'

# 删除用户
curl -X DELETE http://localhost:8080/api/v1/users/1
```

### 使用 JavaScript/Node.js

```javascript
// 创建用户
fetch('http://localhost:8080/api/v1/users', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    name: '张三',
    email: 'zhangsan@example.com',
    age: 28,
    phone: '13800138000'
  })
})
  .then(res => res.json())
  .then(data => console.log(data))
  .catch(err => console.error(err));

// 获取所有用户
fetch('http://localhost:8080/api/v1/users')
  .then(res => res.json())
  .then(data => console.log(data.data.items))
  .catch(err => console.error(err));
```

### 使用 Python

```python
import requests
import json

# 创建用户
url = 'http://localhost:8080/api/v1/users'
data = {
    'name': '张三',
    'email': 'zhangsan@example.com',
    'age': 28,
    'phone': '13800138000'
}
response = requests.post(url, json=data)
print(response.json())

# 获取所有用户
response = requests.get(url)
print(response.json())
```

---

## 🔄 API 调用流程示例

以创建产品、查询产品为例的完整流程：

```bash
# 1. 检查服务是否运行
curl http://localhost:8080/api/v1/health

# 2. 创建一个新产品
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "iPhone 15",
    "description": "苹果最新旗舰手机",
    "price": 7999.00,
    "stock": 50,
    "category": "电子产品"
  }'
# 响应包含 id: 1

# 3. 查询刚创建的产品
curl http://localhost:8080/api/v1/products/1

# 4. 获取所有产品列表
curl http://localhost:8080/api/v1/products

# 5. 更新产品信息
curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "stock": 45
  }'

# 6. 删除产品
curl -X DELETE http://localhost:8080/api/v1/products/1
```

---

## 🎓 学习提示

1. **理解 HTTP 方法**
   - GET: 获取数据
   - POST: 创建新数据
   - PUT: 更新数据
   - DELETE: 删除数据

2. **关注响应格式**
   - 所有 API 都遵循统一的响应格式
   - 包含 code、message 和 data 三个字段

3. **处理错误**
   - 根据 HTTP 状态码和响应 code 处理错误
   - 始终检查 code 字段

4. **数据验证**
   - 邮箱格式必须合法
   - 年龄范围 0-150
   - 价格必须大于 0

---

**更多帮助请查看 [README.md](README.md) 和 [LEARNING_GUIDE.md](LEARNING_GUIDE.md)**
