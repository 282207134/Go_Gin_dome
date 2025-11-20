# 获取配置密钥指南

本指南将帮助你了解如何获取项目所需的各种密钥和配置信息。

## 📋 配置概览

根据 `.env.example` 文件，项目需要以下类型的配置：

- **JWT 认证密钥** - 用于生成和验证 JWT token
- **Redis 凭据** - 如果使用 Redis 作为缓存（可选）
- **数据库配置** - SQLite 数据库路径配置
- **第三方服务密钥** - 如果集成外部服务（可选）

## 🔐 JWT 密钥获取指南

### 什么是 JWT 密钥？

JWT (JSON Web Token) 密钥用于签署和验证用户的认证令牌，确保令牌的安全性和完整性。

### 如何生成安全的 JWT 密钥？

#### 方法 1：使用 OpenSSL（推荐）

```bash
# 生成 256 位的随机密钥
openssl rand -base64 32

# 生成更长的密钥（更安全）
openssl rand -base64 64
```

#### 方法 2：使用 Python

```python
import secrets
print(secrets.token_urlsafe(32))
print(secrets.token_hex(32))
```

#### 方法 3：使用 Node.js

```javascript
const crypto = require('crypto');
console.log(crypto.randomBytes(32).toString('base64'));
```

#### 方法 4：使用在线工具（仅用于开发环境）

访问以下网站生成随机密钥：
- https://randomkeygen.com/
- https://www.allkeysgenerator.com/

### JWT 密钥安全要求

- **长度**：至少 32 个字符
- **复杂度**：包含大小写字母、数字和特殊字符
- **唯一性**：每个项目使用不同的密钥
- **保密性**：不要在代码中硬编码，使用环境变量

### 配置示例

```bash
# 在 .env 文件中
JWT_SECRET=your-generated-secret-key-here
JWT_EXPIRY=24
```

## 🗄️ Redis 配置指南

### Redis 是什么？

Redis 是一个开源的内存数据结构存储系统，可用作数据库、缓存和消息代理。

### 如何获取 Redis？

#### 选项 1：本地安装 Redis

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install redis-server
sudo systemctl start redis
sudo systemctl enable redis
```

**CentOS/RHEL:**
```bash
sudo yum install epel-release
sudo yum install redis
sudo systemctl start redis
sudo systemctl enable redis
```

**macOS:**
```bash
brew install redis
brew services start redis
```

**Windows:**
下载 Redis for Windows 或使用 WSL

#### 选项 2：使用 Docker

```bash
# 拉取并运行 Redis 容器
docker run -d -p 6379:6379 --name redis redis:latest

# 或使用 docker-compose
echo 'version: "3"
services:
  redis:
    image: redis:latest
    ports:
      - "6379:6379"' > docker-compose.yml

docker-compose up -d
```

#### 选项 3：使用云服务

**阿里云 Redis:**
1. 访问 https://www.aliyun.com/product/rds/kvstore
2. 注册/登录阿里云账号
3. 创建 Redis 实例
4. 获取连接信息

**腾讯云 Redis:**
1. 访问 https://cloud.tencent.com/product/redis
2. 注册/登录腾讯云账号
3. 创建 Redis 实例
4. 获取连接信息

**AWS ElastiCache:**
1. 访问 AWS 控制台
2. 导航到 ElastiCache 服务
3. 创建 Redis 集群
4. 获取端点和认证信息

### Redis 配置示例

```bash
# 本地 Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# 云服务 Redis（示例）
REDIS_HOST=your-redis-cluster.endpoint.com
REDIS_PORT=6379
REDIS_PASSWORD=your-redis-password
REDIS_DB=0
```

## 🗃️ 数据库配置指南

### SQLite 配置

本项目默认使用 SQLite，无需外部数据库服务。

#### 配置说明

```bash
# 数据库文件路径
DB_PATH=./app.db

