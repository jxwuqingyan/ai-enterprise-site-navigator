#!/bin/bash

# 企业站点导航系统 - 生产环境启动脚本

echo "🚀 启动企业站点导航系统（生产环境模式）"
echo "================================================"

# 检查是否已编译
if [ ! -f "./navigator" ]; then
    echo "📦 正在编译应用程序..."
    go build -o navigator ./cmd/server/main.go
    if [ $? -ne 0 ]; then
        echo "❌ 编译失败"
        exit 1
    fi
    echo "✅ 编译完成"
fi

# 检查端口是否被占用
PORT=9898
if lsof -Pi :$PORT -sTCP:LISTEN -t >/dev/null ; then
    echo "⚠️  端口 $PORT 已被占用，正在清理..."
    lsof -ti:$PORT | xargs kill -9 2>/dev/null
    sleep 2
fi

# 启动应用
echo "🎯 启动服务器..."
./navigator

