# AGENTS.md

项目协作说明。给接手本项目的工程师与 AI 助手看，避免踩重复的坑。

## 项目定位

企业内部站点导航。前台供员工浏览内网系统入口，后台供管理员维护站点、分类与品牌配置。

## 技术栈

| 层 | 选型 |
|----|------|
| 后端 | Go 1.26 + Fiber v2 + GORM + SQLite |
| 前端 | Vue 3 + Vite + TypeScript + Element Plus + Vue Router |
| 交付 | 前端构建产物落在 `internal/static/web`，由 Go `embed` 打进单二进制 |
| 容器 | 多阶段构建：node 26 构建前端 → golang 1.26 编译 → alpine 3.24 运行 |

## 目录结构

```
cmd/server/            Go 入口与全部路由注册（setupRoutes）
internal/
  handlers/            HTTP 处理器（thin，只做参数解析与响应封装）
  services/            业务逻辑与数据访问（含备份、对象存储）
  models/              GORM 模型 + 请求/响应结构体
  database/            连接、版本化迁移、种子数据
  middleware/          JWT、审计、限流、缓存头
  static/              静态资源 embed 与 MIME/缓存处理
    web/               ← 前端构建产物（完全由 Vite 生成）
  cache/               搜索结果缓存（写操作会失效）
  performance/         性能采样与健康检查
  interfaces/          跨包接口定义
frontend/              Vue 工程（源码）
  src/
    api/               fetch 封装与接口定义
    components/        可复用组件（顶栏、卡片、图标降级）
    layouts/           后台布局（侧栏 + 顶栏）
    router/            路由与登录守卫
    views/             页面（前台 / 登录 / admin 六个模块）
    stores/            轻量响应式 store（未引入 Pinia）
    styles/            设计令牌、Element Plus 映射、基础样式
    utils/             格式化、颜色哈希等工具
```

> 早期用于记录设计稿的 `design-system/` 已随 v4.0.0 移除，设计令牌以 `frontend/src/styles/tokens.scss` 为唯一来源。

## 构建与运行

```bash
# 前端开发（需另开终端跑 make dev 提供 API）
make web-install
make web-dev          # http://localhost:5173，/api 与 /uploads 已代理到 9898

# 本地完整构建
make build            # 等价于 web-build + go build
./build/navigator

# 容器
docker compose up -d --build
```

## 必须知道的约定

### 1. 静态资源走 embed，改了前端必须重新编译 Go

`internal/static/embed.go` 用 `//go:embed web` 打包。**只跑 `npm run build` 不会让运行中的二进制生效**，必须重新 `go build`。

`frontend/vite.config.ts` 的 `outDir` 指向 `../internal/static/web`，`emptyOutDir: true`。构建前 `scripts/clean-assets.mjs` 会清空整个输出目录：vite 对位于项目根之外的 outDir 不会自动清理，只删 assets 会残留旧 hash 文件，导致 HTML 与 chunk 版本错配。

### 1.1 静态服务不能用 `c.Send`

`internal/static/embed.go` 里必须用 `c.Response().SetBody()`。Fiber 的 `c.Send()` 走 `SetBodyRaw` 不复制，fasthttp 回收缓冲后会复写该内存；一旦叠加任何缓存，不同文件的内容会互相污染，表现为 JS 拿到 CSS 的 MIME、chunk 不提供预期 export。同理，不要再给静态文件加自定义内存缓存。

另外：资源缺失（带扩展名）必须返回 404，不能回退 `index.html`，否则浏览器会把 HTML 当模块解析。

### 2. 数据库迁移要用版本化列表

`internal/database/migrations.go` 里的 `migrations` 切片是唯一生效入口（`RunMigrationsWithVersioning`）。`database.go` 中的 `runMigrations()` 是历史遗留，未被调用，不要往里加迁移。

新增表时：
1. 在 `models` 定义结构体；
2. 在 `migrations` 追加 `{Version: "00X_name", Up, Down}`；
3. 实现 `migration00XUp/Down`。