# 自定义路径
DB_PATH=./data/my-app.db
DB_PATH=/var/lib/gin-app/app.db
```

#### 数据库文件权限

```bash
# 确保应用有写入权限
chmod 666 app.db
touch app.db
chmod 666 app.db
```

### 其他数据库选项（扩展）

如果需要使用其他数据库：

#### MySQL

1. **本地安装 MySQL**
```bash
# Ubuntu
sudo apt install mysql-server
sudo mysql_secure_installation
```

2. **云数据库服务**
   - 阿里云 RDS MySQL
   - 腾讯云 MySQL
   - AWS RDS

#### PostgreSQL

1. **本地安装 PostgreSQL**
```bash
# Ubuntu
sudo apt install postgresql postgresql-contrib
sudo -u postgres createuser --interactive
```

2. **云数据库服务**
   - 阿里云 RDS PostgreSQL
   - 腾讯云 PostgreSQL
   - AWS RDS

## 🔧 API 密钥配置指南

### 如果集成第三方服务

#### 阿里云服务

1. **访问阿里云控制台**：https://console.aliyun.com/
2. **创建 AccessKey**：
   - 点击右上角头像 → AccessKey 管理
   - 创建新的 AccessKey
   - 保存 AccessKey ID 和 AccessKey Secret

3. **常用服务密钥获取**：
   - **OSS 对象存储**：创建 Bucket 后获取 Endpoint
   - **SMS 短信服务**：申请签名和模板
   - **邮件推送**：配置发信域名

#### 腾讯云服务

1. **访问腾讯云控制台**：https://console.cloud.tencent.com/
2. **获取 API 密钥**：
   - 访问管理中心 → 访问管理 → API 密钥管理
   - 创建新密钥

#### 微信开发

1. **小程序/公众号密钥**：
   - 登录微信公众平台
   - 开发 → 开发管理 → 开发设置
   - 获取 AppID 和 AppSecret

2. **微信支付密钥**：
   - 登录微信支付商户平台
   - 账户中心 → API 安全
   - 设置 API 密钥

## 🛡️ 安全最佳实践

### 密钥管理

1. **使用环境变量**
```bash
# 不要在代码中硬编码密钥
export JWT_SECRET="your-secret-here"
export REDIS_PASSWORD="redis-password-here"
```

2. **使用 .env 文件**
```bash
# 复制示例文件
cp .env.example .env

# 编辑配置
vim .env
```

3. **生产环境注意事项**
- 使用强密码和长密钥
- 定期轮换密钥
- 不要将 .env 文件提交到版本控制
- 使用密钥管理服务（如 HashiCorp Vault）

### 密钥存储位置

#### 开发环境
- `.env` 文件（确保在 .gitignore 中）
- 本地环境变量

#### 生产环境
- 云服务商的密钥管理服务
- 容器编排平台的密钥管理
- 专门的密钥管理工具

## 📝 配置检查清单

在部署前，请确认以下配置：

### 必需配置
- [ ] JWT_SECRET 已设置且足够复杂
- [ ] DB_PATH 路径正确且有写权限
- [ ] PORT 端口未被占用

### 可选配置
- [ ] Redis 连接信息（如果使用 Redis）
- [ ] 第三方服务 API 密钥（如果集成外部服务）
- [ ] CORS 配置适合生产环境
- [ ] 日志级别和输出配置

### 安全检查
- [ ] .env 文件已在 .gitignore 中
- [ ] 生产环境使用 HTTPS
- [ ] 密钥长度和复杂度符合要求
- [ ] 定期备份配置和密钥

## 🆘 常见问题

### Q: 如何测试配置是否正确？

A: 运行应用并查看启动日志：
```bash
go run main.go
```

### Q: 忘记了 Redis 密码怎么办？

A: 
1. 本地 Redis：编辑 `redis.conf` 文件或重启无密码模式
2. 云服务：在控制台重置密码

### Q: JWT 密钥泄露了怎么办？

A: 
1. 立即生成新的 JWT 密钥
2. 使所有现有 token 失效
3. 通知用户重新登录

### Q: 如何在不同环境使用不同配置？

A: 
```bash
# 开发环境
export ENV=dev
export DB_PATH=./dev.db

# 生产环境  
export ENV=prod
export DB_PATH=/var/data/app.db
```

## 📚 参考资源

- [JWT 官方文档](https://jwt.io/)
- [Redis 官方文档](https://redis.io/documentation)
- [Go 环境变量管理](https://pkg.go.dev/os)
- [云服务商文档]
  - [阿里云文档中心](https://help.aliyun.com/)
  - [腾讯云文档](https://cloud.tencent.com/document/product)
  - [AWS 文档](https://docs.aws.amazon.com/)

---

**💡 提示**：如果你在使用过程中遇到其他配置问题，请查看项目的其他文档文件或在社区寻求帮助。