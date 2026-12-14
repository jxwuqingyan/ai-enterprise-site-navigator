# 企业站点导航系统

一个现代化的企业内部站点导航系统，提供美观的前台展示和强大的后台管理功能。

## ✨ 功能特性

### 前台用户界面（Vue3 + Element Plus）
- 🎨 面向企业内网的简洁设计，无霓虹与花哨动效
- 🌓 浅色为默认主题，支持深色切换，偏好本地记忆
- 🔍 搜索站点名称、描述与网址，命中关键词高亮
- 📂 顶部分类快捷筛选，按分类分组展示站点
- 📱 响应式布局，桌面 4 列 / 平板 2-3 列 / 手机 1 列
- 🕐 顶栏显示当前日期、星期与时间（可后台关闭）
- 🏢 可在后台上传 logo、favicon，自定义站点名与主色
- 🧾 可自定义页脚文案、ICP 备案号与公安备案号
- 🌐 支持局域网访问与站内单页路由
- 💾 设计令牌与主题变量统一，主色变更即时生效

### 后台管理系统（Vue3 + Element Plus）
- 📊 统计仪表板（站点/分类/审计概览、分类分布、最近操作）
- 🖼️ 站点图标：支持为单个站点上传图标，未设置时自动取 favicon，再降级为首字标识
- 🌐 站点管理（CRUD操作、批量操作、拖拽排序）
- 📁 分类管理（颜色和图标自定义、拖拽排序）
- 💾 数据导入导出（JSON/CSV 格式）
- 🔄 备份文件列表：一键恢复、删除、导入本地 .db，恢复前自动留存快照
- ⏰ 定时自动备份（可配置时间与保留天数），备份配置持久化，重启不丢失
- ⏱️ 立即备份异步执行，实时展示阶段与进度
- ☁️ 备份自动上传 S3 兼容对象存储（AWS S3 / 阿里云 OSS / 腾讯云 COS / MinIO）
- 📜 操作日志审计（详细的操作记录）
- 🔐 密码修改功能
- ⚙️ 系统设置（站点名、Logo、主色、页脚、备案号、改密、备份策略）
- 🔒 强制登录验证（每次访问都需要密码）

## 🚀 快速开始

### 方式一：使用 Docker（推荐）

#### 环境要求
- Docker 20.10+
- Docker Compose 2.0+

#### 启动步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd enterprise-site-navigator
```

2. **使用 Docker Compose 启动**
```bash
# 构建并启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down

# 重启服务
docker-compose restart
```

3. **访问应用**
- 前台用户界面: http://localhost:9898
- 后台管理系统: http://localhost:9898/admin.html
- 登录页面: http://localhost:9898/login.html

#### Docker 常用命令

```bash
# 查看容器状态
docker-compose ps

# 查看实时日志
docker-compose logs -f navigator

# 进入容器
docker-compose exec navigator sh

# 重新构建镜像
docker-compose build --no-cache

# 停止并删除容器、网络
docker-compose down

# 停止并删除容器、网络、卷
docker-compose down -v
```

#### 数据持久化

Docker 部署会自动创建以下目录映射：
- `./data` - 数据库文件
- `./logs` - 日志文件
- `./backups` - 备份文件

这些目录会在宿主机上持久化，即使删除容器数据也不会丢失。

### 后台入口

后台为单页应用，登录后进入 `/admin`：

| 路径 | 功能 |
|------|------|
| `/admin/dashboard` | 仪表盘 |
| `/admin/sites` | 站点管理 |
| `/admin/categories` | 分类管理 |
| `/admin/data` | 导入导出与备份 |
| `/admin/audit` | 审计日志 |
| `/admin/settings` | 系统设置 |

### 方式二：本地编译运行

#### 环境要求
- Go 1.26+
- SQLite 3

#### 安装步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd enterprise-site-navigator
```

2. **安装依赖**
```bash
go mod tidy
```

3. **快速启动（推荐）**
```bash
./start.sh
```

或者使用 Make 命令：
```bash
make dev
```

或者手动启动：

4. **编译项目**
```bash
make build
# 或
go build -o build/navigator ./cmd/server/main.go
```

5. **运行服务**
```bash
./build/navigator
```

6. **访问应用**
- 前台用户界面: http://localhost:9898
- 后台管理系统: http://localhost:9898/admin.html
- 登录页面: http://localhost:9898/login.html

## 🌐 访问地址