### 3. 主题与主色是运行时计算的

- 设计令牌在 `src/styles/tokens.scss`，Element Plus 变量映射在 `src/styles/element.scss`，不要在主色上硬编码色值。
- 主色由后台配置（`system_settings.primary_color`）下发，`src/stores/theme.ts` 的 `applyPrimaryColor()` 会生成 `--el-color-primary-light-3/5/7/8/9` 等色阶；**切换明暗主题后必须调用 `refreshThemeColors()`**，否则浅色阶不会按深色背景重新混合。

### 4. 上传文件不能进二进制

`UPLOAD_DIR`（默认 `./data/uploads`）是唯一的可写图片目录，通过 `/uploads` 静态路由对外。容器内该路径位于 `data` 卷下，随数据一起备份。不要试图把 logo 写到 `internal/static/web`。

### 4.1 备份恢复会重启进程

`POST /api/v1/admin/backup/restore` 完成替换后会主动 `os.Exit(0)`。原因是各业务服务（site/category/audit/setting…）在启动时缓存了 `*gorm.DB`，恢复只替换文件时连接仍指向旧库，会持续报 `database is closed`。

- 容器部署：`restart: unless-stopped` 会自动拉起，中断约 1-2 秒
- 本地二进制直接运行：进程退出后需手动重新启动

### 4.2 限流只作用于 API，assets 必须走长缓存

`middleware.RateLimit` 只对 `/api/` 计数。早期版本对全站生效，移动端首屏一次加载 50+ 个 chunk 就会触发 300 次/分钟的限制，页面直接变成 JSON 错误。

`middleware.NoCacheMiddleware` 对 `/assets/` 放行，带 hash 的产物由 `static.getCacheControlForPath` 设为 `immutable` 一年；入口 HTML 仍然 `no-store`，保证发版后立刻拿到新引用。

改缓存策略时注意：两个中间件都会覆写 `Cache-Control`，后者在 `c.Next()` 之后再次写入，容易盖掉前面的设置。

### 4.3 移动端站点管理用的是卡片列表

`SitesView.vue` 在 `isNarrow`（≤768px）时渲染 `.site-list` 卡片，而不是 `el-table`。原因：el-table 在 390px 下按比例压缩列宽，操作按钮会被裁到屏幕外，且 `fixed="right"` 在该宽度下不生效。

同类问题在审计页仍用表格（列少、不涉及行内操作），如需改造可参照站点页。

### 4.4 每次重建镜像都会留下一个 `<none>`

用同名 tag（`enterprise-site-navigator:v4.0.0`）重复构建时，新镜像会顶掉旧镜像的 tag，
旧镜像随即变成悬空镜像（`docker images` 里显示为 `<none>`）。这是 Docker 的正常行为，
不是构建失败 —— 但本地反复 `docker compose up -d --build` 会攒下一堆，每个约 50MB。

清理方式（按 label 精准匹配，不影响其他项目）：

```bash
make deploy        # 构建并重启，自动清理被顶掉的旧镜像
make image-prune   # 只清悬空镜像
make cache-prune   # 清构建缓存（磁盘紧张时）
```

另一个更占空间的是 **Build Cache**：每次改动都会写入新的层，旧层失效但不删除，
几十次构建后能到 20GB+。Docker Desktop 默认磁盘上限 60GB，超过才自动 GC，
所以平时不会自己收缩。

现在已写入构建流程，不需要手动干预：

| 位置 | 作用 |
|---|---|
| `make deploy` | 构建后自动清理旧镜像，并把缓存收敛到 8GB |
| `make cache-prune` | 单独收敛缓存（default 8GB / multiarch 5GB）|
| `buildx/buildkitd.toml` | 给 multiarch builder 配 GC 策略，超过 5GB 自动回收（重建 builder 后生效）|

缓存收敛按「最久未使用」回收，保留常用层（依赖下载、Go 编译中间结果），
下次构建仍然快；只有被删掉的冷层需要重算。

