# Docker 多架构镜像构建完整指南

## 目录

1. [概述](#概述)
2. [环境准备](#环境准备)
3. [创建多架构构建环境](#创建多架构构建环境)
4. [配置说明](#配置说明)
5. [构建流程](#构建流程)
6. [使用场景](#使用场景)
7. [故障排除](#故障排除)
8. [高级用法](#高级用法)
9. [最佳实践](#最佳实践)
10. [技术支持](#技术支持)

## 概述

本项目支持构建多架构 Docker 镜像（AMD64 和 ARM64），可推送到私有镜像仓库。通过 Docker Buildx 实现跨平台构建，支持在 x86_64 机器上构建 ARM64 镜像，反之亦然。

### 核心特性

- ✅ 支持 AMD64 和 ARM64 双架构
- ✅ 多阶段构建优化镜像大小
- ✅ 参数化基础镜像配置
- ✅ 自动化构建和推送
- ✅ 私有仓库支持
- ✅ CGO 交叉编译支持（SQLite）

### 文件说明

| 文件 | 说明 |
|------|------|
| `Dockerfile` | 多阶段构建配置，支持自定义基础镜像 |
| `.env.docker` | 构建配置文件，存储所有构建参数 |
| `docker-build.sh` | 自动化构建脚本，一键构建推送 |
| `DOCKER_MUTI_BUILD.md` | 本文档，完整使用指南 |

## 环境准备

### 系统要求

- **操作系统**: macOS、Linux 或 Windows（WSL2）
- **Docker**: 20.10+ 版本
- **Docker Desktop**: 推荐使用最新版本（已内置 Buildx）
- **磁盘空间**: 至少 10GB 可用空间

### 检查 Docker 版本

```bash
docker version
```

输出示例：
```
Client: Docker Engine - Community
 Version:           24.0.7
 API version:       1.43
 Go version:        go1.20.10
```

### 检查 Docker Buildx

Docker Buildx 是 Docker 的多架构构建工具，通常已内置在 Docker Desktop 中。

```bash
docker buildx version
```

输出示例：
```
github.com/docker/buildx v0.28.0-desktop.1
```

如果未安装，请参考：https://docs.docker.com/buildx/working-with-buildx/

## 创建多架构构建环境

### 步骤1: 启用 QEMU

QEMU 是一个开源的虚拟化软件，用于模拟不同的 CPU 架构。Docker Buildx 使用 QEMU 来实现跨平台构建。

```bash
docker run --privileged --rm tonistiigi/binfmt --install all
```

**说明**：
- `--privileged`: 给容器特权模式，允许访问主机内核功能
- `--rm`: 运行完成后自动删除容器
- `tonistiigi/binfmt`: QEMU 二进制格式注册工具
- `--install all`: 安装所有架构的支持

执行成功后会输出：
```json
{
  "supported": [
    "linux/arm64",
    "linux/amd64",
    "linux/riscv64",
    "linux/ppc64le",
    "linux/s390x",
    "linux/386",
    "linux/arm/v7",
    "linux/arm/v6"
  ],
  "emulators": [
    "arm",
    "i386",
    "ppc64le",
    "riscv64",
    "s390x",
    "x86_64"
  ]
}
```

### 步骤2: 创建 Builder 实例

Docker Buildx 使用 builder 实例来管理构建环境。

```bash
# 创建新的 builder 实例
docker buildx create --name multiarch-builder --use
#docker buildx create --name multiarch-builder --driver docker-container --use
#
# 启动 builder
docker buildx inspect --bootstrap
```

**参数说明**：
- `--name multiarch-builder`: 指定 builder 名称
- `--use`: 立即切换到新创建的 builder
- `--bootstrap`: 启动 builder 实例

输出示例：
```
Name:          multiarch-builder
Driver:        docker-container
Last Activity: 2026-02-13 03:00:00 +0000 UTC

Nodes:
Name:                  multiarch-builder0
Endpoint:              desktop-linux
Status:                running
Platforms:             linux/arm64, linux/amd64, linux/amd64/v2, ...
```

### 步骤3: 验证 Builder

```bash
# 查看所有 builder
docker buildx ls
```

输出示例：
```
NAME/NODE            DRIVER/ENDPOINT      STATUS   BUILDKIT PLATFORMS
multiarch-builder *  docker-container              
  multiarch-builder0 desktop-linux        running  v0.27.1  linux/arm64, linux/amd64, ...
default              docker                        
  default            default              running  v0.11.6  linux/arm64, linux/amd64
```

带 `*` 的表示当前正在使用的 builder。

### 步骤4: 测试多架构构建

创建一个简单的测试 Dockerfile：

```dockerfile
FROM alpine:3.20
RUN uname -m > /architecture.txt
CMD cat /architecture.txt
```

测试构建：
```bash
docker buildx build --platform linux/amd64,linux/arm64 -t test:multiarch .
```

如果成功，说明多架构构建环境已配置完成！

## 构建流程

### 方法一：使用自动化脚本（推荐）

这是最简单的方法，适合日常使用。

#### 步骤1: 配置 .env.docker

```bash
vim .env.docker
```

填写必要的配置项（参考上面的配置说明）。

#### 步骤2: 执行构建

```bash
./docker-build.sh
```

#### 脚本执行流程

脚本会自动完成以下步骤：

1. **加载配置**
   ```
   📝 加载配置文件 .env.docker
   ```

2. **显示构建信息**
   ```
   📦 构建配置:
     私有仓库: hub.easyops.online
     命名空间: selftest
     镜像名称: enterprise-navigator
     完整路径: hub.easyops.online/selftest/enterprise-navigator
     版本标签: v3.0.0
     构建镜像: hub.easyops.online/library/golang:1.26.12-alpine3.24
     运行镜像: hub.easyops.online/library/alpine:3.24
     支持平台: linux/amd64, linux/arm64
   ```

3. **登录私有仓库**
   ```
   🔐 登录私有仓库...
   Login Succeeded
   ✅ 登录成功
   ```

4. **配置 Builder**
   ```
   🔧 配置 Builder...
     使用现有 builder: multiarch-builder
   ```

5. **开始构建**
   ```
   🚀 开始构建多架构镜像...
   ```
   
   构建过程包括：
   - 拉取基础镜像
   - 安装构建依赖
   - 下载 Go 模块
   - 编译 AMD64 版本
   - 编译 ARM64 版本
   - 安装运行时依赖
   - 创建最终镜像

6. **推送镜像**
   ```
   pushing layers
   pushing manifest
   ```

7. **显示结果**
   ```
   ✅ 构建成功！
   
   📦 镜像信息:
     hub.easyops.online/selftest/enterprise-navigator:v3.0.0
     hub.easyops.online/selftest/enterprise-navigator:latest
   ```

#### 构建时间参考

- **首次构建**：5-10 分钟（需要下载依赖）
- **增量构建**：2-5 分钟（利用缓存）
- **仅代码变更**：1-3 分钟（大部分层使用缓存）

### 方法二：手动构建

如果需要更精细的控制，可以手动执行构建命令。

#### 步骤1: 登录私有仓库

```bash
docker login hub.easyops.online -u pipeline
```

输入密码后，看到 `Login Succeeded` 表示登录成功。

#### 步骤2: 确保 Builder 可用

```bash
# 查看现有 builder
docker buildx ls

# 如果没有 multiarch-builder，创建一个
docker buildx create --name multiarch-builder --use
docker buildx inspect --bootstrap
```

#### 步骤3: 执行构建命令

```bash
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --build-arg BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24 \
    --build-arg RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24 \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --tag hub.easyops.online/selftest/enterprise-navigator:latest \
    --push \
    --progress=plain \
    .
```

**参数说明**：
- `--platform`: 指定目标平台，多个平台用逗号分隔
- `--build-arg`: 传递构建参数给 Dockerfile
- `--tag`: 指定镜像标签，可以指定多个
- `--push`: 构建完成后自动推送到仓库
- `--progress=plain`: 显示详细的构建日志
- `.`: 构建上下文路径（当前目录）

#### 步骤4: 验证构建结果

```bash
# 查看镜像详细信息
docker buildx imagetools inspect hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

输出示例：
```
Name:      hub.easyops.online/selftest/enterprise-navigator:v3.0.0
MediaType: application/vnd.docker.distribution.manifest.list.v2+json
Digest:    sha256:xxxxx
           
Manifests: 
  Name:      hub.easyops.online/selftest/enterprise-navigator:v3.0.0@sha256:xxxxx
  MediaType: application/vnd.docker.distribution.manifest.v2+json
  Platform:  linux/amd64
           
  Name:      hub.easyops.online/selftest/enterprise-navigator:v3.0.0@sha256:xxxxx
  MediaType: application/vnd.docker.distribution.manifest.v2+json
  Platform:  linux/arm64
```

### 方法三：只构建不推送（本地测试）

用于测试构建是否成功，不推送到仓库。

```bash
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --build-arg BUILD_IMAGE=golang:1.23-alpine \
    --build-arg RUNTIME_IMAGE=alpine:3.20 \
    --tag enterprise-navigator:test \
    .
```

**注意**：
- 去掉了 `--push` 参数
- 镜像只存在于 buildx 缓存中
- 无法直接使用 `docker images` 查看
- 可以用 `docker buildx build --load` 加载到本地（但只能加载单个平台）

### 构建过程详解

#### 阶段1: 构建阶段（Builder Stage）

1. **拉取构建基础镜像**
   ```
   FROM --platform=$BUILDPLATFORM ${BUILD_IMAGE} AS builder
   ```
   - 使用构建机器的平台（`$BUILDPLATFORM`）
   - 例如：在 ARM64 Mac 上，使用 `linux/arm64` 的 golang 镜像

2. **安装构建工具**
   ```
   RUN apk add --no-cache git gcc musl-dev sqlite-dev
   ```
   - `git`: 用于 go mod download
   - `gcc`: C 编译器（CGO 需要）
   - `musl-dev`: C 标准库开发文件
   - `sqlite-dev`: SQLite 开发库

3. **下载 Go 依赖**
   ```
   COPY go.mod go.sum ./
   RUN go mod download
   ```
   - 先复制 go.mod 和 go.sum
   - 利用 Docker 层缓存，依赖不变时跳过下载

4. **编译应用程序**
   ```
   RUN CGO_ENABLED=1 go build -a -ldflags="-s -w" -o navigator ./cmd/server/main.go
   ```
   - `CGO_ENABLED=1`: 启用 CGO（SQLite 需要）
   - `-a`: 强制重新构建所有包
   - `-ldflags="-s -w"`: 去除调试信息，减小二进制文件大小
   - `-s`: 去除符号表
   - `-w`: 去除 DWARF 调试信息

#### 阶段2: 运行阶段（Final Stage）

1. **拉取运行基础镜像**
   ```
   FROM ${RUNTIME_IMAGE} AS final
   ```
   - 使用目标平台的镜像
   - 例如：构建 ARM64 镜像时，使用 `linux/arm64` 的 alpine

2. **安装运行时依赖**
   ```
   RUN apk --no-cache add ca-certificates sqlite-libs tzdata wget
   ```
   - `ca-certificates`: HTTPS 证书
   - `sqlite-libs`: SQLite 运行时库
   - `tzdata`: 时区数据
   - `wget`: 健康检查使用

3. **复制编译好的二进制文件**
   ```
   COPY --from=builder /app/navigator .
   ```
   - 从 builder 阶段复制编译好的程序
   - 只复制必要的文件，减小镜像体积

4. **创建非 root 用户**
   ```
   RUN addgroup -g 1000 appuser && \
       adduser -D -u 1000 -G appuser appuser
   ```
   - 安全最佳实践：不使用 root 运行应用
   - UID/GID 1000：与主机用户对应，方便文件权限管理

5. **配置健康检查**
   ```
   HEALTHCHECK --interval=30s --timeout=3s CMD wget --spider http://localhost:9898/health
   ```
   - 每 30 秒检查一次
   - 超时 3 秒
   - 通过 HTTP 健康检查端点验证服务状态

### 构建优化技巧

#### 1. 利用构建缓存

Docker 会缓存每一层，如果层的内容没有变化，会直接使用缓存。

**优化建议**：
- 将不常变化的指令放在前面
- 将经常变化的指令放在后面
- 先复制 go.mod/go.sum，再复制源代码

**示例**：
```dockerfile
# 好的做法：先复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 再复制源代码
COPY . .
RUN go build ...
```

#### 2. 使用 .dockerignore

创建 `.dockerignore` 文件，排除不需要的文件：

```
# .dockerignore
.git
.gitignore
*.md
.env*
node_modules
data
logs
backups
build
*.log
```

#### 3. 多阶段构建

已经在使用，将构建环境和运行环境分离：
- 构建阶段：包含完整的开发工具
- 运行阶段：只包含运行时依赖

**效果**：
- 构建镜像：~500MB
- 最终镜像：~30MB

#### 4. 并行构建

Docker Buildx 会自动并行构建多个架构：
- AMD64 和 ARM64 同时构建
- 充分利用多核 CPU
- 显著减少总构建时间

## 配置说明

### .env.docker 配置文件详解

`.env.docker` 是构建配置文件，包含所有构建所需的参数。

#### 完整配置示例

```bash
# ============================================
# Docker 私有仓库配置
# ============================================

# 私有仓库地址（必需）
# 示例：hub.easyops.online, registry.example.com, harbor.company.com
DOCKER_REGISTRY=hub.easyops.online

# 镜像名称（必需）
# 最终镜像名称的一部分
IMAGE_NAME=enterprise-navigator

# 镜像版本（可选，默认 latest）
# 推荐使用语义化版本号：v1.0.0, v2.1.3
IMAGE_VERSION=v3.0.0

# 仓库命名空间/项目（可选）
# Harbor 中的项目名称，留空则直接使用仓库根路径
# 示例：library, myproject, team-a
REGISTRY_NAMESPACE=selftest

# ============================================
# 认证信息
# ============================================

# 仓库用户名（必需）
REGISTRY_USERNAME=pipeline

# 仓库密码（必需）
# 注意：不要将此文件提交到公共代码仓库
REGISTRY_PASSWORD=your-password-here

# ============================================
# 基础镜像配置（可选）
# ============================================

# 构建镜像：用于编译 Go 代码
# 默认：golang:1.23-alpine
# 私有仓库示例：hub.easyops.online/library/golang:1.26.12-alpine3.24
BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24

# 运行镜像：用于最终运行容器
# 默认：alpine:3.20
# 私有仓库示例：hub.easyops.online/library/alpine:3.24
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24
```

#### 配置项详细说明

##### 1. DOCKER_REGISTRY（必需）

私有镜像仓库的地址，不包含协议前缀。

**示例**：
```bash
# Harbor
DOCKER_REGISTRY=harbor.company.com

# 阿里云容器镜像服务
DOCKER_REGISTRY=registry.cn-hangzhou.aliyuncs.com

# 腾讯云容器镜像服务
DOCKER_REGISTRY=ccr.ccs.tencentyun.com

# 自建 Registry
DOCKER_REGISTRY=registry.internal.com:5000
```

##### 2. REGISTRY_NAMESPACE（可选）

命名空间或项目名称，用于组织镜像。

**最终镜像路径规则**：
- 有命名空间：`${DOCKER_REGISTRY}/${REGISTRY_NAMESPACE}/${IMAGE_NAME}`
- 无命名空间：`${DOCKER_REGISTRY}/${IMAGE_NAME}`

**示例**：
```bash
# 示例1：使用 library 命名空间
REGISTRY_NAMESPACE=library
# 结果：hub.easyops.online/library/enterprise-navigator

# 示例2：使用项目命名空间
REGISTRY_NAMESPACE=myproject
# 结果：hub.easyops.online/myproject/enterprise-navigator

# 示例3：不使用命名空间
REGISTRY_NAMESPACE=
# 结果：hub.easyops.online/enterprise-navigator
```

##### 3. IMAGE_VERSION（可选）

镜像版本标签，推荐使用语义化版本号。

**版本号规范**：
- 主版本号.次版本号.修订号（v1.0.0）
- 主版本号：不兼容的 API 修改
- 次版本号：向下兼容的功能性新增
- 修订号：向下兼容的问题修正

**示例**：
```bash
IMAGE_VERSION=v1.0.0    # 首次发布
IMAGE_VERSION=v1.1.0    # 新增功能
IMAGE_VERSION=v1.1.1    # Bug 修复
IMAGE_VERSION=v2.0.0    # 重大更新
IMAGE_VERSION=latest    # 最新版（不推荐生产环境）
```

##### 4. BUILD_IMAGE 和 RUNTIME_IMAGE（可选）

基础镜像配置，支持使用 Docker Hub 或私有仓库的镜像。

**BUILD_IMAGE（构建镜像）**：
- 用于编译 Go 代码
- 需要包含 Go 编译器和构建工具
- 推荐使用 Alpine 版本（体积小）

**RUNTIME_IMAGE（运行镜像）**：
- 用于最终运行容器
- 只需要运行时依赖
- 推荐使用 Alpine 版本（体积小、安全）

**使用 Docker Hub 镜像**：
```bash
BUILD_IMAGE=golang:1.23-alpine
RUNTIME_IMAGE=alpine:3.20
```

**使用私有仓库镜像**：
```bash
BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24
```

**注意事项**：
1. 如果使用私有仓库镜像，需要确保这些镜像已存在
2. 镜像版本要兼容项目的 Go 版本要求
3. Alpine 版本需要支持 CGO（本项目使用 SQLite）

### Dockerfile 参数说明

Dockerfile 通过 ARG 指令接收构建参数：

```dockerfile
# 声明全局构建参数（必须在第一个 FROM 之前）
ARG BUILD_IMAGE=golang:1.23-alpine
ARG RUNTIME_IMAGE=alpine:3.20

# 阶段1: 构建阶段
FROM --platform=$BUILDPLATFORM ${BUILD_IMAGE} AS builder

# 阶段2: 运行阶段
ARG RUNTIME_IMAGE=alpine:3.20
FROM ${RUNTIME_IMAGE} AS final
```

**参数传递流程**：
1. `.env.docker` 定义参数值
2. `docker-build.sh` 读取配置
3. 通过 `--build-arg` 传递给 Docker
4. Dockerfile 使用 `${BUILD_IMAGE}` 引用

### 私有仓库权限配置

#### Harbor 权限配置步骤

1. **登录 Harbor Web 界面**
   ```
   https://hub.easyops.online
   ```

2. **创建项目**
   - 点击"项目" → "新建项目"
   - 项目名称：`selftest`（对应 REGISTRY_NAMESPACE）
   - 访问级别：私有
   - 点击"确定"

3. **添加成员**
   - 进入项目 → "成员"标签
   - 点击"添加成员"
   - 选择用户：`pipeline`
   - 角色：`Developer`（可推送）或 `Maintainer`（完全控制）
   - 点击"确定"

4. **验证权限**
   ```bash
   # 登录测试
   docker login hub.easyops.online -u pipeline
   
   # 推送测试
   docker tag alpine:latest hub.easyops.online/selftest/test:latest
   docker push hub.easyops.online/selftest/test:latest
   ```

#### 角色权限说明

| 角色 | 拉取 | 推送 | 删除 | 管理成员 |
|------|------|------|------|----------|
| Guest | ✅ | ❌ | ❌ | ❌ |
| Developer | ✅ | ✅ | ❌ | ❌ |
| Maintainer | ✅ | ✅ | ✅ | ✅ |
| ProjectAdmin | ✅ | ✅ | ✅ | ✅ |

## 使用场景

### 场景1：使用 Docker Hub 基础镜像

```bash
# .env.docker
BUILD_IMAGE=golang:1.23-alpine
RUNTIME_IMAGE=alpine:3.20
```

### 场景2：使用私有仓库基础镜像

```bash
# .env.docker
BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24
```

### 场景3：不同命名空间

```bash
# .env.docker
DOCKER_REGISTRY=hub.easyops.online
REGISTRY_NAMESPACE=myproject
IMAGE_NAME=enterprise-navigator
# 最终镜像: hub.easyops.online/myproject/enterprise-navigator
```

## 构建后操作

### 查看镜像信息

```bash
docker buildx imagetools inspect hub.easyops.online/enterprise-navigator:v3.0.0
```

### 拉取镜像

```bash
docker pull hub.easyops.online/enterprise-navigator:v3.0.0
```

### 运行容器

```bash
docker run -d \
    -p 9898:9898 \
    -v $(pwd)/data:/app/data \
    -v $(pwd)/logs:/app/logs \
    -v $(pwd)/backups:/app/backups \
    --name navigator \
    hub.easyops.online/enterprise-navigator:v3.0.0
```

### 使用 Docker Compose

更新 `docker-compose.yml`：

```yaml
services:
  navigator:
    image: hub.easyops.online/enterprise-navigator:v3.0.0
    container_name: enterprise-navigator
    # ... 其他配置
```

然后启动：
```bash
docker compose up -d
```

## 故障排除

### 问题1: 权限不足

```
ERROR: unauthorized to access repository
```

**解决方案**：
1. 确认用户名和密码正确
2. 在 Harbor 中创建对应的项目
3. 给用户添加推送权限（Developer 或 Maintainer 角色）

### 问题2: 基础镜像不存在

```
ERROR: failed to resolve source metadata
```

**解决方案**：
1. 检查基础镜像路径是否正确
2. 确认私有仓库中存在该镜像
3. 或改用 Docker Hub 镜像

### 问题3: 网络连接问题

```
ERROR: failed to fetch anonymous token
```

**解决方案**：
1. 检查网络连接
2. 使用私有仓库镜像
3. 配置 Docker 镜像加速器

### 问题4: Buildx 不可用

```
ERROR: Docker Buildx 未安装
```

**解决方案**：
1. 更新 Docker Desktop 到最新版本
2. 或手动安装 Buildx 插件

## 高级用法

### 手动构建（不使用脚本）

```bash
# 登录
docker login hub.easyops.online

# 构建并推送
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --build-arg BUILD_IMAGE=golang:1.23-alpine \
    --build-arg RUNTIME_IMAGE=alpine:3.20 \
    --tag hub.easyops.online/enterprise-navigator:v3.0.0 \
    --tag hub.easyops.online/enterprise-navigator:latest \
    --push \
    .
```

### 只构建不推送（测试）

```bash
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --build-arg BUILD_IMAGE=golang:1.23-alpine \
    --build-arg RUNTIME_IMAGE=alpine:3.20 \
    --tag enterprise-navigator:test \
    .
```

### 构建单个架构

```bash
# 只构建 AMD64
docker buildx build \
    --platform linux/amd64 \
    --tag enterprise-navigator:amd64 \
    --load \
    .

# 只构建 ARM64
docker buildx build \
    --platform linux/arm64 \
    --tag enterprise-navigator:arm64 \
    --load \
    .
```

## 最佳实践

1. **版本管理**
   - 使用语义化版本号（v1.0.0, v2.1.3）
   - 生产环境避免使用 latest 标签

2. **基础镜像**
   - 优先使用私有仓库镜像（提高构建速度）
   - 定期更新基础镜像获取安全补丁

3. **安全性**
   - 不要在代码中硬编码密码
   - 使用环境变量或密钥管理工具
   - 定期扫描镜像漏洞

4. **构建优化**
   - 利用 Docker 层缓存
   - 合理组织 Dockerfile 指令顺序
   - 使用 .dockerignore 排除不必要的文件

5. **CI/CD 集成**
   - 在 CI/CD 流水线中使用 `docker-build.sh`
   - 自动化版本号管理
   - 构建后自动部署

## 技术支持

如遇问题，请检查：
1. Docker 版本：`docker version`
2. Buildx 版本：`docker buildx version`
3. 登录状态：`docker login hub.easyops.online`
4. Builder 状态：`docker buildx ls`

## 相关资源

- [Docker Buildx 文档](https://docs.docker.com/buildx/working-with-buildx/)
- [多架构镜像构建](https://docs.docker.com/build/building/multi-platform/)
- [Dockerfile 最佳实践](https://docs.docker.com/develop/develop-images/dockerfile_best-practices/)


## 构建后操作

### 查看镜像信息

```bash
# 查看镜像详细信息（包含所有架构）
docker buildx imagetools inspect hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 查看镜像大小
docker images | grep enterprise-navigator
```

### 拉取镜像

```bash
# 拉取指定版本
docker pull hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 拉取最新版本
docker pull hub.easyops.online/selftest/enterprise-navigator:latest

# Docker 会自动拉取与当前系统架构匹配的镜像
```

### 运行容器

#### 方式1: 使用 docker run

```bash
docker run -d \
    --name enterprise-navigator \
    -p 9898:9898 \
    -v $(pwd)/data:/app/data \
    -v $(pwd)/logs:/app/logs \
    -v $(pwd)/backups:/app/backups \
    -e PORT=9898 \
    -e ENVIRONMENT=production \
    --restart unless-stopped \
    hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

**参数说明**：
- `-d`: 后台运行
- `--name`: 容器名称
- `-p 9898:9898`: 端口映射（主机:容器）
- `-v`: 挂载数据卷（持久化数据）
- `-e`: 环境变量
- `--restart unless-stopped`: 自动重启策略

#### 方式2: 使用 Docker Compose

更新 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  navigator:
    image: hub.easyops.online/selftest/enterprise-navigator:v3.0.0
    container_name: enterprise-navigator
    restart: unless-stopped
    ports:
      - "9898:9898"
    environment:
      - PORT=9898
      - ENVIRONMENT=production
      - DATABASE_PATH=/app/data/navigator.db
      - JWT_SECRET=your-jwt-secret
      - JWT_EXPIRATION=24h
      - ADMIN_PASSWORD=your-admin-password
      - TZ=Asia/Shanghai
    volumes:
      - ./data:/app/data
      - ./logs:/app/logs
      - ./backups:/app/backups
    networks:
      - navigator-network
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:9898/health"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 10s

networks:
  navigator-network:
    driver: bridge
```

启动服务：
```bash
docker compose up -d
```

查看日志：
```bash
docker compose logs -f
```

停止服务：
```bash
docker compose down
```

### 验证服务

```bash
# 检查容器状态
docker ps | grep navigator

# 查看容器日志
docker logs -f enterprise-navigator

# 测试健康检查
curl http://localhost:9898/health

# 访问应用
open http://localhost:9898
```


## 故障排除

### 常见问题及解决方案

#### 问题1: 权限不足 - unauthorized（最常见）

**错误信息**：
```
ERROR: failed to push: unauthorized to access repository: selftest/enterprise-navigator
action: push: unauthorized to access repository
error from registry: unauthorized to access repository: selftest/test-permission, action: push
```

**原因分析**：
1. 用户名或密码错误
2. 用户没有推送权限（即使项目是 public）
3. 项目/命名空间不存在
4. 用户不是项目成员

**重要说明**：
- ⚠️ Harbor 中的 "public" 项目只是允许匿名拉取镜像
- ⚠️ 推送操作始终需要明确的权限（Developer 或 Maintainer 角色）
- ⚠️ 即使项目设置为 public，用户仍然需要被添加为项目成员才能推送

**完整解决步骤**：

**步骤1: 验证登录信息**
```bash
# 退出登录
docker logout hub.easyops.online

# 重新登录（会提示输入密码）
docker login hub.easyops.online -u pipeline

# 或使用密码直接登录
echo 'Pipeline@easyops.online2026' | docker login hub.easyops.online -u pipeline --password-stdin
```

看到 `Login Succeeded` 表示登录成功。

**步骤2: 检查项目是否存在**

1. 打开浏览器访问：`https://hub.easyops.online`
2. 使用管理员账号登录
3. 点击左侧菜单"项目"
4. 查看项目列表中是否有 `selftest` 项目

如果不存在，创建项目：
- 点击"新建项目"按钮
- 项目名称：`selftest`
- 访问级别：选择"公开"或"私有"
- 点击"确定"

**步骤3: 添加用户到项目（关键步骤）**

这是解决权限问题的关键步骤：

1. 进入 `selftest` 项目（点击项目名称）
2. 点击"成员"标签页
3. 点击"添加成员"或"+用户"按钮
4. 在弹出的对话框中：
   - **成员名称**：输入 `pipeline`（或从下拉列表选择）
   - **角色**：选择 `Developer`（可推送）或 `Maintainer`（完全控制）
5. 点击"确定"保存

**角色权限对比**：

| 角色 | 拉取镜像 | 推送镜像 | 删除镜像 | 管理成员 | 推荐用途 |
|------|---------|---------|---------|---------|---------|
| Guest | ✅ | ❌ | ❌ | ❌ | 只读访问 |
| Developer | ✅ | ✅ | ❌ | ❌ | **CI/CD 推送（推荐）** |
| Maintainer | ✅ | ✅ | ✅ | ❌ | 项目维护 |
| ProjectAdmin | ✅ | ✅ | ✅ | ✅ | 项目管理员 |

**推荐**：给 `pipeline` 用户分配 `Developer` 角色，这样可以推送镜像但不能删除。

**步骤4: 验证权限配置**

添加成员后，立即测试推送权限：

```bash
# 1. 拉取一个测试镜像
docker pull alpine:latest

# 2. 打标签
docker tag alpine:latest hub.easyops.online/selftest/test-permission:latest

# 3. 尝试推送
docker push hub.easyops.online/selftest/test-permission:latest
```

**预期结果**：
```
The push refers to repository [hub.easyops.online/selftest/test-permission]
d8ad8cd72600: Pushed
latest: digest: sha256:xxxxx size: 528
```

如果看到 `Pushed` 和 `digest`，说明权限配置成功！

**步骤5: 清理测试镜像（可选）**

```bash
# 删除本地测试镜像
docker rmi hub.easyops.online/selftest/test-permission:latest

# 在 Harbor Web 界面删除测试镜像
# 进入项目 → 镜像仓库 → 找到 test-permission → 删除
```

**步骤6: 执行正式构建**

权限配置成功后，执行正式的多架构构建：

```bash
./docker-build.sh
```

**常见错误及解决**：

1. **找不到 pipeline 用户**
   - 确认用户名拼写正确
   - 可能需要先在 Harbor 中创建该用户
   - 联系 Harbor 管理员确认用户是否存在

2. **添加成员后仍然无法推送**
   - 等待 1-2 分钟（权限可能需要同步）
   - 重新登录 Docker：`docker logout && docker login`
   - 检查是否选择了正确的项目

3. **没有权限添加成员**
   - 需要 ProjectAdmin 或更高权限
   - 联系项目管理员或 Harbor 系统管理员

**快速诊断命令**：

```bash
# 检查当前登录状态
cat ~/.docker/config.json | grep hub.easyops.online

# 测试推送权限
docker pull alpine:latest
docker tag alpine:latest hub.easyops.online/selftest/test:v1
docker push hub.easyops.online/selftest/test:v1

# 如果推送成功，说明权限正常
# 如果推送失败，按照上述步骤检查权限配置
```

#### 问题2: 基础镜像不存在

**错误信息**：
```
ERROR: failed to resolve source metadata for hub.easyops.online/library/golang:1.26.12-alpine3.24
hub.easyops.online/library/golang:1.26.12-alpine3.24: not found
```

**原因分析**：
- 私有仓库中不存在指定的基础镜像
- 镜像路径或标签错误

**解决方案**：

**方案1: 推送基础镜像到私有仓库**
```bash
# 从 Docker Hub 拉取
docker pull golang:1.26.12-alpine3.24

# 打标签
docker tag golang:1.26.12-alpine3.24 hub.easyops.online/library/golang:1.26.12-alpine3.24

# 推送到私有仓库
docker push hub.easyops.online/library/golang:1.26.12-alpine3.24

# 对 alpine 镜像执行相同操作
docker pull alpine:3.24
docker tag alpine:3.24 hub.easyops.online/library/alpine:3.24
docker push hub.easyops.online/library/alpine:3.24
```

**方案2: 使用 Docker Hub 镜像**

修改 `.env.docker`：
```bash
BUILD_IMAGE=golang:1.23-alpine
RUNTIME_IMAGE=alpine:3.20
```

**方案3: 检查镜像路径**
```bash
# 在 Harbor 中查看实际的镜像路径
# 可能是：
# - hub.easyops.online/golang:1.26.12-alpine3.24（无 library 前缀）
# - hub.easyops.online/base/golang:1.26.12-alpine3.24（不同的命名空间）
```

#### 问题3: 网络连接问题

**错误信息**：
```
ERROR: failed to fetch anonymous token
Get "https://auth.docker.io/token": read tcp: connection reset by peer
```

**原因分析**：
- Docker Hub 连接不稳定
- 网络防火墙限制
- DNS 解析问题

**解决方案**：

**方案1: 使用私有仓库镜像**（推荐）
```bash
# 修改 .env.docker
BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24
```

**方案2: 配置 Docker 镜像加速器**

编辑 Docker 配置文件（macOS/Linux）：
```bash
# macOS: Docker Desktop → Preferences → Docker Engine
# Linux: /etc/docker/daemon.json

{
  "registry-mirrors": [
    "https://mirror.ccs.tencentyun.com",
    "https://registry.docker-cn.com"
  ]
}
```

重启 Docker：
```bash
# macOS
# Docker Desktop → Restart

# Linux
sudo systemctl restart docker
```

**方案3: 使用代理**
```bash
# 设置 HTTP 代理
export HTTP_PROXY=http://proxy.example.com:8080
export HTTPS_PROXY=http://proxy.example.com:8080

# 执行构建
./docker-build.sh
```

#### 问题4: Buildx 不可用

**错误信息**：
```
ERROR: Docker Buildx 未安装
```

**解决方案**：

**方案1: 更新 Docker Desktop**
- 下载最新版 Docker Desktop
- Buildx 已内置，无需额外安装

**方案2: 手动安装 Buildx**（Linux）
```bash
# 下载 buildx 插件
BUILDX_VERSION=v0.12.0
wget https://github.com/docker/buildx/releases/download/${BUILDX_VERSION}/buildx-${BUILDX_VERSION}.linux-amd64

# 安装到 Docker 插件目录
mkdir -p ~/.docker/cli-plugins
mv buildx-${BUILDX_VERSION}.linux-amd64 ~/.docker/cli-plugins/docker-buildx
chmod +x ~/.docker/cli-plugins/docker-buildx

# 验证安装
docker buildx version
```

#### 问题5: CGO 交叉编译失败

**错误信息**：
```
gcc: error: unrecognized command-line option '-m64'
```

**原因分析**：
- 在 ARM64 平台上编译 AMD64 目标时，缺少交叉编译工具链
- Dockerfile 中的编译命令不正确

**解决方案**：

确保 Dockerfile 使用正确的编译方式：
```dockerfile
# 正确的方式：不指定 GOOS 和 GOARCH
# Docker Buildx 会自动处理
RUN CGO_ENABLED=1 go build -a -ldflags="-s -w" -o navigator ./cmd/server/main.go
```

如果需要显式指定，使用 Buildx 提供的变量：
```dockerfile
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -a -ldflags="-s -w" -o navigator ./cmd/server/main.go
```

#### 问题6: 构建缓存问题

**症状**：
- 代码已更新，但构建使用了旧代码
- 依赖已更新，但没有重新下载

**解决方案**：

**清除构建缓存**：
```bash
# 清除所有构建缓存
docker buildx prune -a -f

# 清除特定 builder 的缓存
docker buildx prune --builder multiarch-builder -a -f
```

**强制重新构建**：
```bash
docker buildx build \
    --no-cache \
    --platform linux/amd64,linux/arm64 \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --push \
    .
```

#### 问题7: 磁盘空间不足

**错误信息**：
```
ERROR: failed to solve: no space left on device
```

**解决方案**：

**清理 Docker 资源**：
```bash
# 查看磁盘使用情况
docker system df

# 清理未使用的资源
docker system prune -a -f

# 清理构建缓存
docker buildx prune -a -f

# 清理未使用的卷
docker volume prune -f
```

**增加 Docker 磁盘空间**（Docker Desktop）：
- macOS: Preferences → Resources → Disk image size
- 建议至少 50GB

#### 问题8: Builder 状态异常

**症状**：
- Builder 显示 `inactive` 或 `error`
- 构建时提示 builder 不可用

**解决方案**：

**重启 Builder**：
```bash
# 停止 builder
docker buildx stop multiarch-builder

# 删除 builder
docker buildx rm multiarch-builder

# 重新创建
docker buildx create --name multiarch-builder --use
docker buildx inspect --bootstrap
```

**检查 Builder 状态**：
```bash
docker buildx ls
docker buildx inspect multiarch-builder
```

#### 问题9: 推送速度慢

**症状**：
- 推送镜像到私有仓库非常慢
- 经常超时失败

**解决方案**：

**优化网络**：
```bash
# 使用内网地址（如果可用）
DOCKER_REGISTRY=registry.internal.com

# 使用 VPN 或专线连接
```

**分层推送**：
```bash
# 先推送基础镜像层
# 再推送应用层
# Docker 会自动复用已存在的层
```

**压缩传输**：
```bash
# Docker 默认使用 gzip 压缩
# 可以在 daemon.json 中配置压缩级别
{
  "max-concurrent-uploads": 5,
  "max-concurrent-downloads": 5
}
```

### 调试技巧

#### 1. 查看详细构建日志

```bash
# 使用 --progress=plain 显示完整日志
docker buildx build --progress=plain ...

# 保存日志到文件
docker buildx build --progress=plain ... 2>&1 | tee build.log
```

#### 2. 进入构建容器调试

```bash
# 构建时添加 --target 参数，只构建到某个阶段
docker buildx build --target builder --load -t debug:builder .

# 运行构建阶段的镜像
docker run -it --rm debug:builder sh

# 在容器内手动执行构建命令
go build -v ./cmd/server/main.go
```

#### 3. 检查镜像层

```bash
# 查看镜像历史
docker history hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 使用 dive 工具分析镜像
# https://github.com/wagoodman/dive
dive hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

#### 4. 测试单个架构

```bash
# 只构建 AMD64
docker buildx build --platform linux/amd64 --load -t test:amd64 .

# 只构建 ARM64
docker buildx build --platform linux/arm64 --load -t test:arm64 .

# 分别测试，定位问题
```

### 获取帮助

如果以上方法都无法解决问题，可以：

1. **查看构建日志**
   ```bash
   docker buildx build --progress=plain ... 2>&1 | tee build.log
   ```

2. **检查系统状态**
   ```bash
   docker version
   docker buildx version
   docker buildx ls
   docker system df
   ```

3. **查看 Docker 日志**
   ```bash
   # macOS
   # Docker Desktop → Troubleshoot → View logs
   
   # Linux
   journalctl -u docker -f
   ```

4. **联系技术支持**
   - 提供完整的错误信息
   - 提供构建日志
   - 提供系统信息


## 高级用法

### 构建单个架构镜像

有时只需要构建特定架构的镜像，可以指定单个平台。

#### 只构建 AMD64

```bash
docker buildx build \
    --platform linux/amd64 \
    --build-arg BUILD_IMAGE=golang:1.23-alpine \
    --build-arg RUNTIME_IMAGE=alpine:3.20 \
    --tag enterprise-navigator:amd64 \
    --load \
    .
```

**注意**：使用 `--load` 可以将镜像加载到本地 Docker，但只能用于单个平台。

#### 只构建 ARM64

```bash
docker buildx build \
    --platform linux/arm64 \
    --build-arg BUILD_IMAGE=golang:1.23-alpine \
    --build-arg RUNTIME_IMAGE=alpine:3.20 \
    --tag enterprise-navigator:arm64 \
    --load \
    .
```

### 构建更多架构

Docker Buildx 支持多种架构，可以根据需要添加。

```bash
docker buildx build \
    --platform linux/amd64,linux/arm64,linux/arm/v7,linux/386 \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --push \
    .
```

**支持的架构**：
- `linux/amd64` - x86_64（Intel/AMD 64位）
- `linux/arm64` - ARM 64位（Apple Silicon、树莓派4+、ARM服务器）
- `linux/arm/v7` - ARM 32位 v7（树莓派3、旧版ARM设备）
- `linux/arm/v6` - ARM 32位 v6（树莓派1、Zero）
- `linux/386` - x86 32位
- `linux/ppc64le` - PowerPC 64位小端
- `linux/s390x` - IBM System z
- `linux/riscv64` - RISC-V 64位

**注意**：
- 并非所有基础镜像都支持所有架构
- 构建更多架构会显著增加构建时间
- 根据实际需求选择架构

### 使用构建缓存加速

#### 本地缓存

Docker Buildx 默认使用本地缓存：

```bash
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --cache-from type=local,src=/tmp/buildx-cache \
    --cache-to type=local,dest=/tmp/buildx-cache \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --push \
    .
```

#### Registry 缓存

将缓存存储在镜像仓库中，团队共享：

```bash
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --cache-from type=registry,ref=hub.easyops.online/selftest/enterprise-navigator:buildcache \
    --cache-to type=registry,ref=hub.easyops.online/selftest/enterprise-navigator:buildcache,mode=max \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --push \
    .
```

**优势**：
- 团队成员共享缓存
- CI/CD 环境可以复用缓存
- 显著加快构建速度

### 自定义 Builder 配置

#### 创建高级 Builder

```bash
docker buildx create \
    --name advanced-builder \
    --driver docker-container \
    --driver-opt network=host \
    --driver-opt image=moby/buildkit:latest \
    --use
```

**参数说明**：
- `--driver docker-container`: 使用容器驱动（推荐）
- `--driver-opt network=host`: 使用主机网络（加快下载速度）
- `--driver-opt image=moby/buildkit:latest`: 指定 BuildKit 版本

#### 配置 Builder 资源限制

```bash
docker buildx create \
    --name resource-limited-builder \
    --driver docker-container \
    --driver-opt env.BUILDKIT_STEP_LOG_MAX_SIZE=10485760 \
    --driver-opt env.BUILDKIT_STEP_LOG_MAX_SPEED=10485760 \
    --use
```

### 导出镜像到文件

#### 导出为 tar 文件

```bash
# 构建并导出
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --output type=oci,dest=enterprise-navigator.tar \
    .

# 或导出为 Docker 格式
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    --output type=docker,dest=enterprise-navigator.tar \
    .
```

#### 从文件加载镜像

```bash
# 加载镜像
docker load < enterprise-navigator.tar

# 查看加载的镜像
docker images | grep enterprise-navigator
```

**使用场景**：
- 离线环境部署
- 镜像备份
- 跨网络传输

### 构建时注入密钥

有时需要在构建时访问私有资源（如私有 Git 仓库、私有 Go 模块）。

#### 使用 BuildKit 密钥

```bash
# 创建密钥文件
echo "github_token=ghp_xxxxxxxxxxxx" > .secrets

# 构建时挂载密钥
docker buildx build \
    --secret id=github_token,src=.secrets \
    --platform linux/amd64,linux/arm64 \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --push \
    .
```

在 Dockerfile 中使用：

```dockerfile
# 挂载密钥（不会保存在镜像层中）
RUN --mount=type=secret,id=github_token \
    export GITHUB_TOKEN=$(cat /run/secrets/github_token) && \
    go mod download
```

**安全性**：
- 密钥不会保存在镜像层中
- 构建完成后自动清除
- 适合 CI/CD 环境

### 多阶段构建优化

#### 并行构建多个阶段

```dockerfile
# 阶段1: 下载依赖
FROM golang:1.23-alpine AS deps
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# 阶段2: 构建前端（可以并行）
FROM node:18-alpine AS frontend
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# 阶段3: 构建后端
FROM deps AS builder
COPY . .
RUN go build -o app

# 阶段4: 最终镜像
FROM alpine:3.20
COPY --from=builder /app/app .
COPY --from=frontend /app/dist ./static
CMD ["./app"]
```

Docker Buildx 会自动并行构建 `deps` 和 `frontend` 阶段。

### CI/CD 集成

#### GitHub Actions 示例

```yaml
name: Build and Push Docker Image

on:
  push:
    tags:
      - 'v*'

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v3

      - name: Set up QEMU
        uses: docker/setup-qemu-action@v2

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v2

      - name: Login to Registry
        uses: docker/login-action@v2
        with:
          registry: hub.easyops.online
          username: ${{ secrets.REGISTRY_USERNAME }}
          password: ${{ secrets.REGISTRY_PASSWORD }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v4
        with:
          images: hub.easyops.online/selftest/enterprise-navigator
          tags: |
            type=semver,pattern={{version}}
            type=semver,pattern={{major}}.{{minor}}
            type=semver,pattern={{major}}
            type=sha

      - name: Build and push
        uses: docker/build-push-action@v4
        with:
          context: .
          platforms: linux/amd64,linux/arm64
          push: true
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=registry,ref=hub.easyops.online/selftest/enterprise-navigator:buildcache
          cache-to: type=registry,ref=hub.easyops.online/selftest/enterprise-navigator:buildcache,mode=max
          build-args: |
            BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24
            RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24
```

#### GitLab CI 示例

```yaml
variables:
  DOCKER_REGISTRY: hub.easyops.online
  IMAGE_NAME: selftest/enterprise-navigator

stages:
  - build

build:
  stage: build
  image: docker:latest
  services:
    - docker:dind
  before_script:
    - docker login -u $REGISTRY_USERNAME -p $REGISTRY_PASSWORD $DOCKER_REGISTRY
    - docker run --privileged --rm tonistiigi/binfmt --install all
    - docker buildx create --use
  script:
    - |
      docker buildx build \
        --platform linux/amd64,linux/arm64 \
        --build-arg BUILD_IMAGE=$DOCKER_REGISTRY/library/golang:1.26.12-alpine3.24 \
        --build-arg RUNTIME_IMAGE=$DOCKER_REGISTRY/library/alpine:3.24 \
        --tag $DOCKER_REGISTRY/$IMAGE_NAME:$CI_COMMIT_TAG \
        --tag $DOCKER_REGISTRY/$IMAGE_NAME:latest \
        --push \
        .
  only:
    - tags
```

### 镜像签名和验证

#### 使用 Docker Content Trust

```bash
# 启用内容信任
export DOCKER_CONTENT_TRUST=1

# 推送签名的镜像
docker push hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 拉取时自动验证签名
docker pull hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

#### 使用 Cosign 签名

```bash
# 安装 cosign
brew install cosign

# 生成密钥对
cosign generate-key-pair

# 签名镜像
cosign sign --key cosign.key hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 验证签名
cosign verify --key cosign.pub hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

### 镜像扫描

#### 使用 Trivy 扫描漏洞

```bash
# 安装 trivy
brew install trivy

# 扫描镜像
trivy image hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 只显示高危和严重漏洞
trivy image --severity HIGH,CRITICAL hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 生成报告
trivy image --format json --output report.json hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

#### 集成到 CI/CD

```yaml
# GitHub Actions
- name: Run Trivy vulnerability scanner
  uses: aquasecurity/trivy-action@master
  with:
    image-ref: hub.easyops.online/selftest/enterprise-navigator:v3.0.0
    format: 'sarif'
    output: 'trivy-results.sarif'

- name: Upload Trivy results to GitHub Security
  uses: github/codeql-action/upload-sarif@v2
  with:
    sarif_file: 'trivy-results.sarif'
```


## 最佳实践

### 1. 版本管理

#### 使用语义化版本号

```bash
# 遵循 SemVer 规范
v1.0.0  # 主版本.次版本.修订号
v1.1.0  # 新增功能，向下兼容
v1.1.1  # Bug 修复
v2.0.0  # 不兼容的 API 变更
```

#### 多标签策略

```bash
# 为同一个镜像打多个标签
docker buildx build \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0.0 \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3.0 \
    --tag hub.easyops.online/selftest/enterprise-navigator:v3 \
    --tag hub.easyops.online/selftest/enterprise-navigator:latest \
    --push \
    .
```

**标签策略**：
- `v3.0.0` - 完整版本号（推荐生产环境使用）
- `v3.0` - 次版本号（自动获取补丁更新）
- `v3` - 主版本号（自动获取次版本更新）
- `latest` - 最新版本（仅用于开发测试）

#### 避免使用 latest

**不推荐**：
```yaml
# docker-compose.yml
services:
  app:
    image: hub.easyops.online/selftest/enterprise-navigator:latest
```

**推荐**：
```yaml
# docker-compose.yml
services:
  app:
    image: hub.easyops.online/selftest/enterprise-navigator:v3.0.0
```

**原因**：
- `latest` 标签会变化，导致不可预测的行为
- 难以回滚到特定版本
- 生产环境应该使用固定版本

### 2. 基础镜像管理

#### 固定基础镜像版本

**不推荐**：
```dockerfile
FROM golang:alpine
FROM alpine:latest
```

**推荐**：
```dockerfile
FROM golang:1.23-alpine3.20
FROM alpine:3.20
```

**原因**：
- 确保构建的可重复性
- 避免基础镜像更新导致的问题
- 便于追踪和审计

#### 定期更新基础镜像

```bash
# 每月检查基础镜像更新
docker pull golang:1.23-alpine3.20
docker pull alpine:3.20

# 扫描漏洞
trivy image golang:1.23-alpine3.20
trivy image alpine:3.20

# 如果有安全更新，重新构建应用镜像
./docker-build.sh
```

#### 使用私有仓库镜像

**优势**：
- 提高构建速度（内网访问）
- 避免外网依赖
- 统一管理基础镜像
- 安全审计和控制

**实施步骤**：
```bash
# 1. 从 Docker Hub 拉取
docker pull golang:1.23-alpine3.20
docker pull alpine:3.20

# 2. 推送到私有仓库
docker tag golang:1.23-alpine3.20 hub.easyops.online/library/golang:1.23-alpine3.20
docker push hub.easyops.online/library/golang:1.23-alpine3.20

docker tag alpine:3.20 hub.easyops.online/library/alpine:3.20
docker push hub.easyops.online/library/alpine:3.20

# 3. 更新 .env.docker
BUILD_IMAGE=hub.easyops.online/library/golang:1.23-alpine3.20
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.20
```

### 3. 安全性

#### 不要在镜像中存储密钥

**错误做法**：
```dockerfile
# 不要这样做！
ENV DATABASE_PASSWORD=secret123
COPY .env /app/.env
```

**正确做法**：
```bash
# 通过环境变量传递
docker run -e DATABASE_PASSWORD=secret123 ...

# 或使用 Docker Secrets
docker secret create db_password password.txt
docker service create --secret db_password ...
```

#### 使用非 root 用户运行

```dockerfile
# 创建非 root 用户
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

# 切换用户
USER appuser

# 以非 root 用户运行应用
CMD ["./app"]
```

**验证**：
```bash
# 检查容器内的用户
docker exec enterprise-navigator whoami
# 输出: appuser
```

#### 最小化镜像内容

```dockerfile
# 使用多阶段构建
FROM golang:1.23-alpine AS builder
# ... 构建步骤

# 最终镜像只包含必要文件
FROM alpine:3.20
COPY --from=builder /app/binary /app/binary
# 不包含源代码、构建工具等
```

#### 定期扫描漏洞

```bash
# 每周扫描一次
trivy image hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 设置 CI/CD 自动扫描
# 发现高危漏洞时阻止部署
```

### 4. 构建优化

#### 利用层缓存

```dockerfile
# 好的做法：将不常变化的放在前面
FROM golang:1.23-alpine
WORKDIR /app

# 先复制依赖文件（不常变化）
COPY go.mod go.sum ./
RUN go mod download

# 再复制源代码（经常变化）
COPY . .
RUN go build -o app
```

#### 减小镜像体积

**技巧1：使用 Alpine 基础镜像**
```dockerfile
FROM alpine:3.20  # ~5MB
# 而不是
FROM ubuntu:22.04  # ~77MB
```

**技巧2：清理缓存**
```dockerfile
RUN apk add --no-cache git gcc && \
    go build -o app && \
    apk del git gcc  # 删除构建工具
```

**技巧3：合并 RUN 指令**
```dockerfile
# 不好
RUN apk update
RUN apk add git
RUN apk add gcc

# 好
RUN apk update && \
    apk add --no-cache git gcc
```

**技巧4：使用 .dockerignore**
```
# .dockerignore
.git
.gitignore
*.md
.env*
node_modules
data
logs
backups
*.log
.DS_Store
```

#### 并行构建

```bash
# Docker Buildx 自动并行构建多个架构
# 充分利用多核 CPU
docker buildx build --platform linux/amd64,linux/arm64 ...
```

### 5. 监控和日志

#### 配置健康检查

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:9898/health || exit 1
```

**验证**：
```bash
# 查看健康状态
docker ps
# STATUS 列会显示 healthy 或 unhealthy

# 查看健康检查日志
docker inspect --format='{{json .State.Health}}' enterprise-navigator | jq
```

#### 结构化日志

```go
// 使用结构化日志库
import "github.com/sirupsen/logrus"

log.WithFields(logrus.Fields{
    "user_id": 123,
    "action": "login",
}).Info("User logged in")
```

**输出**：
```json
{"level":"info","user_id":123,"action":"login","msg":"User logged in","time":"2026-02-13T10:00:00Z"}
```

#### 日志收集

```yaml
# docker-compose.yml
services:
  app:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

### 6. 文档和注释

#### Dockerfile 注释

```dockerfile
# 多阶段构建 Dockerfile - 支持多架构
# 维护者: DevOps Team <devops@example.com>
# 最后更新: 2026-02-13

# 阶段1: 构建阶段
# 使用 Alpine 基础镜像减小体积
FROM golang:1.23-alpine AS builder

# 安装构建依赖
# - git: go mod download 需要
# - gcc: CGO 编译需要
# - sqlite-dev: SQLite 开发库
RUN apk add --no-cache git gcc musl-dev sqlite-dev

# ... 其他步骤
```

#### 维护 CHANGELOG

```markdown
# CHANGELOG

## [3.0.0] - 2026-02-13
### Added
- 多架构支持（AMD64 和 ARM64）
- 健康检查端点
- 结构化日志

### Changed
- 升级 Go 到 1.23
- 优化镜像体积（从 100MB 降到 30MB）

### Fixed
- 修复时区问题
- 修复权限问题
```

### 7. 团队协作

#### 统一构建环境

```bash
# 团队成员使用相同的 .env.docker 配置
# 提交到代码仓库（去除敏感信息）

# .env.docker.example
DOCKER_REGISTRY=hub.easyops.online
REGISTRY_NAMESPACE=selftest
IMAGE_NAME=enterprise-navigator
IMAGE_VERSION=v3.0.0
BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24

# 敏感信息通过环境变量或密钥管理工具提供
# REGISTRY_USERNAME=
# REGISTRY_PASSWORD=
```

#### 代码审查清单

构建相关的代码审查要点：
- [ ] Dockerfile 是否使用固定版本的基础镜像
- [ ] 是否使用非 root 用户运行
- [ ] 是否配置了健康检查
- [ ] 是否使用了 .dockerignore
- [ ] 是否有适当的注释
- [ ] 镜像体积是否合理
- [ ] 是否通过了安全扫描

#### 知识分享

```bash
# 定期分享构建经验
# 记录常见问题和解决方案
# 更新团队文档
```

### 8. 性能优化

#### 使用构建缓存

```bash
# 使用 Registry 缓存（团队共享）
docker buildx build \
    --cache-from type=registry,ref=hub.easyops.online/selftest/enterprise-navigator:buildcache \
    --cache-to type=registry,ref=hub.easyops.online/selftest/enterprise-navigator:buildcache,mode=max \
    ...
```

#### 优化依赖下载

```dockerfile
# 使用国内镜像源
RUN go env -w GOPROXY=https://goproxy.cn,direct

# 或使用私有 Go 代理
RUN go env -w GOPROXY=https://goproxy.company.com,direct
```

#### 并行测试

```dockerfile
# 在构建阶段运行测试
FROM builder AS tester
RUN go test -v -parallel 4 ./...

# 最终镜像不包含测试
FROM alpine:3.20 AS final
COPY --from=builder /app/binary .
```

## 技术支持

### 诊断信息收集

遇到问题时，请收集以下信息：

```bash
# 1. 系统信息
uname -a
docker version
docker buildx version

# 2. Builder 状态
docker buildx ls
docker buildx inspect multiarch-builder

# 3. 构建日志
docker buildx build --progress=plain ... 2>&1 | tee build.log

# 4. 镜像信息
docker buildx imagetools inspect hub.easyops.online/selftest/enterprise-navigator:v3.0.0

# 5. 磁盘空间
docker system df
df -h

# 6. 网络连接
ping hub.easyops.online
curl -I https://hub.easyops.online/v2/
```

### 常用命令速查

```bash
# 查看 Docker 版本
docker version

# 查看 Buildx 版本
docker buildx version

# 列出所有 builder
docker buildx ls

# 创建新 builder
docker buildx create --name mybuilder --use

# 删除 builder
docker buildx rm mybuilder

# 清理构建缓存
docker buildx prune -a -f

# 查看镜像详情
docker buildx imagetools inspect <image>

# 登录私有仓库
docker login hub.easyops.online

# 查看磁盘使用
docker system df

# 清理未使用资源
docker system prune -a -f

# 查看容器日志
docker logs -f <container>

# 进入容器
docker exec -it <container> sh

# 查看容器进程
docker top <container>

# 查看容器资源使用
docker stats <container>
```

### 相关资源

#### 官方文档

- [Docker 官方文档](https://docs.docker.com/)
- [Docker Buildx 文档](https://docs.docker.com/buildx/working-with-buildx/)
- [多平台构建指南](https://docs.docker.com/build/building/multi-platform/)
- [Dockerfile 最佳实践](https://docs.docker.com/develop/develop-images/dockerfile_best-practices/)
- [Docker Compose 文档](https://docs.docker.com/compose/)

#### 工具和资源

- [Dive](https://github.com/wagoodman/dive) - 镜像层分析工具
- [Trivy](https://github.com/aquasecurity/trivy) - 漏洞扫描工具
- [Hadolint](https://github.com/hadolint/hadolint) - Dockerfile 语法检查
- [Docker Hub](https://hub.docker.com/) - 公共镜像仓库
- [Harbor](https://goharbor.io/) - 企业级私有仓库

#### 社区和支持

- [Docker 社区论坛](https://forums.docker.com/)
- [Stack Overflow - Docker 标签](https://stackoverflow.com/questions/tagged/docker)
- [GitHub - Docker](https://github.com/docker)
- [Docker Slack 社区](https://dockercommunity.slack.com/)

### 联系方式

如果本文档无法解决您的问题，请联系：

- **技术支持邮箱**: devops@example.com
- **内部文档**: https://wiki.company.com/docker
- **问题追踪**: https://jira.company.com/projects/DOCKER

---

## 附录

### A. 完整配置示例

#### .env.docker

```bash
# Docker 私有仓库配置
DOCKER_REGISTRY=hub.easyops.online
REGISTRY_NAMESPACE=selftest
IMAGE_NAME=enterprise-navigator
IMAGE_VERSION=v3.0.0

# 认证信息
REGISTRY_USERNAME=pipeline
REGISTRY_PASSWORD=your-password-here

# 基础镜像
BUILD_IMAGE=hub.easyops.online/library/golang:1.26.12-alpine3.24
RUNTIME_IMAGE=hub.easyops.online/library/alpine:3.24
```

#### docker-compose.yml

```yaml
version: '3.8'

services:
  navigator:
    image: hub.easyops.online/selftest/enterprise-navigator:v3.0.0
    container_name: enterprise-navigator
    restart: unless-stopped
    ports:
      - "9898:9898"
    environment:
      - PORT=9898
      - ENVIRONMENT=production
      - DATABASE_PATH=/app/data/navigator.db
      - TZ=Asia/Shanghai
    volumes:
      - ./data:/app/data
      - ./logs:/app/logs
      - ./backups:/app/backups
    networks:
      - navigator-network
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:9898/health"]
      interval: 30s
      timeout: 3s
      retries: 3

networks:
  navigator-network:
    driver: bridge
```

### B. 故障排除流程图

```
遇到构建问题
    ↓
检查网络连接
    ↓ 正常
检查 Docker 版本
    ↓ 正常
检查 Buildx 状态
    ↓ 正常
检查基础镜像
    ↓ 存在
检查仓库权限
    ↓ 有权限
查看详细日志
    ↓
定位具体错误
    ↓
参考故障排除章节
    ↓
解决问题
```

### C. 版本历史

| 版本 | 日期 | 变更内容 |
|------|------|----------|
| 1.0.0 | 2026-02-13 | 初始版本，支持多架构构建 |
| 1.1.0 | 待定 | 计划添加更多架构支持 |

---

**文档版本**: 1.0.0  
**最后更新**: 2026-02-13  
**维护者**: DevOps Team