### 前台用户界面
- **地址**: http://localhost:9898
- **说明**: 用户浏览和搜索站点的主界面
- **功能**:
  - 浏览所有站点
  - 按分类筛选
  - 实时搜索
  - 响应式设计
  - 自定义页面标题和页脚

### 后台管理系统
- **地址**: http://localhost:9898/admin.html
- **说明**: 管理员后台管理界面
- **需要登录**: 是（每次访问都需要输入密码）
- **功能**:
  - 统计仪表板
  - 站点管理（增删改查、批量操作）
  - 分类管理（拖拽排序）
  - 数据导入导出
  - 数据备份与还原
  - 操作日志审计
  - 系统设置
  - 密码修改

### 登录页面
- **地址**: http://localhost:9898/login.html
- **说明**: 管理员登录页面

## 🔐 默认凭据

- **管理员密码**: `Admin@2026!`（`config` 默认值，`docker-compose.yml` 中通过 `ADMIN_PASSWORD` 覆盖）
- **注意**: 部署到生产环境前请务必改掉，两种方式任选：
  - 修改 `docker-compose.yml` 的 `ADMIN_PASSWORD` 后 `docker compose up -d`
  - 登录后台 → 系统设置 → 修改密码
- **安全特性**:
  - 每次访问后台都需要重新登录
  - 关闭浏览器标签页后自动清除登录状态
  - 支持在线修改密码

## 📁 项目结构

```
enterprise-site-navigator/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── config/                      # 配置管理
├── internal/
│   ├── cache/                  # 搜索结果缓存
│   ├── database/               # 数据库连接、迁移、查询优化
│   ├── handlers/               # HTTP 处理器
│   ├── interfaces/             # 跨包接口定义
│   ├── middleware/             # 中间件（限流、安全头、日志）
│   ├── models/                 # 数据模型
│   ├── performance/            # 性能监控
│   ├── services/               # 业务逻辑（含备份、对象存储）
│   └── static/                 # 静态文件服务（embed）
├── frontend/                   # Vue3 + Vite 前端工程（源码）
│   ├── src/
│   │   ├── api/                # 接口封装
│   │   ├── components/         # 通用组件（顶栏、卡片、图标降级等）
│   │   ├── layouts/            # 后台布局（侧栏、顶栏）
│   │   ├── router/             # 路由与登录守卫
│   │   ├── stores/             # 站点配置与主题状态
│   │   ├── styles/             # 设计令牌与 Element Plus 主题映射
│   │   ├── utils/              # 格式化、颜色等工具
│   │   └── views/
│   │       ├── HomeView.vue    # 前台导航页
│   │       ├── LoginView.vue   # 登录页
│   │       └── admin/          # 后台六个模块
│   ├── scripts/                # 构建前后清理脚本
│   └── vite.config.ts          # 构建产物输出到 internal/static/web
├── data/                       # 数据库与上传文件（uploads/）
├── backups/                    # 备份文件目录（可挂载到宿主机）
├── logs/                       # 日志文件
├── monitoring/                 # 可选的 Prometheus / Loki / Grafana 配置
├── nginx/                      # 可选的反向代理与 HTTPS 配置示例
└── internal/static/web/        # 前端构建产物（由 Go embed 打包，勿手改）
    ├── index.html              # 单页入口
    └── assets/                 # 构建后的 JS / CSS（文件名带 hash）
```

> 前端改动后必须重新执行 `make build` 或 `docker compose up -d --build`，因为静态资源通过 `embed` 打进了二进制。

## 🔧 日志与日志级别

应用日志为结构化 JSON，直接写 stdout，便于 Loki / ELK / 云厂商日志服务采集。

```
{"time":"2026-12-14T15:11:52.514+08:00","level":"INFO","msg":"GET /api/v1/sites",
 "service":"navigator","version":"4.0.0","http_method":"GET","http_path":"/api/v1/sites",
 "route":"/api/v1/sites/","status":200,"latency_ms":4.13,"bytes":22959,
 "client_ip":"10.255.1.1","user_agent":"curl/8.8.0"}
```

| 环境变量 | 取值 | 默认 | 说明 |
|---|---|---|---|
| `LOG_LEVEL` | `debug` / `info` / `warn` / `error` | `info` | 部署时按需指定，排查问题临时开 `debug` |
| `LOG_FORMAT` | `json` / `console` | `json` | 本地开发用 `console` 更易读 |
| `LOG_SOURCE` | `0` / `1` | `0` | 开启后在日志中附带文件名与行号 |

两种指定方式：

