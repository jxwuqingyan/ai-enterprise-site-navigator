package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/handlers"
	"enterprise-site-navigator/internal/logging"
	"enterprise-site-navigator/internal/middleware"
	"enterprise-site-navigator/internal/performance"
	"enterprise-site-navigator/internal/services"
	"enterprise-site-navigator/internal/static"

	"github.com/gofiber/fiber/v2"
)

// appVersion 构建版本，可通过 -ldflags "-X main.appVersion=x.y.z" 注入
var appVersion = "v4.0.0"

func main() {
	// 日志最先初始化，保证后续所有输出都是结构化格式
	logger := logging.Init(appVersion)

	// 加载配置
	config.LoadConfig()
	logger.Info("应用启动",
		slog.String("environment", config.AppConfig.Environment),
		slog.String("port", config.AppConfig.Port),
	)

	// 初始化数据库
	if err := database.InitDatabase(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer func() {
		if err := database.CloseDatabase(); err != nil {
			log.Printf("关闭数据库连接失败: %v", err)
		}
	}()

	// 启动性能监控器
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	monitor := performance.GetGlobalMonitor()
	monitor.Start(ctx)
	defer monitor.Stop()

	// 初始化查询优化器与性能监控器的连接
	performance.InitializeQueryOptimizer()

	// 启动登录尝试清理例程
	middleware.StartCleanupRoutine()

	// 启动备份服务
	backupService := services.GetBackupService()
	backupService.Start()
	defer backupService.Stop()

	// 创建Fiber应用实例
	app := fiber.New(fiber.Config{
		AppName:      "企业站点导航服务",
		ServerHeader: "Enterprise Site Navigator",
		ErrorHandler: middleware.ErrorHandler,
		// 禁用启动消息（我们会自定义）
		DisableStartupMessage: true,
	})

	// 设置中间件
	middleware.SetupMiddleware(app)

	// 设置路由
	setupRoutes(app)

	// 优雅关闭处理
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("正在优雅关闭服务器...")
		
		// 停止性能监控器
		monitor.Stop()
		
		// 关闭服务器
		if err := app.Shutdown(); err != nil {
			log.Printf("服务器关闭失败: %v", err)
		}
	}()

	// 启动服务器
	address := fmt.Sprintf("0.0.0.0:%s", config.AppConfig.Port)
	log.Printf("🚀 服务器启动成功！")
	log.Printf("📍 本地访问: http://localhost:%s", config.AppConfig.Port)
	log.Printf("📍 网络访问: http://0.0.0.0:%s", config.AppConfig.Port)
	log.Printf("🔧 环境模式: %s", config.AppConfig.Environment)
	log.Printf("💾 数据库路径: %s", config.AppConfig.DatabasePath)
	log.Printf("🔐 JWT认证已启用")
	log.Printf("📊 性能监控已启用")
	
	if err := app.Listen(address); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

// setupRoutes 设置应用路由
func setupRoutes(app *fiber.App) {
	// 健康检查端点
	app.Get("/health", healthCheck)

	// Prometheus 指标端点（只读、免鉴权）。必须注册在静态文件服务之前，
	// 否则会被其回退逻辑拦截成 index.html。
	if os.Getenv("METRICS_ENABLED") != "false" {
		app.Get("/metrics", handlers.GetPrometheusMetrics)
	}

	// 上传资源目录（logo / favicon 等），必须在静态文件中间件之前注册，
	// 否则会被静态文件回退逻辑拦截成 index.html
	uploadDir := config.AppConfig.UploadDir
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		log.Printf("创建上传目录失败: %v", err)
	}
	app.Static("/uploads", uploadDir, fiber.Static{
		MaxAge:   86400,
		Compress: true,
	})

	// 设置静态文件服务（生产环境模式）
	staticConfig := static.StaticConfig{
		EnableCompression: true,
		EnableETag:        true,
		CacheControl:      "public, max-age=86400", // 24小时缓存
		MaxAge:            86400,
		DevMode:           false, // 强制使用生产模式
		DevRoot:           "",
	}
	
	if err := static.SetupStaticFileServer(app, staticConfig); err != nil {
		log.Fatalf("静态文件服务器设置失败: %v", err)
	}

	// API路由组
	api := app.Group("/api/v1")

	// 公开路由
	setupPublicRoutes(api)

	// 认证路由
	setupAuthRoutes(api)

	// 管理路由（需要认证）
	setupAdminRoutes(api)

	// 404处理 - 只处理API路径的404，其他路径返回index.html支持SPA
	app.Use(func(c *fiber.Ctx) error {
		path := c.Path()
		// 只对API路径和健康检查返回JSON格式的404错误
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/health") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "NOT_FOUND",
					"message": "请求的资源不存在",
				},
			})
		}
		
		// 对于其他路径（静态文件路径），返回index.html以支持SPA路由
		// 生产模式：从嵌入文件读取index.html
		content, err := static.GetEmbeddedFile("index.html")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("无法加载页面")
		}
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.Send(content)
	})
}

