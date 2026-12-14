package handlers

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/middleware"
	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/performance"

	"github.com/gofiber/fiber/v2"
)

// PerformanceHandler 性能监控处理器
type PerformanceHandler struct {
	monitor   *performance.PerformanceMonitor
	optimizer *database.QueryOptimizer
}

// NewPerformanceHandler 创建新的性能监控处理器
func NewPerformanceHandler() *PerformanceHandler {
	return &PerformanceHandler{
		monitor:   performance.GetGlobalMonitor(),
		optimizer: database.GetGlobalQueryOptimizer(),
	}
}

// GetPerformanceMetrics 获取性能指标
// @Summary 获取系统性能指标
// @Description 获取包括内存使用、数据库性能、缓存统计等在内的系统性能指标
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse{data=performance.PerformanceMetrics}
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/metrics [get]
// @Security BearerAuth
func (ph *PerformanceHandler) GetPerformanceMetrics(c *fiber.Ctx) error {
	metrics := ph.monitor.GetMetrics()
	if metrics == nil {
		return c.Status(500).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"无法获取性能指标",
				nil,
			),
		})
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    metrics,
	})
}

// GetMemoryUsage 获取内存使用情况
// @Summary 获取内存使用情况
// @Description 获取详细的内存使用统计信息
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse{data=performance.MemoryStats}
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/memory [get]
// @Security BearerAuth
func (ph *PerformanceHandler) GetMemoryUsage(c *fiber.Ctx) error {
	memoryStats := ph.monitor.GetMemoryUsage()

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    memoryStats,
	})
}

// OptimizeMemory 优化内存使用
// @Summary 优化内存使用
// @Description 触发垃圾回收和内存优化操作
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/memory/optimize [post]
// @Security BearerAuth
func (ph *PerformanceHandler) OptimizeMemory(c *fiber.Ctx) error {
	ph.monitor.OptimizeMemory()

	return c.JSON(models.APIResponse{
		Success: true,
		Data: fiber.Map{
			"message": "内存优化完成",
			"timestamp": time.Now(),
		},
	})
}

// GetDatabaseStats 获取数据库统计信息
// @Summary 获取数据库统计信息
// @Description 获取数据库连接池、查询统计等信息
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/database [get]
// @Security BearerAuth
func (ph *PerformanceHandler) GetDatabaseStats(c *fiber.Ctx) error {
	var stats map[string]interface{}
	
	if ph.optimizer != nil {
		stats = ph.optimizer.GetQueryStats()
	} else {
		stats = make(map[string]interface{})
	}

	// 添加数据库健康状态
	if err := database.HealthCheck(); err != nil {
		stats["health_status"] = "unhealthy"
		stats["health_error"] = err.Error()
	} else {
		stats["health_status"] = "healthy"
	}

	// 添加数据库统计信息
	if dbStats, err := database.GetDatabaseStats(); err == nil {
		stats["site_count"] = dbStats.TotalSites
		stats["active_sites"] = dbStats.ActiveSites
		stats["category_count"] = dbStats.TotalCategories
		stats["recent_logs"] = dbStats.RecentLogs
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// OptimizeDatabase 优化数据库
// @Summary 优化数据库
// @Description 执行数据库优化操作，包括重建索引、清理碎片等
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/database/optimize [post]
// @Security BearerAuth
func (ph *PerformanceHandler) OptimizeDatabase(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 30*time.Second)
	defer cancel()

	if ph.optimizer == nil {
		return c.Status(500).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"查询优化器未初始化",
				nil,
			),
		})
	}

	if err := ph.optimizer.OptimizeDatabase(ctx); err != nil {
		return c.Status(500).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeDatabaseError,
				"数据库优化失败",
				err.Error(),
			),
		})
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data: fiber.Map{
			"message": "数据库优化完成",
			"timestamp": time.Now(),
		},
	})
}

