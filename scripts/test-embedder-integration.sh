#!/bin/bash
set -e

echo "=== Embedder Integration Test ==="
echo ""

# 检查环境变量
if [ -z "$EMBEDDING_API_KEY" ] && [ -z "$OPENAI_API_KEY" ]; then
    echo "❌ Error: EMBEDDING_API_KEY or OPENAI_API_KEY not set"
    echo ""
    echo "Please set one of the following:"
    echo "  export EMBEDDING_API_KEY=your-key"
    echo "  export OPENAI_API_KEY=your-key"
    exit 1
fi

# 显示配置信息
echo "Configuration:"
echo "  API Key: ${EMBEDDING_API_KEY:0:20}... (masked)"
echo "  Base URL: ${EMBEDDING_BASE_URL:-https://api.openai.com/v1}"
echo "  Model: ${EMBEDDING_MODEL_NAME:-text-embedding-3-small}"
echo ""

# 运行集成测试
echo "Running integration tests..."
echo ""

go test -v ./internal/rag/embedder/ -run Integration

echo ""
echo "=== Test Complete ==="
