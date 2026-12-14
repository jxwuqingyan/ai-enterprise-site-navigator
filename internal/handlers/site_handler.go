package handlers

import (
	"fmt"
	"strconv"
	"time"

	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// SiteHandler 站点处理器
type SiteHandler struct {
	siteService        services.SiteService
	searchStateService services.SearchStateService
	validator          *validator.Validate
}

// NewSiteHandler 创建新的站点处理器
func NewSiteHandler(siteService services.SiteService) *SiteHandler {
	return &SiteHandler{
		siteService:        siteService,
		searchStateService: services.GetGlobalSearchStateService(),
		validator:          validator.New(),
	}
}

// GetAllSites 获取所有站点
func (h *SiteHandler) GetAllSites(c *fiber.Ctx) error {
	sites, err := h.siteService.GetAllSites()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取站点列表失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
	})
}

// GetSiteByID 根据ID获取站点
func (h *SiteHandler) GetSiteByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的站点ID",
		})
	}

	site, err := h.siteService.GetSiteByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    site,
	})
}

// CreateSite 创建新站点
func (h *SiteHandler) CreateSite(c *fiber.Ctx) error {
	var siteRequest struct {
		Name        string `json:"name" validate:"required,min=1,max=100"`
		URL         string `json:"url" validate:"required,url"`
		Description string `json:"description" validate:"max=500"`
		CategoryID  uint   `json:"category_id" validate:"required,min=1"`
		IconURL     string `json:"icon_url" validate:"max=500"`
	}
	
	if err := c.BodyParser(&siteRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证数据
	if err := h.validator.Struct(&siteRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	// 创建站点对象
	site := models.Site{
		Name:        siteRequest.Name,
		URL:         siteRequest.URL,
		Description: siteRequest.Description,
		CategoryID:  siteRequest.CategoryID,
		IsActive:    true,
	}

	if err := h.siteService.CreateSite(&site); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    site,
		"message": "站点创建成功",
	})
}

// UpdateSite 更新站点
func (h *SiteHandler) UpdateSite(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的站点ID",
		})
	}

	var siteRequest struct {
		Name        string `json:"name" validate:"required,min=1,max=100"`
		URL         string `json:"url" validate:"required,url"`
		Description string `json:"description" validate:"max=500"`
		CategoryID  uint   `json:"category_id" validate:"required,min=1"`
		IconURL     string `json:"icon_url" validate:"max=500"`
		IsActive    *bool  `json:"is_active,omitempty"`
	}

	if err := c.BodyParser(&siteRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证数据
	if err := h.validator.Struct(&siteRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	// 创建站点对象
	site := models.Site{
		Name:        siteRequest.Name,
		URL:         siteRequest.URL,
		Description: siteRequest.Description,
		CategoryID:  siteRequest.CategoryID,
		IconURL:     siteRequest.IconURL,
	}
	
	if siteRequest.IsActive != nil {
		site.IsActive = *siteRequest.IsActive
	} else if existing, err := h.siteService.GetSiteByID(uint(id)); err == nil {
		// Save 是整体覆盖，未显式传入启用状态时必须沿用原值，否则站点会被误停用
		site.IsActive = existing.IsActive
	}

	if err := h.siteService.UpdateSite(uint(id), &site); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    site,
		"message": "站点更新成功",
	})
}

// DeleteSite 删除站点
func (h *SiteHandler) DeleteSite(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的站点ID",
		})
	}

	if err := h.siteService.DeleteSite(uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "站点删除成功",
	})
}

// SearchSites 搜索站点
func (h *SiteHandler) SearchSites(c *fiber.Ctx) error {
	var query models.SearchQuery
	
	// 从查询参数解析搜索条件
	query.Query = c.Query("query", "")
	query.OnlyActive = c.QueryBool("only_active", false)
	
	if categoryID := c.Query("category_id"); categoryID != "" {
		if id, err := strconv.ParseUint(categoryID, 10, 32); err == nil {
			query.CategoryID = uint(id)
		}
	}
	
	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			query.Limit = l
		}
	}
	
	if offset := c.Query("offset"); offset != "" {
		if o, err := strconv.Atoi(offset); err == nil {
			query.Offset = o
		}
	}

	sites, meta, err := h.siteService.SearchSites(&query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "搜索站点失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
		"meta":    meta,
	})
}

// SearchSitesWithFilters 使用高级过滤器搜索站点
func (h *SiteHandler) SearchSitesWithFilters(c *fiber.Ctx) error {
	var filters models.SearchFilters
	if err := c.BodyParser(&filters); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证过滤器数据
	if err := h.validator.Struct(&filters); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "过滤器验证失败: " + err.Error(),
		})
	}

	sites, meta, err := h.siteService.SearchSitesWithFilters(&filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "搜索站点失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
		"meta":    meta,
	})
}

// GetSitesByCategory 根据分类获取站点
func (h *SiteHandler) GetSitesByCategory(c *fiber.Ctx) error {
	categoryID, err := strconv.ParseUint(c.Params("categoryId"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	sites, err := h.siteService.GetSitesByCategory(uint(categoryID))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
	})
}