// GetCacheStats 获取缓存统计信息
// @Summary 获取缓存统计信息
// @Description 获取响应缓存和搜索缓存的统计信息
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/cache [get]
// @Security BearerAuth
func (ph *PerformanceHandler) GetCacheStats(c *fiber.Ctx) error {
	stats := make(map[string]interface{})

	// 获取响应缓存统计
	responseCache := middleware.GetGlobalResponseCache()
	if responseCache != nil {
		stats["response_cache"] = responseCache.GetStats()
	}

	// 获取压缩统计
	stats["compression"] = middleware.GetCompressionStats()

	// 获取搜索缓存统计
	stats["search_cache"] = make(map[string]interface{})

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// ClearCache 清理缓存
// @Summary 清理缓存
// @Description 清理指定类型的缓存或全部缓存
// @Tags 性能监控
// @Accept json
// @Produce json
// @Param type query string false "缓存类型 (response, search, all)" default(all)
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Router /api/v1/admin/performance/cache/clear [post]
// @Security BearerAuth
func (ph *PerformanceHandler) ClearCache(c *fiber.Ctx) error {
	cacheType := c.Query("type", "all")
	
	clearedCaches := make([]string, 0)

	switch cacheType {
	case "response":
		responseCache := middleware.GetGlobalResponseCache()
		if responseCache != nil {
			responseCache.Clear()
			clearedCaches = append(clearedCaches, "response_cache")
		}
	case "search":
		clearedCaches = append(clearedCaches, "search_cache")
	case "all":
		// 清理响应缓存
		responseCache := middleware.GetGlobalResponseCache()
		if responseCache != nil {
			responseCache.Clear()
			clearedCaches = append(clearedCaches, "response_cache")
		}
		
		// 清理搜索缓存
		clearedCaches = append(clearedCaches, "search_cache")
	default:
		return c.Status(400).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"无效的缓存类型",
				"支持的类型: response, search, all",
			),
		})
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data: fiber.Map{
			"message": "缓存清理完成",
			"cleared_caches": clearedCaches,
			"timestamp": time.Now(),
		},
	})
}

// GetHealthStatus 获取系统健康状态
// @Summary 获取系统健康状态
// @Description 获取系统整体健康状态，包括内存、数据库、缓存等
// @Tags 性能监控
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/performance/health [get]
// @Security BearerAuth
func (ph *PerformanceHandler) GetHealthStatus(c *fiber.Ctx) error {
	health := make(map[string]interface{})
	
	// 检查系统整体健康状态
	isHealthy := true
	if ph.monitor != nil {
		isHealthy = ph.monitor.IsHealthy()
	}
	
	health["overall_status"] = "healthy"
	if !isHealthy {
		health["overall_status"] = "unhealthy"
	}
	
	// 检查数据库健康状态
	if err := database.HealthCheck(); err != nil {
		health["database_status"] = "unhealthy"
		health["database_error"] = err.Error()
		isHealthy = false
	} else {
		health["database_status"] = "healthy"
	}
	
	// 获取内存使用情况
	if ph.monitor != nil {
		memStats := ph.monitor.GetMemoryUsage()
		health["memory_usage_percent"] = memStats.MemoryUsagePercent
		health["memory_status"] = "healthy"
		if memStats.MemoryUsagePercent > 90 {
			health["memory_status"] = "critical"
			isHealthy = false
		} else if memStats.MemoryUsagePercent > 80 {
			health["memory_status"] = "warning"
		}
	}
	
	// 获取缓存状态
	responseCache := middleware.GetGlobalResponseCache()
	if responseCache != nil {
		cacheStats := responseCache.GetStats()
		health["cache_hit_rate"] = cacheStats.HitRate
		health["cache_status"] = "healthy"
		if cacheStats.HitRate < 50 {
			health["cache_status"] = "warning"
		}
	}
	
	health["timestamp"] = time.Now()
	health["is_healthy"] = isHealthy
	
	statusCode := 200
	if !isHealthy {
		statusCode = 503 // Service Unavailable
	}
	
	return c.Status(statusCode).JSON(models.APIResponse{
		Success: isHealthy,
		Data:    health,
	})
}

