package handlers

import (
	"strconv"
	"time"

	"enterprise-site-navigator/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// AuditHandler 审计日志处理器
type AuditHandler struct {
	auditService services.AuditService
	validator    *validator.Validate
}

// NewAuditHandler 创建新的审计日志处理器
func NewAuditHandler(auditService services.AuditService) *AuditHandler {
	return &AuditHandler{
		auditService: auditService,
		validator:    validator.New(),
	}
}

// GetAuditLogs 获取审计日志列表
func (h *AuditHandler) GetAuditLogs(c *fiber.Ctx) error {
	// 解析分页参数
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	logs, meta, err := h.auditService.GetAuditLogs(limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
		"meta":    meta,
	})
}

// GetAuditLogsByResource 根据资源类型获取审计日志
func (h *AuditHandler) GetAuditLogsByResource(c *fiber.Ctx) error {
	resource := c.Params("resource")
	if resource == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "资源类型不能为空",
		})
	}

	// 解析资源ID（可选）
	var resourceID uint
	if idStr := c.Query("resource_id"); idStr != "" {
		if id, err := strconv.ParseUint(idStr, 10, 32); err == nil {
			resourceID = uint(id)
		}
	}

	// 解析分页参数
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	logs, err := h.auditService.GetAuditLogsByResource(resource, resourceID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取资源审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
	})
}

// GetAuditLogsByAction 根据操作类型获取审计日志
func (h *AuditHandler) GetAuditLogsByAction(c *fiber.Ctx) error {
	action := c.Params("action")
	if action == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "操作类型不能为空",
		})
	}

	// 解析分页参数
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	logs, err := h.auditService.GetAuditLogsByAction(action, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取操作审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
	})
}

// GetRecentAuditLogs 获取最近的审计日志
func (h *AuditHandler) GetRecentAuditLogs(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	logs, err := h.auditService.GetRecentAuditLogs(limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取最近审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
	})
}

// GetAuditLogStats 获取审计日志统计信息
func (h *AuditHandler) GetAuditLogStats(c *fiber.Ctx) error {
	stats, err := h.auditService.GetAuditLogStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取审计日志统计失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// SearchAuditLogs 搜索审计日志
func (h *AuditHandler) SearchAuditLogs(c *fiber.Ctx) error {
	// 解析搜索参数
	searchTerm := c.Query("query", "")
	action := c.Query("action", "")
	resource := c.Query("resource", "")

	// 解析日期范围
	var startDate, endDate *time.Time
	if startStr := c.Query("start_date"); startStr != "" {
		if parsed, err := time.Parse("2006-01-02", startStr); err == nil {
			startDate = &parsed
		}
	}
	if endStr := c.Query("end_date"); endStr != "" {
		if parsed, err := time.Parse("2006-01-02", endStr); err == nil {
			// 设置为当天的23:59:59
			endTime := parsed.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endDate = &endTime
		}
	}

	// 解析分页参数
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	logs, meta, err := h.auditService.SearchAuditLogs(searchTerm, action, resource, startDate, endDate, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "搜索审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
		"meta":    meta,
	})
}

// GetAuditLogsByDateRange 根据日期范围获取审计日志
func (h *AuditHandler) GetAuditLogsByDateRange(c *fiber.Ctx) error {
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

	// 解析分页参数
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	logs, err := h.auditService.GetAuditLogsByDateRange(startDate, endDate, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取日期范围审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
	})
}

// CleanupOldAuditLogs 清理旧的审计日志
func (h *AuditHandler) CleanupOldAuditLogs(c *fiber.Ctx) error {
	// 默认清理30天前的日志
	daysStr := c.Query("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的天数参数",
		})
	}

	olderThan := time.Now().AddDate(0, 0, -days)
	deletedCount, err := h.auditService.CleanupOldLogs(olderThan)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "清理旧审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "清理旧审计日志成功",
		"data": fiber.Map{
			"deleted_count": deletedCount,
			"older_than":    olderThan.Format("2006-01-02 15:04:05"),
		},
	})
}

// GetAuditLogsByIP 根据IP地址获取审计日志
func (h *AuditHandler) GetAuditLogsByIP(c *fiber.Ctx) error {
	ip := c.Params("ip")
	if ip == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "IP地址不能为空",
		})
	}

	// 解析分页参数
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	logs, err := h.auditService.GetAuditLogsByIP(ip, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取IP审计日志失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    logs,
	})
}

// GetAuditLogCount 获取审计日志总数
func (h *AuditHandler) GetAuditLogCount(c *fiber.Ctx) error {
	count, err := h.auditService.GetAuditLogCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取审计日志总数失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"total_count": count,
		},
	})
}