package handlers

import (
	"fmt"
	"time"

	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/gofiber/fiber/v2"
)

// ExportHandler 导出处理器结构体
type ExportHandler struct {
	exportService services.ImportExportService
	auditService  services.AuditService
}

// NewExportHandler 创建新的导出处理器实例
func NewExportHandler(exportService services.ImportExportService, auditService services.AuditService) *ExportHandler {
	return &ExportHandler{
		exportService: exportService,
		auditService:  auditService,
	}
}

// ExportDataAsJSON 导出完整数据为JSON格式
// @Summary 导出完整数据为JSON格式
// @Description 导出所有站点和分类数据为JSON格式，包含完整的关联信息
// @Tags 导出
// @Security BearerAuth
// @Produce application/json
// @Produce application/octet-stream
// @Success 200 {object} models.ExportData "导出成功"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/export/json [get]
func (h *ExportHandler) ExportDataAsJSON(c *fiber.Ctx) error {
	// 获取完整导出数据
	exportData, err := h.exportService.ExportAllData()
	if err != nil {
		// 记录审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0, 
			fmt.Sprintf("JSON数据导出失败: %v", err), c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"导出数据失败",
				err.Error(),
			),
		})
	}

	// 记录成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0, 
		fmt.Sprintf("成功导出JSON数据，包含 %d 个站点和 %d 个分类", 
			len(exportData.Sites), len(exportData.Categories)), 
		c.IP(), c.Get("User-Agent"))

	// 设置响应头部用于文件下载
	filename := fmt.Sprintf("enterprise_sites_export_%s.json", 
		time.Now().Format("20060102_150405"))
	
	c.Set("Content-Type", "application/json; charset=utf-8")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")

	// 返回导出数据
	return c.JSON(exportData)
}

// ExportSitesAsCSV 导出站点数据为CSV格式
// @Summary 导出站点数据为CSV格式
// @Description 导出所有站点数据为CSV格式，适合在电子表格软件中查看和编辑
// @Tags 导出
// @Security BearerAuth
// @Produce text/csv
// @Produce application/octet-stream
// @Success 200 {string} string "CSV数据"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/export/csv [get]
func (h *ExportHandler) ExportSitesAsCSV(c *fiber.Ctx) error {
	// 导出站点数据为CSV
	csvData, err := h.exportService.ExportSitesToCSV()
	if err != nil {
		// 记录审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0, 
			fmt.Sprintf("CSV数据导出失败: %v", err), c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"导出CSV数据失败",
				err.Error(),
			),
		})
	}

	// 记录成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0, 
		"成功导出站点CSV数据", c.IP(), c.Get("User-Agent"))

	// 设置响应头部用于文件下载
	filename := fmt.Sprintf("enterprise_sites_%s.csv", 
		time.Now().Format("20060102_150405"))
	
	c.Set("Content-Type", "text/csv; charset=utf-8")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")

	// 返回CSV数据
	return c.Send(csvData)
}

// ExportCategoriesAsJSON 导出分类数据为JSON格式
// @Summary 导出分类数据为JSON格式
// @Description 导出所有分类数据为JSON格式
// @Tags 导出
// @Security BearerAuth
// @Produce application/json
// @Produce application/octet-stream
// @Success 200 {string} string "JSON数据"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/export/categories [get]
func (h *ExportHandler) ExportCategoriesAsJSON(c *fiber.Ctx) error {
	// 导出分类数据为JSON
	jsonData, err := h.exportService.ExportCategoriesToJSON()
	if err != nil {
		// 记录审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0, 
			fmt.Sprintf("分类JSON数据导出失败: %v", err), c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"导出分类数据失败",
				err.Error(),
			),
		})
	}

	// 记录成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0, 
		"成功导出分类JSON数据", c.IP(), c.Get("User-Agent"))

	// 设置响应头部用于文件下载
	filename := fmt.Sprintf("enterprise_categories_%s.json", 
		time.Now().Format("20060102_150405"))
	
	c.Set("Content-Type", "application/json; charset=utf-8")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Set("Pragma", "no-cache")
	c.Set("Expires", "0")

	// 返回JSON数据
	return c.Send(jsonData)
}

// GetExportStats 获取导出统计信息
// @Summary 获取导出统计信息
// @Description 获取系统中可导出数据的统计信息
// @Tags 导出
// @Security BearerAuth
// @Produce application/json
// @Success 200 {object} models.APIResponse "统计信息"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/export/stats [get]
func (h *ExportHandler) GetExportStats(c *fiber.Ctx) error {
	// 获取导出统计信息
	stats, err := h.exportService.GetImportStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"获取导出统计信息失败",
				err.Error(),
			),
		})
	}

	// 添加导出相关的额外统计信息
	exportStats := make(map[string]interface{})
	for k, v := range stats {
		exportStats[k] = v
	}
	
	// 添加导出格式支持信息
	exportStats["supported_formats"] = []string{"json", "csv"}
	exportStats["export_timestamp"] = time.Now().Format(time.RFC3339)

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    exportStats,
	})
}

// GetExportTemplate 获取导出模板信息
// @Summary 获取导出模板信息
// @Description 获取导出数据的模板和格式说明
// @Tags 导出
// @Security BearerAuth
// @Produce application/json
// @Success 200 {object} models.APIResponse "模板信息"
// @Failure 401 {object} models.APIResponse "未授权"
// @Router /api/v1/export/template [get]
func (h *ExportHandler) GetExportTemplate(c *fiber.Ctx) error {
	// 获取导入模板（也适用于导出格式说明）
	template := h.exportService.GetImportTemplate()
	
	// 添加导出相关的模板信息
	exportTemplate := make(map[string]interface{})
	for k, v := range template {
		exportTemplate[k] = v
	}
	
	// 添加导出格式说明
	exportTemplate["export_formats"] = map[string]interface{}{
		"json": map[string]interface{}{
			"description": "完整的JSON格式导出，包含所有站点和分类数据",
			"content_type": "application/json",
			"file_extension": ".json",
			"includes": []string{"sites", "categories", "metadata"},
		},
		"csv": map[string]interface{}{
			"description": "站点数据的CSV格式导出，适合电子表格软件",
			"content_type": "text/csv",
			"file_extension": ".csv",
			"includes": []string{"sites"},
			"encoding": "UTF-8",
		},
	}
	
	exportTemplate["usage_notes"] = []string{
		"JSON格式包含完整的数据结构，适合系统间数据迁移",
		"CSV格式仅包含站点数据，适合数据分析和报表",
		"所有导出文件都使用UTF-8编码",
		"导出的数据可以通过导入API重新导入系统",
	}

	return c.JSON(models.APIResponse{
		Success: true,
		Data:    exportTemplate,
	})
}