```bash
# 1. 写进 .env（compose 会自动读取）
LOG_LEVEL=debug
LOG_FORMAT=console

# 2. 直接覆盖单个服务的环境变量
LOG_LEVEL=debug docker compose up -d
```

各类型日志的默认级别：

| 类型 | 级别 | 说明 |
|---|---|---|
| 页面、API 请求 | INFO | 含状态码、耗时、请求 ID |
| 4xx / 5xx | WARN / ERROR | 便于按级别筛选与告警 |
| 启动、迁移、备份 | INFO | 业务事件 |
| 静态资源、图片、字体 | DEBUG | 一次页面加载几十条，默认不输出 |
| 探针（`/health`、`/metrics`、Blackbox） | DEBUG | 高频探测 |
| 性能采样（每 30 秒） | DEBUG | 已有 `/metrics` 端点，无需重复落日志 |

## 🔧 配置说明

### 环境变量 (.env)

```env
# 服务器配置
PORT=9898
ENVIRONMENT=production

# 数据库与上传配置
DATABASE_PATH=./data/navigator.db
UPLOAD_DIR=./data/uploads      # logo、favicon 等上传文件目录

# JWT 配置
JWT_SECRET=enterprise-navigator-jwt-secret-2026
JWT_EXPIRATION=24h

# 管理员配置
ADMIN_PASSWORD=Admin@2026!
```

### 系统配置
- **运行环境**: 生产环境（production）
- **服务端口**: 9898
- **数据库**: SQLite (./data/navigator.db)
- **日志目录**: ./logs/
- **备份目录**: ./backups/

## 🎨 技术栈

### 后端
- **语言**: Go 1.26+
- **框架**: Fiber v2
- **ORM**: GORM
- **数据库**: SQLite
- **认证**: JWT
- **日志**: 自定义日志系统
- **性能监控**: 内置性能监控器

### 前端
- **框架**: Vue 3.5 + TypeScript
- **构建**: Vite 7
- **UI**: Element Plus 2.x（按需自动导入）
- **路由**: Vue Router 4
- **样式**: SCSS + CSS 变量（设计令牌驱动主题）
- **一期后台遗留**: Tailwind CSS 3.x / Chart.js 4.x / Day.js / SortableJS（二期重构后移除）

## 📖 API 文档

### 公开端点

#### 站点配置
```bash
GET /api/v1/settings    # 返回站点名称、logo、页脚、备案号、主色等前台所需配置
```

#### 获取所有站点
```http
GET /api/v1/sites
```

#### 获取激活的站点
```http
GET /api/v1/sites/active
```

#### 搜索站点
```http
GET /api/v1/sites/search?q=关键词
```

#### 获取分类列表
```http
GET /api/v1/categories
```

### 认证端点

#### 登录
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "password": "Admin@2026!"
}
```

#### 登出
```http
POST /api/v1/auth/logout
Authorization: Bearer <token>
```

#### 修改密码
```http
POST /api/v1/auth/change-password
Authorization: Bearer <token>
Content-Type: application/json

{
  "current_password": "Admin@2026!",
  "new_password": "NewPassword123!"
}
```

### 管理端点（需要认证）

#### 创建站点
```http
POST /api/v1/admin/sites
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "站点名称",
  "url": "https://example.com",
  "description": "站点描述",
  "category_id": 1,
  "icon": "https://example.com/icon.png",
  "is_active": true
}
```

#### 更新站点
```http
PUT /api/v1/admin/sites/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "新站点名称",
  "url": "https://example.com",
  "description": "新描述",
  "category_id": 1,
  "is_active": true
}
```

#### 删除站点
```http
DELETE /api/v1/admin/sites/:id
Authorization: Bearer <token>
```

#### 批量删除站点
```http
DELETE /api/v1/admin/sites/batch
Authorization: Bearer <token>
Content-Type: application/json

{
  "ids": [1, 2, 3]
}
```

#### 获取系统统计
```http
GET /api/v1/admin/stats
Authorization: Bearer <token>
```

#### 导出数据为 JSON
```http
GET /api/v1/admin/export/json
Authorization: Bearer <token>
```

#### 导出数据为 CSV
```http
GET /api/v1/admin/export/csv
Authorization: Bearer <token>
```

#### 导入数据
```http
POST /api/v1/admin/import/file
Authorization: Bearer <token>
Content-Type: multipart/form-data