// GetSitesByMultipleCategories 根据多个分类获取站点
func (h *SiteHandler) GetSitesByMultipleCategories(c *fiber.Ctx) error {
	var request struct {
		CategoryIDs []uint `json:"category_ids" validate:"required,min=1"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	sites, err := h.siteService.GetSitesByMultipleCategories(request.CategoryIDs)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
	})
}

// ReorderSites 重新排序站点
func (h *SiteHandler) ReorderSites(c *fiber.Ctx) error {
	var request models.ReorderSitesRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证请求数据
	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	if err := h.siteService.ReorderSites(request.Orders); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "站点排序更新成功",
	})
}

// ToggleSiteStatus 切换站点状态
func (h *SiteHandler) ToggleSiteStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的站点ID",
		})
	}

	var request struct {
		IsActive bool `json:"is_active"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.siteService.ToggleSiteStatus(uint(id), request.IsActive); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	status := "激活"
	if !request.IsActive {
		status = "停用"
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "站点已" + status,
	})
}

// GetActiveSites 获取所有激活的站点
func (h *SiteHandler) GetActiveSites(c *fiber.Ctx) error {
	sites, err := h.siteService.GetActiveSites()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取激活站点失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
	})
}

// GetSiteStats 获取站点统计信息
func (h *SiteHandler) GetSiteStats(c *fiber.Ctx) error {
	totalCount, err := h.siteService.GetSiteCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取站点统计失败: " + err.Error(),
		})
	}

	activeSites, err := h.siteService.GetActiveSites()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取激活站点失败: " + err.Error(),
		})
	}

	inactiveSites, err := h.siteService.GetInactiveSites()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取未激活站点失败: " + err.Error(),
		})
	}

	stats := fiber.Map{
		"total_sites":    totalCount,
		"active_sites":   len(activeSites),
		"inactive_sites": len(inactiveSites),
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// GetRecentSites 获取最近更新的站点
func (h *SiteHandler) GetRecentSites(c *fiber.Ctx) error {
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	sites, err := h.siteService.GetRecentlyUpdatedSites(limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取最近更新站点失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
	})
}

// GetSitesByDateRange 根据日期范围获取站点
func (h *SiteHandler) GetSitesByDateRange(c *fiber.Ctx) error {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请提供开始日期和结束日期",
		})
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "开始日期格式错误，请使用 YYYY-MM-DD 格式",
		})
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "结束日期格式错误，请使用 YYYY-MM-DD 格式",
		})
	}

	// 将结束日期设置为当天的23:59:59
	endDate = endDate.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	sites, err := h.siteService.GetSitesByDateRange(startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取日期范围站点失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
	})
}

// ClearSearchCache 清理搜索缓存
func (h *SiteHandler) ClearSearchCache(c *fiber.Ctx) error {
	h.siteService.ClearSearchCache()

	return c.JSON(fiber.Map{
		"success": true,
		"message": "搜索缓存已清理",
	})
}

// GetSearchCacheStats 获取搜索缓存统计信息
func (h *SiteHandler) GetSearchCacheStats(c *fiber.Ctx) error {
	stats := h.siteService.GetSearchCacheStats()

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// BatchDeleteSites 批量删除站点
func (h *SiteHandler) BatchDeleteSites(c *fiber.Ctx) error {
	var request models.BatchDeleteRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证请求数据
	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	if len(request.IDs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "站点ID列表不能为空",
		})
	}

	// 调用服务层进行批量删除
	if err := h.siteService.DeleteSitesInBatch(request.IDs); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "批量删除失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "批量删除站点成功",
		"data": fiber.Map{
			"deleted_count": len(request.IDs),
		},
	})
}

// BatchToggleSiteStatus 批量切换站点状态
func (h *SiteHandler) BatchToggleSiteStatus(c *fiber.Ctx) error {
	var request models.BatchToggleStatusRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证请求数据
	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	// 批量更新站点状态
	successCount := 0
	var errors []string

	for _, id := range request.IDs {
		if err := h.siteService.ToggleSiteStatus(id, request.IsActive); err != nil {
			errors = append(errors, fmt.Sprintf("站点ID %d: %s", id, err.Error()))
		} else {
			successCount++
		}
	}

	status := "激活"
	if !request.IsActive {
		status = "停用"
	}

	result := models.BatchOperationResult{
		TotalItems:   len(request.IDs),
		SuccessItems: successCount,
		FailedItems:  len(request.IDs) - successCount,
		Errors:       errors,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": fmt.Sprintf("批量%s站点操作完成", status),
		"data":    result,
	})
}

// BatchCreateSites 批量创建站点
func (h *SiteHandler) BatchCreateSites(c *fiber.Ctx) error {
	var sites []models.Site
	if err := c.BodyParser(&sites); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证每个站点数据
	for i, site := range sites {
		if err := h.validator.Struct(&site); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   fmt.Sprintf("站点 %d 数据验证失败: %s", i+1, err.Error()),
			})
		}
	}

	if err := h.siteService.CreateSitesInBatch(sites); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "批量创建站点成功",
		"data": fiber.Map{
			"created_count": len(sites),
		},
	})
}