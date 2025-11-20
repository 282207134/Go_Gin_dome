#!/bin/bash

# Gin 项目 API 测试脚本
# 这个脚本包含了所有 API 的测试用例
# 使用: bash test_api.sh

# 定义颜色常量（用于美化输出）
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# API 基础 URL
API_URL="http://localhost:8080/api/v1"

# 计数器
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# 打印测试标题
print_title() {
    echo -e "${BLUE}================================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}================================================${NC}"
}

# 打印测试项
print_test() {
    echo -e "${YELLOW}测试: $1${NC}"
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

# 打印成功
print_success() {
    echo -e "${GREEN}✓ 成功${NC}\n"
    PASSED_TESTS=$((PASSED_TESTS + 1))
}

# 打印失败
print_failure() {
    echo -e "${RED}✗ 失败${NC}\n"
    FAILED_TESTS=$((FAILED_TESTS + 1))
}

# 打印统计
print_summary() {
    echo -e "${BLUE}================================================${NC}"
    echo -e "${BLUE}测试统计${NC}"
    echo -e "${BLUE}================================================${NC}"
    echo -e "总测试数: $TOTAL_TESTS"
    echo -e "${GREEN}成功: $PASSED_TESTS${NC}"
    echo -e "${RED}失败: $FAILED_TESTS${NC}"
    echo -e "${BLUE}成功率: $(echo "scale=2; $PASSED_TESTS*100/$TOTAL_TESTS" | bc)%${NC}"
}

# 检查服务器是否运行
print_test "服务器连接"
if curl -s "$API_URL/health" > /dev/null; then
    print_success
else
    echo -e "${RED}错误：无法连接到服务器！${NC}"
    echo -e "${RED}请确保服务器正在运行: go run main.go${NC}"
    exit 1
fi

# ===== 健康检查 =====
print_title "1. 健康检查"

print_test "GET /health"
RESPONSE=$(curl -s "$API_URL/health")
echo "$RESPONSE" | jq '.' 2>/dev/null > /dev/null && print_success || print_failure

# ===== 用户 API 测试 =====
print_title "2. 用户 API 测试"

# 创建用户 1
print_test "POST /users - 创建用户 1"
USER1_ID=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "张三",
    "email": "zhangsan@example.com",
    "age": 28,
    "phone": "13800138000",
    "address": "北京市朝阳区"
  }' | jq -r '.data.id' 2>/dev/null)

if [[ "$USER1_ID" =~ ^[0-9]+$ ]]; then
    echo "用户 ID: $USER1_ID"
    print_success
else
    print_failure
fi

# 创建用户 2
print_test "POST /users - 创建用户 2"
USER2_ID=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "李四",
    "email": "lisi@example.com",
    "age": 32,
    "phone": "13800138001",
    "address": "上海市浦东新区"
  }' | jq -r '.data.id' 2>/dev/null)

if [[ "$USER2_ID" =~ ^[0-9]+$ ]]; then
    echo "用户 ID: $USER2_ID"
    print_success
else
    print_failure
fi

# 获取所有用户
print_test "GET /users - 获取所有用户"
USER_COUNT=$(curl -s "$API_URL/users" | jq '.data.total' 2>/dev/null)
echo "用户总数: $USER_COUNT"
if [[ "$USER_COUNT" =~ ^[0-9]+$ ]] && [ "$USER_COUNT" -ge 2 ]; then
    print_success
else
    print_failure
fi

# 获取单个用户
print_test "GET /users/:id - 获取用户 $USER1_ID"
USER_NAME=$(curl -s "$API_URL/users/$USER1_ID" | jq -r '.data.name' 2>/dev/null)
echo "用户名: $USER_NAME"
if [ "$USER_NAME" = "张三" ]; then
    print_success
else
    print_failure
fi

# 更新用户
print_test "PUT /users/:id - 更新用户 $USER1_ID"
UPDATE_AGE=$(curl -s -X PUT "$API_URL/users/$USER1_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "age": 29,
    "phone": "13800138002"
  }' | jq -r '.data.age' 2>/dev/null)

if [ "$UPDATE_AGE" = "29" ]; then
    print_success
else
    print_failure
fi