file: <文件>
format: json|csv
overwrite_existing: true|false
```

#### 获取审计日志
```http
GET /api/v1/admin/audit/logs?offset=0&limit=50
Authorization: Bearer <token>
```

## 🛠️ 开发指南

### 编译开发版本
```bash
make dev
# 或
go run ./cmd/server/main.go
```

### 编译生产版本
```bash
make build
# 或
go build -ldflags="-s -w" -o build/navigator ./cmd/server/main.go
```

### 运行测试
```bash
go test ./...
```

### 清理编译文件
```bash
make clean
```

## 🐳 Docker 部署详解

### Docker 镜像构建

项目使用多阶段构建优化镜像大小：

**阶段1 - 构建阶段**:
- 基于 `golang:1.21-alpine`
- 安装构建依赖（gcc, musl-dev, sqlite-dev）
- 编译 Go 应用程序

**阶段2 - 运行阶段**:
- 基于 `alpine:latest`（最小化镜像）
- 仅包含运行时依赖
- 创建非 root 用户运行应用
- 最终镜像大小约 30-40MB

### 手动构建镜像

```bash
# 构建镜像
docker build -t enterprise-navigator:latest .

# 查看镜像
docker images | grep enterprise-navigator

# 运行容器
docker run -d \
  --name navigator \
  -p 9898:9898 \
  -v $(pwd)/data:/app/data \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/backups:/app/backups \
  -e ADMIN_PASSWORD=Admin@2026! \
  enterprise-navigator:latest
```

### Docker Compose 配置说明

**服务配置**:
- `restart: unless-stopped` - 自动重启策略
- `healthcheck` - 健康检查（每30秒检查一次）
- `networks` - 独立网络隔离

**环境变量**:
```yaml
environment:
  - PORT=9898                    # 服务端口
  - ENVIRONMENT=production       # 运行环境
  - DATABASE_PATH=/app/data/navigator.db  # 数据库路径
  - UPLOAD_DIR=/app/data/uploads          # 上传文件目录（随 data 卷持久化）
  - JWT_SECRET=your-secret       # JWT 密钥
  - JWT_EXPIRATION=24h           # Token 过期时间
  - ADMIN_PASSWORD=Admin@2026!   # 管理员密码
  - TZ=Asia/Shanghai             # 时区设置
```

**卷映射**:
```yaml
volumes:
  - ./data:/app/data           # 数据库持久化
  - ./logs:/app/logs           # 日志持久化
  - ./backups:/app/backups     # 备份持久化
```

### 生产环境部署建议

1. **修改默认密码**
```yaml
environment:
  - ADMIN_PASSWORD=YourStrongPassword123!
```

2. **使用环境变量文件**
```bash
# 创建 .env 文件
cat > .env << EOF
ADMIN_PASSWORD=YourStrongPassword123!
JWT_SECRET=your-random-secret-key-here
EOF

# 在 docker-compose.yml 中引用
env_file:
  - .env
```

3. **配置反向代理（Nginx）**
```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:9898;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

4. **启用 HTTPS**
```bash
# 使用 Let's Encrypt
certbot --nginx -d your-domain.com
```

5. **定期备份数据**
```bash
# 创建备份脚本
cat > backup.sh << 'EOF'
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
docker-compose exec -T navigator sh -c "cp /app/data/navigator.db /app/backups/navigator_${DATE}.db"
echo "备份完成: navigator_${DATE}.db"
EOF

chmod +x backup.sh

# 添加到 crontab（每天凌晨2点备份）
0 2 * * * /path/to/backup.sh
```

### Docker 故障排查

**容器无法启动**:
```bash
# 查看容器日志
docker-compose logs navigator

# 查看容器状态
docker-compose ps

# 检查端口占用
netstat -tlnp | grep 9898
```

**数据库权限问题**:
```bash
# 修复目录权限
sudo chown -R 1000:1000 data/ logs/ backups/
```

**重置容器**:
```bash
# 停止并删除容器
docker-compose down

# 删除数据（谨慎操作）
rm -rf data/navigator.db

# 重新启动
docker-compose up -d
```

**查看容器资源使用**:
```bash
# 查看 CPU 和内存使用
docker stats navigator

# 查看容器详细信息
docker inspect navigator
```

## 🔧 故障排查

### 端口被占用
```bash
# 查看占用端口的进程
lsof -i:9898

# 杀死占用端口的进程
lsof -ti:9898 | xargs kill -9
```

### 重新编译
```bash
make clean
make build
```

### 查看日志
```bash
# 查看应用日志
tail -f logs/app.log

# 查看错误日志
tail -f logs/error.log
```