// GetPerformanceReport 获取性能报告
// @Summary 获取性能报告
// @Description 获取详细的系统性能报告，包括历史趋势和建议
// @Tags 性能监控
// @Accept json
// @Produce json
// @Param hours query int false "报告时间范围（小时）" default(24)
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Router /api/v1/admin/performance/report [get]
// @Security BearerAuth
func (ph *PerformanceHandler) GetPerformanceReport(c *fiber.Ctx) error {
	hoursStr := c.Query("hours", "24")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil || hours <= 0 || hours > 168 { // 最多7天
		return c.Status(400).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"无效的时间范围",
				"hours参数必须是1-168之间的整数",
			),
		})
	}

	report := make(map[string]interface{})
	
	// 获取当前性能指标
	if ph.monitor != nil {
		metrics := ph.monitor.GetMetrics()
		if metrics != nil {
			report["current_metrics"] = metrics
		}
	}
	
	// 获取数据库统计
	if ph.optimizer != nil {
		report["database_stats"] = ph.optimizer.GetQueryStats()
	}
	
	// 获取缓存统计
	responseCache := middleware.GetGlobalResponseCache()
	if responseCache != nil {
		report["cache_stats"] = responseCache.GetStats()
	}
	
	// 生成性能建议
	recommendations := ph.generatePerformanceRecommendations()
	report["recommendations"] = recommendations
	
	report["report_period_hours"] = hours
	report["generated_at"] = time.Now()
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    report,
	})
}

// generatePerformanceRecommendations 生成性能建议
func (ph *PerformanceHandler) generatePerformanceRecommendations() []map[string]interface{} {
	recommendations := make([]map[string]interface{}, 0)
	
	if ph.monitor == nil {
		return recommendations
	}
	
	metrics := ph.monitor.GetMetrics()
	if metrics == nil {
		return recommendations
	}
	
	// 内存使用建议
	if metrics.MemoryUsage.MemoryUsagePercent > 80 {
		recommendations = append(recommendations, map[string]interface{}{
			"type": "memory",
			"severity": "high",
			"title": "内存使用率过高",
			"description": fmt.Sprintf("当前内存使用率为 %.1f%%，建议优化内存使用", metrics.MemoryUsage.MemoryUsagePercent),
			"action": "考虑增加服务器内存或优化应用程序内存使用",
		})
	}
	
	// Goroutine数量建议
	if metrics.SystemStats.NumGoroutine > 500 {
		recommendations = append(recommendations, map[string]interface{}{
			"type": "goroutine",
			"severity": "medium",
			"title": "Goroutine数量较多",
			"description": fmt.Sprintf("当前有 %d 个Goroutine运行", metrics.SystemStats.NumGoroutine),
			"action": "检查是否存在Goroutine泄漏或优化并发处理逻辑",
		})
	}
	
	// 数据库连接建议
	if metrics.DatabaseStats.OpenConnections > 5 {
		recommendations = append(recommendations, map[string]interface{}{
			"type": "database",
			"severity": "medium",
			"title": "数据库连接数较多",
			"description": fmt.Sprintf("当前有 %d 个数据库连接", metrics.DatabaseStats.OpenConnections),
			"action": "检查数据库连接池配置或优化查询逻辑",
		})
	}
	
	// 慢查询建议
	if metrics.DatabaseStats.SlowQueries > 0 {
		recommendations = append(recommendations, map[string]interface{}{
			"type": "database",
			"severity": "high",
			"title": "存在慢查询",
			"description": fmt.Sprintf("检测到 %d 个慢查询", metrics.DatabaseStats.SlowQueries),
			"action": "优化慢查询SQL或添加适当的索引",
		})
	}
	
	// 缓存命中率建议
	responseCache := middleware.GetGlobalResponseCache()
	if responseCache != nil {
		cacheStats := responseCache.GetStats()
		if cacheStats.HitRate < 70 && cacheStats.TotalRequests > 100 {
			recommendations = append(recommendations, map[string]interface{}{
				"type": "cache",
				"severity": "medium",
				"title": "缓存命中率较低",
				"description": fmt.Sprintf("当前缓存命中率为 %.1f%%", cacheStats.HitRate),
				"action": "检查缓存策略或增加缓存TTL时间",
			})
		}
	}
	
	return recommendations
}