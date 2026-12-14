#!/bin/bash
# 构建多架构镜像并推送到私有仓库。
#
# 配置来自 .env.docker（可复制 .env.docker.example）。
# 用法：
#   ./docker-build.sh               # 增量构建（复用缓存）
#   ./docker-build.sh --no-cache    # 全量重建
#
# 内网自签仓库需要预置 CA 的 builder，见 buildx/setup-builder.sh。

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if [ ! -f .env.docker ]; then
    echo "❌ 缺少 .env.docker，可先执行：cp .env.docker.example .env.docker"
    exit 1
fi

# 逐行读取配置，避免 source 执行文件内容带来的隐患
while IFS='=' read -r key value; do
    case "$key" in ''|'#'*) continue ;; esac
    export "$key=$value"
done < .env.docker

: "${DOCKER_REGISTRY:?DOCKER_REGISTRY 未配置}"
: "${IMAGE_NAME:?IMAGE_NAME 未配置}"

VERSION="${IMAGE_VERSION:-latest}"
NODE_IMAGE="${NODE_IMAGE:-node:26.15.0-alpine3.24}"
BUILD_IMAGE="${BUILD_IMAGE:-golang:1.26.12-alpine3.24}"
RUNTIME_IMAGE="${RUNTIME_IMAGE:-alpine:3.24}"
BUILDER_NAME="${BUILDER_NAME:-multiarch-builder}"
PLATFORMS="${PLATFORMS:-linux/amd64,linux/arm64}"

if [ -n "${REGISTRY_NAMESPACE:-}" ]; then
    FULL_IMAGE="${DOCKER_REGISTRY}/${REGISTRY_NAMESPACE}/${IMAGE_NAME}"
else
    FULL_IMAGE="${DOCKER_REGISTRY}/${IMAGE_NAME}"
fi

NO_CACHE=""
if [ "${1:-}" = "--no-cache" ]; then
    NO_CACHE="--no-cache"
    echo "⚠️  全量重建，不复用缓存"
fi

echo "📦 ${FULL_IMAGE}:${VERSION}  (${PLATFORMS})"

# 登录私有仓库
if [ -n "${REGISTRY_USERNAME:-}" ] && [ -n "${REGISTRY_PASSWORD:-}" ]; then
    echo "$REGISTRY_PASSWORD" | docker login "$DOCKER_REGISTRY" \
        -u "$REGISTRY_USERNAME" --password-stdin > /dev/null
    echo "🔐 已登录 ${DOCKER_REGISTRY}"
fi

# builder：docker-container driver 跑在独立容器里，不继承宿主机的证书信任，
# 访问内网自签仓库必须用预置了 CA 的 BuildKit 镜像。
if ! docker buildx inspect "$BUILDER_NAME" > /dev/null 2>&1; then
    echo "🔧 创建 builder（含内网 CA）"
    BUILDER_NAME="$BUILDER_NAME" "$SCRIPT_DIR/buildx/setup-builder.sh" "$DOCKER_REGISTRY"
fi
docker buildx use "$BUILDER_NAME" > /dev/null

docker buildx build \
    --builder "$BUILDER_NAME" \
    --platform "$PLATFORMS" \
    --build-arg NODE_IMAGE="$NODE_IMAGE" \
    --build-arg BUILD_IMAGE="$BUILD_IMAGE" \
    --build-arg RUNTIME_IMAGE="$RUNTIME_IMAGE" \
    $NO_CACHE \
    --provenance=false \
    --sbom=false \
    --tag "${FULL_IMAGE}:${VERSION}" \
    --tag "${FULL_IMAGE}:latest" \
    --output "type=image,push=true,push-by-digest=false,oci-mediatypes=false,force-compression=true" \
    --progress=plain \
    .

echo ""
echo "✅ 推送完成"
echo "   docker pull ${FULL_IMAGE}:${VERSION}"
echo ""
docker buildx imagetools inspect "${FULL_IMAGE}:${VERSION}" | grep -E "Platform|Digest"