### 数据库问题
```bash
# 备份数据库
cp data/navigator.db data/navigator.db.backup

# 重置数据库（会删除所有数据）
rm data/navigator.db
./build/navigator
```

## 📊 性能特性

- ✅ 数据库查询优化（索引优化）
- ✅ 搜索结果缓存
- ✅ 静态文件压缩（已禁用，避免解码错误）
- ✅ ETag 支持
- ✅ 性能监控
- ✅ 审计日志
- ✅ 速率限制（每分钟300次请求）
- ✅ 并发安全（使用读写锁）

## 💾 数据备份与还原

### 手动备份
1. 登录后台管理系统
2. 进入"数据管理"页面
3. 点击"创建备份"按钮
4. 备份文件将自动下载

### 还原备份
1. 登录后台管理系统
2. 进入"数据管理"页面
3. 点击"还原备份"按钮
4. 选择备份文件
5. 确认还原操作

### 定时自动备份
1. 登录后台管理系统
2. 进入"数据管理"页面
3. 启用"定时备份"开关
4. 配置备份时间（默认凌晨2点）
5. 设置保留天数（默认7天）
6. 点击"保存设置"

## 🔒 安全特性

- ✅ JWT 认证
- ✅ 密码加密存储
- ✅ 速率限制（防止暴力破解）
- ✅ IP 锁定机制（多次失败后锁定）
- ✅ 审计日志（记录所有操作）
- ✅ CORS 配置
- ✅ XSS 防护
- ✅ CSRF 防护
- ✅ 强制登录验证（sessionStorage）

## 🌐 浏览器支持

- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## 📝 更新日志

### v4.0.0 (2026-12-14)
- 🎨 前台与后台整体重构为 Vue3 + Element Plus，统一设计令牌与深浅色主题
- 🔍 顶栏集成搜索（`/` 聚焦），顶栏与分类栏滚动固定，时钟精确到秒
- 🖼️ 站点图标支持后台上传，未设置时依次回退 favicon、首字哈希取色
- 🗂️ 后台六个模块：仪表盘、站点、分类、数据、审计、设置
- 💾 备份能力增强：配置持久化、异步进度、文件列表、一键恢复、导入 .db
- ☁️ 备份自动上传 S3 兼容对象存储，支持测试连接
- 📱 移动端与平板适配：两行顶栏、卡片列表、单列布局
- ⚡ 静态资源长缓存 + 限流仅作用于 API，解决移动端首屏被限流拦截的问题

### v3.0.0 (2026-08-xx)
- 📦 支持离线部署，多阶段构建产出单二进制镜像
- 🐳 前端产物 embed 进 Go 程序，运行时无需额外静态目录

### v2.0.0 (2026-02-11)
- 🎨 全新的极简现代化设计风格
- 🌓 完整的暗黑/白色主题切换功能
- 🎯 优化的配色方案（亮色：纯白背景，暗色：深蓝黑背景）
- ✨ 改进的用户界面和交互体验
- 🌐 支持局域网访问（监听 0.0.0.0:9898）
- 💾 自动清除旧缓存机制（设置版本控制）
- 📱 完善的响应式布局优化
- 🎭 暗黑模式视觉增强（发光效果、更好的对比度）
- 🔧 修复所有文字在暗黑模式下的可读性问题
- 📐 优化分类筛选布局，节省垂直空间

### v1.0.0 (2026-02-11)
- ✨ 初始版本发布
- ✅ 完整的前后台功能
- ✅ 现代化UI设计
- ✅ 响应式布局
- ✅ 性能优化
- ✅ 数据备份与还原
- ✅ 定时自动备份
- ✅ 密码修改功能
- ✅ 强制登录验证
- ✅ 系统设置自定义

## 🔧 健康检查

```bash
curl http://localhost:9898/health
```

响应示例：
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "timestamp": "2026-02-11T19:00:00+08:00",
    "environment": "production",
    "database": "connected",
    "version": "1.0.0"
  }
}
```

## 📞 技术支持

如有问题，请查看：
- 本 README 文档
- logs/ 目录下的日志文件
- 提交 Issue 到项目仓库

## 📄 许可证

Copyright © 2026 企业站点导航系统

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📧 联系方式

如有问题或建议，请通过以下方式联系：
- 提交 Issue
- 发送邮件至项目维护者

---

**享受使用企业站点导航系统！** 🎉


# bug
1. 删除站点会失败；
2. 已添加的站点没法进行编辑