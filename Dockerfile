ARG BUILD_IMAGE=golang:1.26.12-alpine3.24
ARG RUNTIME_IMAGE=alpine:3.24
ARG NODE_IMAGE=node:26.15.0-alpine3.24

# ---------------------------------------------------------------------------
# 1. 前端构建：Vue3 + Vite + Element Plus
#    产物直接写入 Go 的 embed 目录，随后由 Go 一并打包进二进制
# ---------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS frontend

WORKDIR /app/frontend

# 使用国内镜像加速依赖安装
RUN npm config set registry https://registry.npmmirror.com && \
    npm config set fund false && \
    npm config set audit false

# 先只拷贝依赖清单，最大化利用层缓存
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN mkdir -p /app/internal/static/web && npm run build:only

# ---------------------------------------------------------------------------
# 2. 后端构建：CGO 依赖 sqlite3
# ---------------------------------------------------------------------------
FROM --platform=$TARGETPLATFORM ${BUILD_IMAGE} AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /app

# 仓库分支必须与基础镜像的 Alpine 版本一致，否则 apk 会装成别的发行版的包
ARG ALPINE_REPO_VERSION=3.24
RUN echo "https://mirrors.aliyun.com/alpine/v${ALPINE_REPO_VERSION}/main/" > /etc/apk/repositories && \
    echo "https://mirrors.aliyun.com/alpine/v${ALPINE_REPO_VERSION}/community/" >> /etc/apk/repositories && \
    apk add --no-cache --allow-untrusted git gcc musl-dev sqlite-dev

COPY go.mod go.sum ./

ENV GO111MODULE=on \
    GOSUMDB=off \
    GOPROXY=https://mirrors.aliyun.com/goproxy/,direct

RUN go mod download

COPY . .

# 以本次前端构建产物覆盖源码目录，确保镜像内静态资源与源码一致
RUN rm -rf ./internal/static/web && mkdir -p ./internal/static/web
COPY --from=frontend /app/internal/static/web ./internal/static/web

RUN CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -a -ldflags="-s -w" -o navigator ./cmd/server/main.go

# ---------------------------------------------------------------------------
# 3. 运行镜像
# ---------------------------------------------------------------------------
FROM --platform=$TARGETPLATFORM ${RUNTIME_IMAGE} AS final

# 镜像元信息，便于 docker images / inspect 识别版本
ARG APP_VERSION=v4.0.0
ARG BUILD_DATE
LABEL org.opencontainers.image.title="enterprise-site-navigator" \
      org.opencontainers.image.description="企业内部站点导航，单二进制交付，内置备份与恢复" \
      org.opencontainers.image.version="${APP_VERSION}" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      com.enterprise.navigator.version="${APP_VERSION}"

ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/navigator .

# 仓库分支必须与基础镜像的 Alpine 版本一致，否则 apk 会装成别的发行版的包
ARG ALPINE_REPO_VERSION=3.24
RUN echo "https://mirrors.aliyun.com/alpine/v${ALPINE_REPO_VERSION}/main/" > /etc/apk/repositories && \
    echo "https://mirrors.aliyun.com/alpine/v${ALPINE_REPO_VERSION}/community/" >> /etc/apk/repositories && \
    apk add --no-cache --allow-untrusted ca-certificates sqlite-libs tzdata wget sysstat && \
    ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && \
    echo $TZ > /etc/timezone && \
    addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser && \
    mkdir -p data logs backups data/uploads && \
    chown -R appuser:appuser /app

USER appuser

EXPOSE 9898

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:9898/health || exit 1

CMD ["./navigator"]
