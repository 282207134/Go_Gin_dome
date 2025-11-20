# Gin 学习项目 Dockerfile
# 用于构建和运行 Docker 容器

# 第一阶段：构建阶段
FROM golang:1.21-alpine AS builder

LABEL maintainer="Gin Learning Project"

# 设置工作目录
WORKDIR /app

# 复制 go.mod 和 go.sum
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制项目文件
COPY . .

# 编译应用
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o gin-app main.go

# 第二阶段：运行阶段
FROM alpine:latest

# 安装 ca-certificates 用于 HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从构建阶段复制可执行文件
COPY --from=builder /app/gin-app .

# 暴露端口
EXPOSE 8080

# 设置环境变量
ENV PORT=8080
ENV ENV=prod
ENV DB_PATH=/app/data/app.db

# 创建数据目录
RUN mkdir -p /app/data

# 启动应用
CMD ["./gin-app"]