### 4.5 私有仓库推镜像别用 `docker tag` + `docker push`

本机（Apple Silicon）`docker pull` 拿到的是 **arm64** 单架构镜像。`docker tag` + `docker push`
推到内网仓库时，会把仓库里原有的**多架构清单覆盖成单 arm64**，之后 `buildx` 构建 linux/amd64
会拿到 arm64 的 golang/gcc，编译时报：

```
gcc: error: unrecognized command-line option '-m64'
```

正确做法是保留多架构：

```bash
# 分平台推
docker pull --platform linux/amd64 <img> && docker tag <img> ${REG}/<img>-amd64 && docker push ...
docker pull --platform linux/arm64 <img> && docker tag <img> ${REG}/<img>-arm64 && docker push ...
# 合成清单
docker manifest create ${REG}/<img> ${REG}/<img>-amd64 ${REG}/<img>-arm64
docker manifest push ${REG}/<img>
```

或用 `docker buildx imagetools create -t ${REG}/<img> <img>`（需能访问源仓库）。

### 4.6 APK 仓库分支必须跟基础镜像一致

`Dockerfile` 里用 `ARG ALPINE_REPO_VERSION` 控制 aliyun 镜像的 `/alpine/vX.Y/` 路径。
升级 `RUNTIME_IMAGE` 时如果忘了改这个值，apk 会按旧发行版装包。

### 4.5 后台视图用 KeepAlive 缓存，不要加路由过渡动画

`AdminLayout.vue` 的 `<router-view>` 用 `<KeepAlive>` 包住视图，切换菜单不销毁重建、不重新拉数据、
不闪 `el-loading` 遮罩。`base.scss` 里把内容区遮罩设为透明且隐藏 spinner；
`AdminLayout.vue` 空闲时（`requestIdleCallback`）预取全部后台路由 chunk，避免首次点击出现空白帧。

早期加过 `page-fade` 并行淡入淡出，反而因为新旧视图同时在文档流里造成高度跳动和半透明中间态，
不要再引入。缓存后视图不会在 `onMounted` 重新拉数据，如需要刷新用 `onActivated` 静默更新，别把
`loading` 置 true。

### 5. 站点图标的降级顺序

`components/SiteFavicon.vue` 的优先级：`site.icon_url`（后台上传）→ `<origin>/favicon.ico` → 首字标识。首字标识的颜色由 `hashHue(url)` 生成，保证同分类下不同站点颜色可区分。深色模式下图标容器固定浅底，否则黑色系 logo 会与背景糊在一起。

**首字标识是常驻底层，不是等图片失败后才渲染**：字母立即可见，`<img>` 叠在上层且只在 `@load` 成功后淡入覆盖。内网跨站 favicon 常因 DNS/连接挂起迟迟不触发 `error`，所以 favicon 探测有 3s 超时，超时即摘掉 `<img>` 停止请求、保留字母。不要改回 `v-if/v-else` 二选一渲染，否则会出现长时间的空白图标框。

### 6. 接口响应格式不统一

历史接口多为 `{success, data}`，部分处理器用 `fiber.Map{"error": "字符串"}`。前端 `src/api/client.ts` 已兼容两种形态，新接口统一用 `models.APIResponse`。

## 当前进度

| 阶段 | 内容 | 状态 |
|------|------|------|
| 一期 | 设计令牌、Vue 工程、前台导航页、登录页、站点配置与上传接口 | 已完成 |
| 二期 | 后台管理端六个模块（仪表盘/站点/分类/数据/审计/设置） | 已完成 |
| 二期补充 | 站点自定义图标（`site.icon_url`）+ 首字标识按 URL 哈希取色 | 已完成 |
| v4.0.0 | 对象存储上传、备份进度、备份恢复与导入 | 已完成 |

旧后台（`admin.html`、`js/admin/`、`static/libs/`、`ADMIN_README.md`）已在下述提交中删除，`/admin` 现由 Vue 路由接管。