// setupPublicRoutes 设置公开路由
func setupPublicRoutes(api fiber.Router) {
	// 创建处理器实例
	siteHandler := handlers.NewSiteHandler(services.NewSiteService())
	categoryHandler := handlers.NewCategoryHandler(services.NewCategoryService())
	searchHandler := handlers.NewSearchHandler(services.NewSiteService())

	// 站点相关的公开端点
	sites := api.Group("/sites")
	sites.Get("/", siteHandler.GetAllSites)                    // 获取所有站点
	sites.Get("/active", siteHandler.GetActiveSites)           // 获取激活的站点
	sites.Get("/recent", siteHandler.GetRecentSites)           // 获取最近更新的站点
	sites.Get("/stats", siteHandler.GetSiteStats)              // 获取站点统计信息
	sites.Get("/search", siteHandler.SearchSites)              // 搜索站点（GET方式，支持查询参数）
	sites.Post("/search", siteHandler.SearchSitesWithFilters)  // 高级搜索（POST方式，支持复杂过滤器）
	sites.Get("/category/:categoryId", siteHandler.GetSitesByCategory) // 根据分类获取站点
	sites.Get("/date-range", siteHandler.GetSitesByDateRange)  // 根据日期范围获取站点
	sites.Post("/categories", siteHandler.GetSitesByMultipleCategories) // 根据多个分类获取站点

	// 分类相关的公开端点
	categories := api.Group("/categories")
	categories.Get("/", categoryHandler.GetAllCategories)              // 获取所有分类
	categories.Get("/with-sites", categoryHandler.GetCategoriesWithSites) // 获取包含站点的分类
	categories.Get("/with-active-sites", categoryHandler.GetCategoriesWithActiveSitesOnly) // 获取包含激活站点的分类
	categories.Get("/default", categoryHandler.GetDefaultCategory)     // 获取默认分类
	categories.Get("/stats", categoryHandler.GetCategoryStats)         // 获取分类统计信息
	categories.Get("/search", categoryHandler.SearchCategories)        // 搜索分类
	categories.Get("/:id", categoryHandler.GetCategoryByID)            // 根据ID获取分类
	categories.Get("/:id/with-sites", categoryHandler.GetCategoryWithSites) // 获取分类及其站点
	categories.Post("/by-ids", categoryHandler.GetCategoriesByIDs)     // 根据ID列表获取分类

	// 搜索相关的公开端点
	search := api.Group("/search")
	search.Post("/sessions", searchHandler.CreateSearchSession)        // 创建搜索会话
	search.Get("/sessions/:sessionId", searchHandler.GetSearchSession) // 获取搜索会话状态
	search.Get("/sessions/:sessionId/results", searchHandler.GetSearchResults) // 获取搜索结果
	search.Post("/sessions/:sessionId/execute", searchHandler.ExecuteSearch) // 执行搜索
	search.Post("/sessions/:sessionId/advanced", searchHandler.ExecuteAdvancedSearch) // 执行高级搜索
	search.Delete("/sessions/:sessionId", searchHandler.DeleteSearchSession) // 删除搜索会话

	// 兼容性端点 - 简单搜索接口
	api.Get("/search", siteHandler.SearchSites) // 直接搜索站点，兼容旧版本API

	// 站点全局配置（前台读取：站点名、logo、页脚、备案号、主色）
	settingHandler := handlers.NewSettingHandler(services.NewSettingService())
	api.Get("/settings", settingHandler.GetPublicSetting)
}

