#!/bin/bash
set -e

echo "=== FAISS 安装脚本 ==="

OS=$(uname -s)

if [ "$OS" = "Darwin" ]; then
    echo "检测到 macOS，使用 Homebrew 安装..."

    if ! command -v brew &> /dev/null; then
        echo "错误: 未安装 Homebrew"
        echo "请访问 https://brew.sh 安装 Homebrew"
        exit 1
    fi

    echo "安装 FAISS..."
    brew install faiss

    echo "✅ FAISS 安装完成"
    echo "FAISS 路径: $(brew --prefix faiss)"

elif [ "$OS" = "Linux" ]; then
    echo "检测到 Linux，使用 apt 安装..."

    if ! command -v apt-get &> /dev/null; then
        echo "错误: 不支持的 Linux 发行版（需要 apt）"
        exit 1
    fi

    echo "更新包列表..."
    sudo apt-get update

    echo "安装 FAISS..."
    sudo apt-get install -y libfaiss-dev

    echo "✅ FAISS 安装完成"

else
    echo "错误: 不支持的操作系统: $OS"
    echo "支持的系统: macOS, Linux"
    exit 1
fi

echo ""
echo "=== 验证安装 ==="
echo "尝试编译测试程序..."

cat > /tmp/test_faiss.go <<'EOF'
package main

import "C"
import "fmt"

func main() {
    fmt.Println("FAISS CGO 测试成功")
}
EOF

cd /tmp
if CGO_ENABLED=1 go build -o test_faiss test_faiss.go; then
    echo "✅ CGO 编译成功"
    rm -f test_faiss test_faiss.go
else
    echo "❌ CGO 编译失败"
    echo "请检查 FAISS 库是否正确安装"
    exit 1
fi

echo ""
echo "=== 安装完成 ==="
echo "现在可以运行: go get github.com/DataIntelligenceCrew/go-faiss"
