package handlers

import (
	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/gofiber/fiber/v2"
)

// StatsHandler 统计处理器
type StatsHandler struct {
	siteService     services.SiteService
	categoryService services.CategoryService
	auditService    services.AuditService
}

// NewStatsHandler 创建统计处理器实例
func NewStatsHandler(
	siteService services.SiteService,
	categoryService services.CategoryService,
	auditService services.AuditService,
) *StatsHandler {
	return &StatsHandler{
		siteService:     siteService,
		categoryService: categoryService,
		auditService:    auditService,
	}
}

// GetSystemStats 获取系统统计信息
// @Summary 获取系统统计信息
// @Description 获取系统的整体统计数据，包括站点、分类、审计日志等
// @Tags 统计
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse{data=map[string]interface{}}
// @Failure 500 {object} models.APIResponse
// @Router /api/v1/admin/stats [get]
// @Security BearerAuth
func (h *StatsHandler) GetSystemStats(c *fiber.Ctx) error {
	// 获取站点统计
	totalSites, err := h.siteService.GetSiteCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "STATS_ERROR",
				Message: "获取站点统计失败",
			},
		})
	}

	activeSites, err := h.siteService.GetActiveSiteCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "STATS_ERROR",
				Message: "获取激活站点统计失败",
			},
		})
	}

	// 获取分类统计
	totalCategories, err := h.categoryService.GetCategoryCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    "STATS_ERROR",
				Message: "获取分类统计失败",
			},
		})
	}

	// 获取审计日志统计
	auditStats, err := h.auditService.GetAuditLogStats()
	if err != nil {
		// 审计日志统计失败不影响整体返回
		auditStats = make(map[string]interface{})
	}

	// 获取数据库统计
	dbStats, err := database.GetDatabaseStats()
	if err != nil {
		// 数据库统计失败不影响整体返回
		dbStats = &models.StatsResponse{}
	}

	// 构建响应数据
	stats := map[string]interface{}{
		"sites": map[string]interface{}{
			"total":    totalSites,
			"active":   activeSites,
			"inactive": totalSites - activeSites,
		},
		"categories": map[string]interface{}{
			"total": totalCategories,
		},
		"audit": auditStats,
		"database": map[string]interface{}{
			"total_sites":      dbStats.TotalSites,
			"active_sites":     dbStats.ActiveSites,
			"total_categories": dbStats.TotalCategories,
		},
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    stats,
	})
}