// setupAuthRoutes 设置认证路由
func setupAuthRoutes(api fiber.Router) {
	auth := api.Group("/auth")

	// 管理员登录
	auth.Post("/login", handlers.Login)

	// 管理员登出
	auth.Post("/logout", handlers.Logout)

	// 检查登录状态（不需要认证）
	auth.Get("/status", handlers.GetLoginStatus)

	// 需要认证的路由
	protected := auth.Use(middleware.JWTProtected())
	
	// 刷新令牌
	protected.Post("/refresh", handlers.RefreshToken)
	
	// 检查认证状态
	protected.Get("/check", handlers.CheckAuth)
	
	// 修改密码
	protected.Post("/change-password", handlers.ChangePassword)
}

// setupAdminRoutes 设置管理路由
func setupAdminRoutes(api fiber.Router) {
	admin := api.Group("/admin", middleware.JWTProtected(), middleware.AuditMiddleware())

	// 站点配置与品牌资源
	settingHandler := handlers.NewSettingHandler(services.NewSettingService())
	admin.Put("/settings", settingHandler.UpdateSetting) // 后台更新站点配置

	uploadHandler := handlers.NewUploadHandler()
	admin.Post("/upload", uploadHandler.UploadBranding)   // 上传 logo / favicon
	admin.Delete("/upload", uploadHandler.DeleteBranding) // 删除废弃的品牌资源

	// 创建处理器实例
	siteHandler := handlers.NewSiteHandler(services.NewSiteService())
	categoryHandler := handlers.NewCategoryHandler(services.NewCategoryService())
	searchHandler := handlers.NewSearchHandler(services.NewSiteService())
	statsHandler := handlers.NewStatsHandler(services.NewSiteService(), services.NewCategoryService(), services.NewAuditService())

	// 站点管理
	sites := admin.Group("/sites")
	sites.Get("/", siteHandler.GetAllSites)                    // 获取所有站点
	sites.Post("/", siteHandler.CreateSite)                    // 创建站点
	sites.Get("/stats", siteHandler.GetSiteStats)              // 获取站点统计
	sites.Get("/recent", siteHandler.GetRecentSites)           // 获取最近更新的站点
	sites.Delete("/cache", siteHandler.ClearSearchCache)       // 清理搜索缓存
	sites.Get("/cache/stats", siteHandler.GetSearchCacheStats) // 获取缓存统计
	sites.Post("/reorder", siteHandler.ReorderSites)           // 重新排序站点
	sites.Post("/search", siteHandler.SearchSitesWithFilters)  // 高级搜索
	sites.Get("/category/:categoryId", siteHandler.GetSitesByCategory) // 根据分类获取站点
	
	// 站点批量操作（必须在 /:id 路由之前）
	sites.Post("/batch", siteHandler.BatchCreateSites)         // 批量创建站点
	sites.Delete("/batch", siteHandler.BatchDeleteSites)       // 批量删除站点
	sites.Put("/batch/status", siteHandler.BatchToggleSiteStatus) // 批量切换站点状态
	
	// 单个站点操作（参数路由放在最后）
	sites.Get("/:id", siteHandler.GetSiteByID)                 // 获取单个站点
	sites.Put("/:id", siteHandler.UpdateSite)                  // 更新站点
	sites.Delete("/:id", siteHandler.DeleteSite)               // 删除站点
	sites.Put("/:id/status", siteHandler.ToggleSiteStatus)     // 切换站点状态

	// 分类管理
	categories := admin.Group("/categories")
	categories.Get("/", categoryHandler.GetAllCategories)              // 获取所有分类
	categories.Post("/", categoryHandler.CreateCategory)               // 创建分类
	categories.Get("/default", categoryHandler.GetDefaultCategory)     // 获取默认分类
	categories.Get("/search", categoryHandler.SearchCategories)        // 搜索分类
	categories.Get("/stats", categoryHandler.GetCategoryStats)         // 获取分类统计
	categories.Get("/with-sites", categoryHandler.GetCategoriesWithSites) // 获取包含站点的分类
	categories.Post("/by-ids", categoryHandler.GetCategoriesByIDs)     // 根据ID列表获取分类
	categories.Post("/reorder", categoryHandler.ReorderCategories)     // 重新排序分类
	categories.Post("/validate-name", categoryHandler.ValidateCategoryName) // 验证分类名称
	
	// 分类批量操作（必须在 /:id 路由之前）
	categories.Post("/batch", categoryHandler.BatchCreateCategories)   // 批量创建分类
	categories.Delete("/batch", categoryHandler.BatchDeleteCategories) // 批量删除分类
	
	// 单个分类操作（参数路由放在最后）
	categories.Get("/:id", categoryHandler.GetCategoryByID)            // 获取单个分类
	categories.Put("/:id", categoryHandler.UpdateCategory)             // 更新分类
	categories.Delete("/:id", categoryHandler.DeleteCategory)          // 删除分类
	categories.Put("/:id/order", categoryHandler.UpdateCategoryOrder)  // 更新单个分类排序
	categories.Put("/:id/default", categoryHandler.SetDefaultCategory) // 设置默认分类

	// 搜索管理
	search := admin.Group("/search")
	search.Get("/sessions/stats", searchHandler.GetSearchSessionStats)     // 获取搜索会话统计
	search.Delete("/sessions/cleanup", searchHandler.CleanupExpiredSessions) // 清理过期会话
	search.Get("/sessions/:sessionId/export", searchHandler.ExportSearchSession) // 导出搜索会话
	search.Post("/sessions/:sessionId/import", searchHandler.ImportSearchSession) // 导入搜索会话

	// 统计管理
	admin.Get("/stats", statsHandler.GetSystemStats) // 获取系统统计信息

	// 审计日志管理
	auditHandler := handlers.NewAuditHandler(services.NewAuditService())
	audit := admin.Group("/audit")
	audit.Get("/logs", auditHandler.GetAuditLogs)                          // 获取审计日志列表
	audit.Get("/logs/recent", auditHandler.GetRecentAuditLogs)             // 获取最近的审计日志
	audit.Get("/logs/stats", auditHandler.GetAuditLogStats)                // 获取审计日志统计
	audit.Get("/logs/search", auditHandler.SearchAuditLogs)                // 搜索审计日志
	audit.Get("/logs/resource/:resource", auditHandler.GetAuditLogsByResource) // 根据资源获取日志
	audit.Get("/logs/action/:action", auditHandler.GetAuditLogsByAction)   // 根据操作获取日志
	audit.Get("/logs/ip/:ip", auditHandler.GetAuditLogsByIP)               // 根据IP获取日志
	audit.Get("/logs/date-range", auditHandler.GetAuditLogsByDateRange)    // 根据日期范围获取日志
	audit.Delete("/logs/cleanup", auditHandler.CleanupOldAuditLogs)        // 清理旧日志
	audit.Get("/logs/count", auditHandler.GetAuditLogCount)                // 获取日志总数

	// 数据导出管理
	exportHandler := handlers.NewExportHandler(services.NewImportExportService(), services.NewAuditService())
	export := admin.Group("/export")
	export.Get("/json", exportHandler.ExportDataAsJSON)                    // 导出完整数据为JSON格式
	export.Get("/csv", exportHandler.ExportSitesAsCSV)                     // 导出站点数据为CSV格式
	export.Get("/categories", exportHandler.ExportCategoriesAsJSON)        // 导出分类数据为JSON格式
	export.Get("/stats", exportHandler.GetExportStats)                     // 获取导出统计信息
	export.Get("/template", exportHandler.GetExportTemplate)               // 获取导出模板信息

	// 数据导入管理
	importHandler := handlers.NewImportHandler(services.NewImportExportService(), services.NewAuditService())
	importGroup := admin.Group("/import")
	importGroup.Post("/json", importHandler.ImportFromJSON)                        // 从JSON数据导入
	importGroup.Post("/csv", importHandler.ImportFromCSV)                          // 从CSV数据导入
	importGroup.Post("/file", importHandler.ImportFromFile)                        // 从上传文件导入
	importGroup.Post("/batch", importHandler.BatchImportSites)                     // 批量导入站点
	importGroup.Post("/preview", importHandler.PreviewImportData)                  // 预览导入数据
	importGroup.Post("/preview/file", importHandler.PreviewImportFile)             // 预览上传文件
	importGroup.Post("/validate", importHandler.ValidateImportData)                // 验证导入数据
	importGroup.Post("/validate/integrity", importHandler.ValidateImportIntegrity) // 验证数据完整性
	importGroup.Post("/conflicts", importHandler.DetectImportConflicts)            // 检测导入冲突
	importGroup.Post("/conflicts/resolve", importHandler.ResolveImportConflicts)   // 解决导入冲突
	importGroup.Get("/template", importHandler.GetImportTemplate)                  // 获取导入模板
	importGroup.Get("/stats", importHandler.GetImportStats)                        // 获取导入统计信息

	// 静态文件管理
	staticHandler := handlers.NewStaticHandler()
	staticGroup := admin.Group("/static")
	staticGroup.Get("/stats", staticHandler.GetStaticFileStats)                    // 获取静态文件统计信息
	staticGroup.Get("/files", staticHandler.ListStaticFiles)                       // 列出所有静态文件
	staticGroup.Get("/cache/clear", staticHandler.ClearStaticCache)                // 清理静态文件缓存
	staticGroup.Get("/info/:path", staticHandler.GetFileInfo)                      // 获取特定文件信息

	// 性能监控管理
	performanceHandler := handlers.NewPerformanceHandler()
	performance := admin.Group("/performance")
	performance.Get("/metrics", performanceHandler.GetPerformanceMetrics)         // 获取性能指标
	performance.Get("/memory", performanceHandler.GetMemoryUsage)                 // 获取内存使用情况
	performance.Post("/memory/optimize", performanceHandler.OptimizeMemory)       // 优化内存使用
	performance.Get("/database", performanceHandler.GetDatabaseStats)             // 获取数据库统计信息
	performance.Post("/database/optimize", performanceHandler.OptimizeDatabase)   // 优化数据库
	performance.Get("/cache", performanceHandler.GetCacheStats)                   // 获取缓存统计信息
	performance.Post("/cache/clear", performanceHandler.ClearCache)               // 清理缓存
	performance.Get("/health", performanceHandler.GetHealthStatus)                // 获取系统健康状态
	performance.Get("/report", performanceHandler.GetPerformanceReport)           // 获取性能报告

	// 备份管理
	backup := admin.Group("/backup")
	backup.Get("/config", handlers.GetBackupConfig)                               // 获取备份配置
	backup.Put("/config", handlers.UpdateBackupConfig)                            // 更新备份配置
	backup.Post("/execute", handlers.ExecuteBackupJob)                            // 立即执行备份（异步，返回任务）
	backup.Get("/jobs/:id", handlers.GetBackupJob)                                // 查询备份进度
	backup.Post("/cleanup", handlers.CleanOldBackups)                             // 清理旧备份

	backup.Get("/files", handlers.ListBackupFiles)                                // 备份文件列表
	backup.Delete("/files", handlers.DeleteBackupFile)                            // 删除备份文件
	backup.Post("/restore", handlers.RestoreBackup)                               // 从备份恢复
	backup.Post("/import", handlers.ImportBackup)                                 // 上传备份文件

	backup.Get("/storage", handlers.GetStorageConfig)                             // 对象存储配置
	backup.Put("/storage", handlers.UpdateStorageConfig)                          // 保存对象存储配置
	backup.Post("/storage/test", handlers.TestStorageConnection)                  // 测试对象存储连通性
}

// healthCheck 健康检查处理器
func healthCheck(c *fiber.Ctx) error {
	// 检查数据库连接
	if err := database.HealthCheck(); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "DATABASE_UNAVAILABLE",
				"message": "数据库连接失败",
				"details": err.Error(),
			},
		})
	}

	// 获取数据库统计信息
	stats, err := database.GetDatabaseStats()
	if err != nil {
		log.Printf("获取数据库统计信息失败: %v", err)
		// 即使统计信息获取失败，只要数据库连接正常就返回健康状态
		stats = nil
	}

	response := fiber.Map{
		"success": true,
		"data": fiber.Map{
			"status":      "healthy",
			"timestamp":   time.Now().Format(time.RFC3339),
			"environment": config.AppConfig.Environment,
			"database":    "connected",
			"version":     "1.0.0",
		},
	}

	// 如果统计信息可用，添加到响应中
	if stats != nil {
		response["data"].(fiber.Map)["stats"] = stats
	}

	return c.JSON(response)
}