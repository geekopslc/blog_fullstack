#!/bin/bash

# 前端编译和部署脚本
# 功能：编译前端项目并将文件复制到后端目录

set -e  # 遇到错误立即退出

# 获取脚本所在目录（项目根目录）
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$SCRIPT_DIR"

echo "=========================================="
echo "前端编译和部署脚本"
echo "=========================================="
echo "项目根目录: $PROJECT_ROOT"
echo ""

# 进入前端目录
FRONTEND_DIR="$PROJECT_ROOT/bluebell_frontend"
BACKEND_DIR="$PROJECT_ROOT/bluebell_backend"

if [ ! -d "$FRONTEND_DIR" ]; then
    echo "错误: 找不到前端目录 $FRONTEND_DIR"
    exit 1
fi

if [ ! -d "$BACKEND_DIR" ]; then
    echo "错误: 找不到后端目录 $BACKEND_DIR"
    exit 1
fi

echo "步骤 1/3: 进入前端目录..."
cd "$FRONTEND_DIR"
echo "当前目录: $(pwd)"
echo ""

# 检查 node_modules 是否存在
if [ ! -d "node_modules" ]; then
    echo "警告: node_modules 不存在，正在安装依赖..."
    npm install
    echo ""
fi

echo "步骤 2/3: 编译前端项目..."
npm run build

if [ $? -ne 0 ]; then
    echo "错误: 前端编译失败！"
    exit 1
fi

echo ""
echo "步骤 3/3: 复制文件到后端目录..."

# 检查编译输出目录是否存在
DIST_DIR="$FRONTEND_DIR/dist"
if [ ! -d "$DIST_DIR" ]; then
    echo "错误: 编译输出目录不存在 $DIST_DIR"
    exit 1
fi

# 复制 static 目录
if [ -d "$DIST_DIR/static" ]; then
    echo "  复制 static 目录到 $BACKEND_DIR/static ..."
    rm -rf "$BACKEND_DIR/static"
    cp -rf "$DIST_DIR/static" "$BACKEND_DIR/"
    echo "  ✓ static 目录复制完成"
else
    echo "  警告: 找不到 $DIST_DIR/static 目录"
fi

# 复制 index.html
if [ -f "$DIST_DIR/index.html" ]; then
    echo "  复制 index.html 到 $BACKEND_DIR/templates/ ..."
    mkdir -p "$BACKEND_DIR/templates"
    cp -f "$DIST_DIR/index.html" "$BACKEND_DIR/templates/"
    echo "  ✓ index.html 复制完成"
else
    echo "  警告: 找不到 $DIST_DIR/index.html 文件"
fi

echo ""
echo "=========================================="
echo "✓ 前端编译和部署完成！"
echo "=========================================="
echo ""
echo "文件位置："
echo "  - 静态文件: $BACKEND_DIR/static/"
echo "  - 模板文件: $BACKEND_DIR/templates/index.html"
echo ""

