#!/bin/bash
# Phase 3 集成测试脚本
# 用途：测试真实的 OpenAI API 集成
#
# 前置条件:
#   export OPENAI_API_KEY=sk-xxx
#
# 用法:
#   ./scripts/test-integration.sh

set -e

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=== Phase 3 集成测试 ==="
echo ""

# 检查 API Key
if [ -z "$OPENAI_API_KEY" ]; then
    echo -e "${RED}错误：OPENAI_API_KEY 未设置${NC}"
    echo "请先设置环境变量：export OPENAI_API_KEY=sk-xxx"
    exit 1
fi

echo -e "${GREEN}✓ OPENAI_API_KEY 已设置${NC}"

# 检查配置文件
if [ ! -f "configs/llm.yaml" ]; then
    echo -e "${RED}错误：configs/llm.yaml 不存在${NC}"
    exit 1
fi

echo -e "${GREEN}✓ configs/llm.yaml 存在${NC}"
echo ""

# 启动服务
echo -e "${YELLOW}正在启动服务...${NC}"
go run ./cmd/server > /tmp/deepwiki.log 2>&1 &
SERVER_PID=$!

# 等待服务启动
echo "等待服务启动..."
sleep 3

# 检查服务是否启动成功
if ! kill -0 $SERVER_PID 2>/dev/null; then
    echo -e "${RED}错误：服务启动失败${NC}"
    cat /tmp/deepwiki.log
    exit 1
fi

echo -e "${GREEN}✓ 服务已启动 (PID: $SERVER_PID)${NC}"
echo ""

# 清理函数
cleanup() {
    echo ""
    echo -e "${YELLOW}正在停止服务...${NC}"
    kill $SERVER_PID 2>/dev/null || true
    wait $SERVER_PID 2>/dev/null || true
    echo -e "${GREEN}✓ 服务已停止${NC}"
}

trap cleanup EXIT

# 测试 1: 健康检查
echo "=== 测试 1: 健康检查 ==="
RESPONSE=$(curl -s -w "\n%{http_code}" http://localhost:8001/health)
BODY=$(echo "$RESPONSE" | head -n -1)
CODE=$(echo "$RESPONSE" | tail -n 1)

if [ "$CODE" = "200" ]; then
    echo -e "${GREEN}✓ 健康检查通过 (HTTP $CODE)${NC}"
else
    echo -e "${RED}✗ 健康检查失败 (HTTP $CODE)${NC}"
    echo "响应：$BODY"
fi
echo ""

# 测试 2: 获取模型配置
echo "=== 测试 2: 获取模型配置 ==="
RESPONSE=$(curl -s -w "\n%{http_code}" http://localhost:8001/models/config)
BODY=$(echo "$RESPONSE" | head -n -1)
CODE=$(echo "$RESPONSE" | tail -n 1)

if [ "$CODE" = "200" ]; then
    echo -e "${GREEN}✓ 模型配置获取成功 (HTTP $CODE)${NC}"
    echo "响应：$BODY" | jq .
else
    echo -e "${RED}✗ 模型配置获取失败 (HTTP $CODE)${NC}"
    echo "响应：$BODY"
fi
echo ""

# 测试 3: 非流式聊天
echo "=== 测试 3: 非流式聊天 ==="
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST http://localhost:8001/chat/completions \
  -H "Content-Type: application/json" \
  -H "X-Provider-Type: openai" \
  -d '{
    "messages": [{"role": "user", "content": "Hello, who are you?"}],
    "model": "gpt-4o-mini"
  }')
BODY=$(echo "$RESPONSE" | head -n -1)
CODE=$(echo "$RESPONSE" | tail -n 1)

if [ "$CODE" = "200" ]; then
    echo -e "${GREEN}✓ 非流式聊天成功 (HTTP $CODE)${NC}"
    echo "响应：" | jq . <<< "$BODY"
else
    echo -e "${RED}✗ 非流式聊天失败 (HTTP $CODE)${NC}"
    echo "响应：$BODY"
fi
echo ""

# 测试 4: 流式聊天
echo "=== 测试 4: 流式聊天 ==="
echo "正在接收流式响应..."
curl -X POST http://localhost:8001/chat/completions/stream \
  -H "Content-Type: application/json" \
  -H "X-Provider-Type: openai" \
  -d '{
    "messages": [{"role": "user", "content": "Tell me a short story"}],
    "model": "gpt-4o-mini"
  }' --no-buffer 2>/dev/null | head -20

if [ $? -eq 0 ]; then
    echo ""
    echo -e "${GREEN}✓ 流式聊天成功${NC}"
else
    echo -e "${RED}✗ 流式聊天失败${NC}"
fi
echo ""

# 测试 5: 错误处理 - 无效的 Provider
echo "=== 测试 5: 错误处理 - 无效的 Provider ==="
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST http://localhost:8001/chat/completions \
  -H "Content-Type: application/json" \
  -H "X-Provider-Type: invalid" \
  -d '{
    "messages": [{"role": "user", "content": "Hello"}]
  }')
BODY=$(echo "$RESPONSE" | head -n -1)
CODE=$(echo "$RESPONSE" | tail -n 1)

if [ "$CODE" = "400" ]; then
    echo -e "${GREEN}✓ 错误处理正确 (HTTP $CODE)${NC}"
    echo "响应：$BODY" | jq .
else
    echo -e "${RED}✗ 错误处理失败 (HTTP $CODE)${NC}"
    echo "响应：$BODY"
fi
echo ""

echo "=== 测试完成 ==="
