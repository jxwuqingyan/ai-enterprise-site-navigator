package handlers

import (
	"crypto/rand"
	"encoding/hex"

	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// SearchHandler 搜索处理器
type SearchHandler struct {
	searchStateService services.SearchStateService
	siteService        services.SiteService
	validator          *validator.Validate
}

// NewSearchHandler 创建新的搜索处理器
func NewSearchHandler(siteService services.SiteService) *SearchHandler {
	return &SearchHandler{
		searchStateService: services.GetGlobalSearchStateService(),
		siteService:        siteService,
		validator:          validator.New(),
	}
}

// CreateSearchSession 创建新的搜索会话
func (h *SearchHandler) CreateSearchSession(c *fiber.Ctx) error {
	// 生成随机会话ID
	sessionID := h.generateSessionID()

	// 创建搜索会话
	state := h.searchStateService.CreateSession(sessionID)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success":    true,
		"session_id": sessionID,
		"data":       state,
		"message":    "搜索会话创建成功",
	})
}

// GetSearchSession 获取搜索会话状态
func (h *SearchHandler) GetSearchSession(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	state, exists := h.searchStateService.GetSession(sessionID)
	if !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "搜索会话不存在或已过期",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    state,
	})
}

// UpdateSearchQuery 更新搜索查询
func (h *SearchHandler) UpdateSearchQuery(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	var request struct {
		Query string `json:"query" validate:"max=100"`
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

	if err := h.searchStateService.SetQuery(sessionID, request.Query); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "搜索查询更新成功",
	})
}

// UpdateCategoryFilter 更新分类过滤
func (h *SearchHandler) UpdateCategoryFilter(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	var request struct {
		CategoryID uint `json:"category_id"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.searchStateService.SetCategoryFilter(sessionID, request.CategoryID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "分类过滤更新成功",
	})
}

// UpdateSearchFilters 更新搜索过滤器
func (h *SearchHandler) UpdateSearchFilters(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	var filters models.SearchFilters
	if err := c.BodyParser(&filters); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.validator.Struct(&filters); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "过滤器验证失败: " + err.Error(),
		})
	}

	if err := h.searchStateService.SetFilters(sessionID, &filters); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "搜索过滤器更新成功",
	})
}

// ExecuteSearch 执行搜索并更新会话状态
func (h *SearchHandler) ExecuteSearch(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	// 获取当前会话状态
	state, exists := h.searchStateService.GetSession(sessionID)
	if !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "搜索会话不存在或已过期",
		})
	}

	// 构建搜索查询
	var searchQuery models.SearchQuery
	if state.Filters != nil {
		searchQuery = models.SearchQuery{
			Query:      state.Filters.Query,
			CategoryID: state.CategoryID,
			Limit:      state.Filters.Limit,
			Offset:     state.Filters.Offset,
			OnlyActive: state.Filters.IsActive != nil && *state.Filters.IsActive,
		}
	} else {
		searchQuery = models.SearchQuery{
			Query:      state.Query,
			CategoryID: state.CategoryID,
			Limit:      20,
			Offset:     0,
			OnlyActive: true,
		}
	}

	// 执行搜索
	sites, meta, err := h.siteService.SearchSites(&searchQuery)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "搜索执行失败: " + err.Error(),
		})
	}

	// 更新会话状态
	if err := h.searchStateService.SetResults(sessionID, sites, meta); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "更新搜索结果失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
		"meta":    meta,
		"message": "搜索执行成功",
	})
}

// ExecuteAdvancedSearch 执行高级搜索
func (h *SearchHandler) ExecuteAdvancedSearch(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	// 获取当前会话状态
	state, exists := h.searchStateService.GetSession(sessionID)
	if !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "搜索会话不存在或已过期",
		})
	}

	// 确保有过滤器设置
	if state.Filters == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请先设置搜索过滤器",
		})
	}

	// 执行高级搜索
	sites, meta, err := h.siteService.SearchSitesWithFilters(state.Filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "高级搜索执行失败: " + err.Error(),
		})
	}

	// 更新会话状态
	if err := h.searchStateService.SetResults(sessionID, sites, meta); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "更新搜索结果失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
		"meta":    meta,
		"message": "高级搜索执行成功",
	})
}

// GetSearchResults 获取当前搜索结果
func (h *SearchHandler) GetSearchResults(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	sites, meta, err := h.searchStateService.GetCurrentResults(sessionID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    sites,
		"meta":    meta,
	})
}

// DeleteSearchSession 删除搜索会话
func (h *SearchHandler) DeleteSearchSession(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	if err := h.searchStateService.DeleteSession(sessionID); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "搜索会话删除成功",
	})
}

// GetSearchSessionStats 获取搜索会话统计信息
func (h *SearchHandler) GetSearchSessionStats(c *fiber.Ctx) error {
	stats := h.searchStateService.GetSessionStats()

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// CleanupExpiredSessions 清理过期会话
func (h *SearchHandler) CleanupExpiredSessions(c *fiber.Ctx) error {
	cleanedCount := h.searchStateService.CleanupExpiredSessions()

	return c.JSON(fiber.Map{
		"success": true,
		"message": "过期会话清理完成",
		"data": fiber.Map{
			"cleaned_sessions": cleanedCount,
		},
	})
}

// ExportSearchSession 导出搜索会话状态
func (h *SearchHandler) ExportSearchSession(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	// 获取会话状态并手动序列化
	state, exists := h.searchStateService.GetSession(sessionID)
	if !exists {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   "搜索会话不存在或已过期",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    state,
	})
}

// ImportSearchSession 导入搜索会话状态
func (h *SearchHandler) ImportSearchSession(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "会话ID不能为空",
		})
	}

	var state services.SearchState
	if err := c.BodyParser(&state); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 更新会话状态
	if err := h.searchStateService.UpdateSession(sessionID, &state); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "搜索会话导入成功",
	})
}

// generateSessionID 生成随机会话ID
func (h *SearchHandler) generateSessionID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}