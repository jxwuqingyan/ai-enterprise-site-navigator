#!/bin/bash
# 创建（或重建）一个信任内网 CA 的多架构 builder。
#
# 解决的问题：
#   docker-container driver 的 builder 是独立容器，不继承宿主机的证书信任，
#   构建时报 x509: certificate signed by unknown authority，而 docker pull 正常。
#
# 做三件事：
#   1. 从目标仓库提取 CA 证书（也可手动放到 buildx/ca/registry-ca.crt）
#   2. 用它构建一个预置 CA 的 BuildKit 镜像
#   3. 以该镜像 + buildkitd.toml 创建 builder
#
# 用法：
#   ./buildx/setup-builder.sh                          # 默认读 .env.docker 的 DOCKER_REGISTRY
#   ./buildx/setup-builder.sh hub.easyops.online       # 指定仓库
#   ./buildx/setup-builder.sh hub.easyops.online --force   # 强制重建

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

BUILDER_NAME="${BUILDER_NAME:-multiarch-builder}"
BUILDKIT_BASE="${BUILDKIT_BASE:-moby/buildkit:buildx-stable-1}"
BUILDKIT_IMAGE="${BUILDKIT_IMAGE:-local/buildkit:with-ca}"
CA_FILE="${SCRIPT_DIR}/ca/registry-ca.crt"

FORCE=false
REGISTRY=""

for arg in "$@"; do
    case "$arg" in
        --force) FORCE=true ;;
        -*) echo "未知参数: $arg"; exit 1 ;;
        *) REGISTRY="$arg" ;;
    esac
done

# 仓库地址：命令行 > .env.docker > 默认
if [ -z "$REGISTRY" ] && [ -f "${PROJECT_DIR}/.env.docker" ]; then
    REGISTRY=$(grep -E '^DOCKER_REGISTRY=' "${PROJECT_DIR}/.env.docker" | cut -d= -f2-)
fi
REGISTRY="${REGISTRY:-hub.easyops.online}"

echo "🔧 Builder: ${BUILDER_NAME}"
echo "📦 仓库: ${REGISTRY}"

# 已存在且未要求重建
if docker buildx inspect "$BUILDER_NAME" >/dev/null 2>&1; then
    if [ "$FORCE" != true ]; then
        echo "✅ builder 已存在，跳过创建（需要重建请加 --force）"
        exit 0
    fi
    echo "♻️  移除旧 builder"
    docker buildx rm "$BUILDER_NAME" >/dev/null 2>&1 || true
fi

# 1) 准备 CA
if [ ! -s "$CA_FILE" ]; then
    echo "🔍 从 ${REGISTRY} 提取 CA 证书"
    mkdir -p "$(dirname "$CA_FILE")"
    if ! openssl s_client -connect "${REGISTRY}:443" -showcerts </dev/null 2>/dev/null \
        | sed -n '/BEGIN CERTIFICATE/,/END CERTIFICATE/p' > "$CA_FILE"; then
        echo "❌ 无法从 ${REGISTRY} 提取证书"
        echo "   请手动把根 CA 放到 ${CA_FILE} 后重试"
        exit 1
    fi
    if [ ! -s "$CA_FILE" ]; then
        echo "❌ 提取结果为空，请手动放置 CA 到 ${CA_FILE}"
        exit 1
    fi
fi
echo "📜 CA: $(grep -c 'BEGIN CERTIFICATE' "$CA_FILE") 个证书"

# 2) 构建预置 CA 的 BuildKit 镜像
echo "🏗  构建 ${BUILDKIT_IMAGE}（基础镜像 ${BUILDKIT_BASE}）"
if ! docker image inspect "$BUILDKIT_BASE" >/dev/null 2>&1; then
    echo "   本地无 ${BUILDKIT_BASE}，尝试拉取..."
    docker pull "$BUILDKIT_BASE" || {
        echo "❌ 拉取失败。Docker Desktop 通常已自带该镜像，或改用内网镜像："
        echo "   BUILDKIT_BASE=<内网>/library/buildkit:<tag> $0 $REGISTRY --force"
        exit 1
    }
fi
docker build \
    -f "${SCRIPT_DIR}/Dockerfile.buildkit" \
    -t "$BUILDKIT_IMAGE" \
    --build-arg BASE="$BUILDKIT_BASE" \
    "$SCRIPT_DIR"

# 3) 创建 builder
echo "🚀 创建 builder"
docker buildx create \
    --name "$BUILDER_NAME" \
    --driver docker-container \
    --driver-opt image="$BUILDKIT_IMAGE" \
    --buildkitd-config "${SCRIPT_DIR}/buildkitd.toml" \
    --bootstrap \
    --use

echo ""
echo "✅ 完成。验证方式："
echo "   docker --debug buildx inspect ${BUILDER_NAME} | head -20"
echo "   docker buildx build --builder ${BUILDER_NAME} -f - . <<< 'FROM ${REGISTRY}/library/alpine:3.24'"