# 删除用户
print_test "DELETE /users/:id - 删除用户 $USER2_ID"
DELETE_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$API_URL/users/$USER2_ID")
if [ "$DELETE_CODE" = "200" ]; then
    print_success
else
    print_failure
fi

# ===== 产品 API 测试 =====
print_title "3. 产品 API 测试"

# 创建产品 1
print_test "POST /products - 创建产品 1"
PRODUCT1_ID=$(curl -s -X POST "$API_URL/products" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "iPhone 15",
    "description": "苹果最新旗舰手机",
    "price": 7999.00,
    "stock": 50,
    "category": "电子产品",
    "status": "active"
  }' | jq -r '.data.id' 2>/dev/null)

if [[ "$PRODUCT1_ID" =~ ^[0-9]+$ ]]; then
    echo "产品 ID: $PRODUCT1_ID"
    print_success
else
    print_failure
fi

# 创建产品 2
print_test "POST /products - 创建产品 2"
PRODUCT2_ID=$(curl -s -X POST "$API_URL/products" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "MacBook Pro",
    "description": "苹果专业级笔记本",
    "price": 12999.00,
    "stock": 20,
    "category": "电子产品",
    "status": "active"
  }' | jq -r '.data.id' 2>/dev/null)

if [[ "$PRODUCT2_ID" =~ ^[0-9]+$ ]]; then
    echo "产品 ID: $PRODUCT2_ID"
    print_success
else
    print_failure
fi

# 获取所有产品
print_test "GET /products - 获取所有产品"
PRODUCT_COUNT=$(curl -s "$API_URL/products" | jq '.data.total' 2>/dev/null)
echo "产品总数: $PRODUCT_COUNT"
if [[ "$PRODUCT_COUNT" =~ ^[0-9]+$ ]] && [ "$PRODUCT_COUNT" -ge 2 ]; then
    print_success
else
    print_failure
fi

# 获取单个产品
print_test "GET /products/:id - 获取产品 $PRODUCT1_ID"
PRODUCT_NAME=$(curl -s "$API_URL/products/$PRODUCT1_ID" | jq -r '.data.name' 2>/dev/null)
echo "产品名: $PRODUCT_NAME"
if [ "$PRODUCT_NAME" = "iPhone 15" ]; then
    print_success
else
    print_failure
fi

# 更新产品
print_test "PUT /products/:id - 更新产品 $PRODUCT1_ID"
UPDATE_PRICE=$(curl -s -X PUT "$API_URL/products/$PRODUCT1_ID" \
  -H "Content-Type: application/json" \
  -d '{
    "price": 7499.00,
    "stock": 45
  }' | jq -r '.data.price' 2>/dev/null)

if [ "$UPDATE_PRICE" = "7499" ]; then
    print_success
else
    print_failure
fi

# 删除产品
print_test "DELETE /products/:id - 删除产品 $PRODUCT2_ID"
DELETE_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$API_URL/products/$PRODUCT2_ID")
if [ "$DELETE_CODE" = "200" ]; then
    print_success
else
    print_failure
fi

# ===== 错误处理测试 =====
print_title "4. 错误处理测试"

# 测试 404 错误
print_test "GET /unknown - 测试不存在的路由"
NOT_FOUND=$(curl -s "$API_URL/unknown" | jq '.code' 2>/dev/null)
if [ "$NOT_FOUND" = "404" ]; then
    print_success
else
    print_failure
fi

# 测试参数验证错误
print_test "POST /users - 测试参数验证（缺少必填字段）"
ERROR_CODE=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{"name": "test"}' | jq '.code' 2>/dev/null)

if [ "$ERROR_CODE" = "400" ]; then
    print_success
else
    print_failure
fi

# 测试邮箱格式验证
print_test "POST /users - 测试邮箱格式验证"
EMAIL_ERROR=$(curl -s -X POST "$API_URL/users" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test",
    "email": "invalid-email",
    "age": 25
  }' | jq '.code' 2>/dev/null)

if [ "$EMAIL_ERROR" = "400" ]; then
    print_success
else
    print_failure
fi

# 打印总结
print_summary

# 退出状态码
if [ "$FAILED_TESTS" -eq 0 ]; then
    echo -e "${GREEN}所有测试通过！${NC}"
    exit 0
else
    echo -e "${RED}有 $FAILED_TESTS 个测试失败。${NC}"
    exit 1
fi
