package handlers

import (
	"fmt"
	"io"
	"mime/multipart"
	"strings"

	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// ImportHandler 数据导入处理器结构体
type ImportHandler struct {
	importService services.ImportExportService
	auditService  services.AuditService
	validator     *validator.Validate
}

// NewImportHandler 创建新的导入处理器实例
func NewImportHandler(importService services.ImportExportService, auditService services.AuditService) *ImportHandler {
	return &ImportHandler{
		importService: importService,
		auditService:  auditService,
		validator:     validator.New(),
	}
}

// ImportFromJSON 从JSON数据导入站点和分类
// @Summary 从JSON数据导入站点和分类
// @Description 支持导入完整的导出数据或站点数据数组，可选择是否覆盖现有数据
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param overwrite_existing query bool false "是否覆盖现有数据"
// @Param data body object true "JSON导入数据"
// @Success 200 {object} models.APIResponse "导入成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/json [post]
func (h *ImportHandler) ImportFromJSON(c *fiber.Ctx) error {
	// 获取覆盖选项
	overwriteExisting := c.QueryBool("overwrite_existing", false)
	
	// 获取请求体数据
	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求体不能为空",
				nil,
			),
		})
	}
	
	// 记录导入开始的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("开始JSON数据导入，覆盖模式: %v，数据大小: %d 字节", overwriteExisting, len(body)),
		c.IP(), c.Get("User-Agent"))
	
	// 执行导入
	result, err := h.importService.ImportFromJSON(body, overwriteExisting)
	if err != nil {
		// 记录导入失败的审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
			fmt.Sprintf("JSON数据导入失败: %v", err), c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeValidation,
				"JSON数据导入失败",
				err.Error(),
			),
		})
	}
	
	// 记录导入成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("JSON数据导入成功，导入站点: %d，跳过站点: %d，创建分类: %d",
			result.ImportedSites, result.SkippedSites, result.CreatedCategories),
		c.IP(), c.Get("User-Agent"))
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// ImportFromCSV 从CSV数据导入站点
// @Summary 从CSV数据导入站点
// @Description 从CSV格式数据导入站点信息，自动创建不存在的分类
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param overwrite_existing query bool false "是否覆盖现有数据"
// @Param data body object true "CSV导入数据"
// @Success 200 {object} models.APIResponse "导入成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/csv [post]
func (h *ImportHandler) ImportFromCSV(c *fiber.Ctx) error {
	// 获取覆盖选项
	overwriteExisting := c.QueryBool("overwrite_existing", false)
	
	// 获取请求体数据
	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求体不能为空",
				nil,
			),
		})
	}
	
	// 记录导入开始的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("开始CSV数据导入，覆盖模式: %v，数据大小: %d 字节", overwriteExisting, len(body)),
		c.IP(), c.Get("User-Agent"))
	
	// 执行导入
	result, err := h.importService.ImportSitesFromCSV(body, overwriteExisting)
	if err != nil {
		// 记录导入失败的审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
			fmt.Sprintf("CSV数据导入失败: %v", err), c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeValidation,
				"CSV数据导入失败",
				err.Error(),
			),
		})
	}
	
	// 记录导入成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("CSV数据导入成功，导入站点: %d，跳过站点: %d，创建分类: %d",
			result.ImportedSites, result.SkippedSites, result.CreatedCategories),
		c.IP(), c.Get("User-Agent"))
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// ImportFromFile 从上传的文件导入数据
// @Summary 从上传的文件导入数据
// @Description 支持上传JSON或CSV文件进行数据导入，自动检测文件格式
// @Tags 导入
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce application/json
// @Param file formData file true "导入文件（JSON或CSV格式）"
// @Param overwrite_existing formData bool false "是否覆盖现有数据"
// @Success 200 {object} models.APIResponse "导入成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/file [post]
func (h *ImportHandler) ImportFromFile(c *fiber.Ctx) error {
	// 获取覆盖选项
	overwriteExisting := c.FormValue("overwrite_existing") == "true"
	
	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"未找到上传文件",
				err.Error(),
			),
		})
	}
	
	// 检查文件大小（限制为10MB）
	const maxFileSize = 10 * 1024 * 1024 // 10MB
	if file.Size > maxFileSize {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"文件大小超过限制",
				fmt.Sprintf("文件大小 %d 字节，最大允许 %d 字节", file.Size, maxFileSize),
			),
		})
	}
	
	// 打开文件
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"无法打开上传文件",
				err.Error(),
			),
		})
	}
	defer src.Close()
	
	// 读取文件内容
	fileData, err := io.ReadAll(src)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"读取文件内容失败",
				err.Error(),
			),
		})
	}
	
	// 根据文件扩展名或内容检测格式
	format := h.detectFileFormat(file, fileData)
	
	// 记录导入开始的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("开始文件导入，文件名: %s，格式: %s，大小: %d 字节，覆盖模式: %v",
			file.Filename, format, len(fileData), overwriteExisting),
		c.IP(), c.Get("User-Agent"))
	
	// 根据格式执行导入
	var result *models.ImportResult
	switch format {
	case "json":
		result, err = h.importService.ImportFromJSON(fileData, overwriteExisting)
	case "csv":
		result, err = h.importService.ImportSitesFromCSV(fileData, overwriteExisting)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"不支持的文件格式",
				fmt.Sprintf("文件 %s 的格式无法识别，请使用JSON或CSV格式", file.Filename),
			),
		})
	}
	
	if err != nil {
		// 记录导入失败的审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
			fmt.Sprintf("文件导入失败，文件: %s，错误: %v", file.Filename, err),
			c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeValidation,
				"文件导入失败",
				err.Error(),
			),
		})
	}
	
	// 记录导入成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("文件导入成功，文件: %s，导入站点: %d，跳过站点: %d，创建分类: %d",
			file.Filename, result.ImportedSites, result.SkippedSites, result.CreatedCategories),
		c.IP(), c.Get("User-Agent"))
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// PreviewImportData 预览导入数据
// @Summary 预览导入数据
// @Description 预览导入数据的内容和统计信息，不执行实际导入操作
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param format query string true "数据格式" Enums(json, csv)
// @Param data body object true "导入数据"
// @Success 200 {object} models.APIResponse "预览成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/preview [post]
func (h *ImportHandler) PreviewImportData(c *fiber.Ctx) error {
	// 获取数据格式
	format := c.Query("format")
	if format == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"必须指定数据格式",
				"支持的格式: json, csv",
			),
		})
	}
	
	// 验证格式
	if format != "json" && format != "csv" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"不支持的数据格式",
				fmt.Sprintf("格式 '%s' 不支持，请使用 json 或 csv", format),
			),
		})
	}
	
	// 获取请求体数据
	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求体不能为空",
				nil,
			),
		})
	}
	
	// 预览数据
	preview, err := h.importService.PreviewImportData(body, format)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeValidation,
				"数据预览失败",
				err.Error(),
			),
		})
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    preview,
	})
}

// PreviewImportFile 预览上传文件的导入数据
// @Summary 预览上传文件的导入数据
// @Description 预览上传文件的内容和统计信息，不执行实际导入操作
// @Tags 导入
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce application/json
// @Param file formData file true "导入文件（JSON或CSV格式）"
// @Success 200 {object} models.APIResponse "预览成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/preview/file [post]
func (h *ImportHandler) PreviewImportFile(c *fiber.Ctx) error {
	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"未找到上传文件",
				err.Error(),
			),
		})
	}
	
	// 检查文件大小
	const maxFileSize = 10 * 1024 * 1024 // 10MB
	if file.Size > maxFileSize {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"文件大小超过限制",
				fmt.Sprintf("文件大小 %d 字节，最大允许 %d 字节", file.Size, maxFileSize),
			),
		})
	}
	
	// 打开并读取文件
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"无法打开上传文件",
				err.Error(),
			),
		})
	}
	defer src.Close()
	
	fileData, err := io.ReadAll(src)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"读取文件内容失败",
				err.Error(),
			),
		})
	}
	
	// 检测文件格式
	format := h.detectFileFormat(file, fileData)
	if format == "unknown" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"无法识别文件格式",
				fmt.Sprintf("文件 %s 的格式无法识别，请使用JSON或CSV格式", file.Filename),
			),
		})
	}
	
	// 预览数据
	preview, err := h.importService.PreviewImportData(fileData, format)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeValidation,
				"文件预览失败",
				err.Error(),
			),
		})
	}
	
	// 添加文件信息到预览结果
	preview["file_info"] = map[string]interface{}{
		"filename": file.Filename,
		"size":     file.Size,
		"format":   format,
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    preview,
	})
}

// ValidateImportData 验证导入数据
// @Summary 验证导入数据
// @Description 验证导入数据的格式和内容是否正确，返回验证错误列表
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param format query string true "数据格式" Enums(json, csv)
// @Param data body object true "导入数据"
// @Success 200 {object} models.APIResponse "验证成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Router /api/v1/admin/import/validate [post]
func (h *ImportHandler) ValidateImportData(c *fiber.Ctx) error {
	// 获取数据格式
	format := c.Query("format")
	if format == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"必须指定数据格式",
				"支持的格式: json, csv",
			),
		})
	}
	
	// 获取请求体数据
	body := c.Body()
	if len(body) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求体不能为空",
				nil,
			),
		})
	}
	
	var validationErrors []string
	
	// 根据格式进行验证
	switch strings.ToLower(format) {
	case "json":
		if err := h.importService.ValidateJSONFormat(body); err != nil {
			validationErrors = append(validationErrors, err.Error())
		}
	case "csv":
		if err := h.importService.ValidateCSVFormat(body); err != nil {
			validationErrors = append(validationErrors, err.Error())
		}
	default:
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"不支持的数据格式",
				fmt.Sprintf("格式 '%s' 不支持，请使用 json 或 csv", format),
			),
		})
	}
	
	// 如果格式验证通过，进行内容验证
	if len(validationErrors) == 0 {
		// 尝试预览数据以获取内容验证错误
		preview, err := h.importService.PreviewImportData(body, format)
		if err != nil {
			validationErrors = append(validationErrors, err.Error())
		} else if errors, exists := preview["validation_errors"].([]string); exists {
			validationErrors = append(validationErrors, errors...)
		}
	}
	
	result := map[string]interface{}{
		"is_valid":          len(validationErrors) == 0,
		"validation_errors": validationErrors,
		"format":           format,
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// GetImportTemplate 获取导入模板
// @Summary 获取导入模板
// @Description 获取JSON和CSV格式的导入数据模板和格式说明
// @Tags 导入
// @Security BearerAuth
// @Produce application/json
// @Success 200 {object} models.APIResponse "模板信息"
// @Failure 401 {object} models.APIResponse "未授权"
// @Router /api/v1/admin/import/template [get]
func (h *ImportHandler) GetImportTemplate(c *fiber.Ctx) error {
	template := h.importService.GetImportTemplate()
	
	// 添加导入相关的额外信息
	importTemplate := make(map[string]interface{})
	for k, v := range template {
		importTemplate[k] = v
	}
	
	// 添加导入格式说明
	importTemplate["import_formats"] = map[string]interface{}{
		"json": map[string]interface{}{
			"description":    "JSON格式导入，支持完整导出数据或站点数据数组",
			"content_type":   "application/json",
			"file_extension": ".json",
			"supports":       []string{"sites", "categories", "full_export"},
		},
		"csv": map[string]interface{}{
			"description":    "CSV格式导入，仅支持站点数据",
			"content_type":   "text/csv",
			"file_extension": ".csv",
			"supports":       []string{"sites"},
			"encoding":       "UTF-8",
		},
	}
	
	importTemplate["import_options"] = map[string]interface{}{
		"overwrite_existing": map[string]interface{}{
			"description": "是否覆盖现有数据",
			"default":     false,
			"note":        "如果为false，重复的数据将被跳过；如果为true，现有数据将被更新",
		},
	}
	
	importTemplate["usage_notes"] = []string{
		"JSON格式支持导入完整的导出数据，包括站点和分类",
		"CSV格式仅支持导入站点数据，分类会自动创建",
		"导入前建议先使用预览功能检查数据格式",
		"支持文件上传和直接数据提交两种方式",
		"文件大小限制为10MB",
		"重复数据的处理取决于overwrite_existing参数",
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    importTemplate,
	})
}

// GetImportStats 获取导入统计信息
// @Summary 获取导入统计信息
// @Description 获取系统的导入相关统计信息
// @Tags 导入
// @Security BearerAuth
// @Produce application/json
// @Success 200 {object} models.APIResponse "统计信息"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/stats [get]
func (h *ImportHandler) GetImportStats(c *fiber.Ctx) error {
	stats, err := h.importService.GetImportStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"获取导入统计信息失败",
				err.Error(),
			),
		})
	}
	
	// 添加导入相关的额外统计信息
	importStats := make(map[string]interface{})
	for k, v := range stats {
		importStats[k] = v
	}
	
	// 添加支持的导入格式
	importStats["supported_formats"] = []string{"json", "csv"}
	importStats["max_file_size"] = "10MB"
	importStats["import_features"] = []string{
		"批量站点导入",
		"自动分类创建",
		"数据验证和冲突处理",
		"预览功能",
		"覆盖模式选择",
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    importStats,
	})
}

// BatchImportSites 批量导入站点
// @Summary 批量导入站点
// @Description 支持大量数据的分批导入，提高导入效率
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param batch_size query int false "批次大小（默认100）"
// @Param overwrite_existing query bool false "是否覆盖现有数据"
// @Param sites body []models.ImportSiteData true "站点数据数组"
// @Success 200 {object} models.APIResponse "导入成功"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/batch [post]
func (h *ImportHandler) BatchImportSites(c *fiber.Ctx) error {
	// 获取参数
	batchSize := c.QueryInt("batch_size", 100)
	overwriteExisting := c.QueryBool("overwrite_existing", false)
	
	// 解析请求体
	var sites []models.ImportSiteData
	if err := c.BodyParser(&sites); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求数据格式错误",
				err.Error(),
			),
		})
	}
	
	if len(sites) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"站点数据不能为空",
				nil,
			),
		})
	}
	
	// 记录批量导入开始的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("开始批量导入，站点数量: %d，批次大小: %d，覆盖模式: %v", 
			len(sites), batchSize, overwriteExisting),
		c.IP(), c.Get("User-Agent"))
	
	// 执行批量导入
	result, err := h.importService.BatchImportSites(sites, batchSize, overwriteExisting)
	if err != nil {
		// 记录导入失败的审计日志
		h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
			fmt.Sprintf("批量导入失败: %v", err), c.IP(), c.Get("User-Agent"))
		
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"批量导入失败",
				err.Error(),
			),
		})
	}
	
	// 记录导入成功的审计日志
	h.auditService.LogAction(models.AuditActionCreate, models.AuditResourceSystem, 0,
		fmt.Sprintf("批量导入成功，导入站点: %d，跳过站点: %d，创建分类: %d",
			result.ImportedSites, result.SkippedSites, result.CreatedCategories),
		c.IP(), c.Get("User-Agent"))
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// ValidateImportIntegrity 验证导入数据完整性
// @Summary 验证导入数据完整性
// @Description 对导入数据进行全面的完整性验证，包括重复检查、URL验证等
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param sites body []models.ImportSiteData true "站点数据数组"
// @Success 200 {object} models.APIResponse "验证结果"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/validate/integrity [post]
func (h *ImportHandler) ValidateImportIntegrity(c *fiber.Ctx) error {
	// 解析请求体
	var sites []models.ImportSiteData
	if err := c.BodyParser(&sites); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求数据格式错误",
				err.Error(),
			),
		})
	}
	
	// 执行完整性验证
	result, err := h.importService.ValidateImportIntegrity(sites)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"验证导入数据完整性失败",
				err.Error(),
			),
		})
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    result,
	})
}

// DetectImportConflicts 检测导入冲突
// @Summary 检测导入冲突
// @Description 检测导入数据与现有数据的冲突情况
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param sites body []models.ImportSiteData true "站点数据数组"
// @Success 200 {object} models.APIResponse "冲突检测结果"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/conflicts [post]
func (h *ImportHandler) DetectImportConflicts(c *fiber.Ctx) error {
	// 解析请求体
	var sites []models.ImportSiteData
	if err := c.BodyParser(&sites); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求数据格式错误",
				err.Error(),
			),
		})
	}
	
	// 检测冲突
	report, err := h.importService.DetectImportConflicts(sites)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"检测导入冲突失败",
				err.Error(),
			),
		})
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data:    report,
	})
}

// ResolveImportConflicts 解决导入冲突
// @Summary 解决导入冲突
// @Description 根据提供的解决方案解决导入冲突
// @Tags 导入
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param request body object true "冲突解决请求"
// @Success 200 {object} models.APIResponse "解决结果"
// @Failure 400 {object} models.APIResponse "请求数据错误"
// @Failure 401 {object} models.APIResponse "未授权"
// @Failure 500 {object} models.APIResponse "服务器内部错误"
// @Router /api/v1/admin/import/conflicts/resolve [post]
func (h *ImportHandler) ResolveImportConflicts(c *fiber.Ctx) error {
	// 解析请求体
	var request struct {
		Sites       []models.ImportSiteData `json:"sites" validate:"required"`
		Resolutions map[string]string       `json:"resolutions" validate:"required"`
	}
	
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInvalidRequest,
				"请求数据格式错误",
				err.Error(),
			),
		})
	}
	
	// 验证请求数据
	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeValidation,
				"请求数据验证失败",
				err.Error(),
			),
		})
	}
	
	// 解决冲突
	resolvedSites, err := h.importService.ResolveImportConflicts(request.Sites, request.Resolutions)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: models.NewAPIError(
				models.ErrorCodeInternalError,
				"解决导入冲突失败",
				err.Error(),
			),
		})
	}
	
	return c.JSON(models.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"resolved_sites": resolvedSites,
			"original_count": len(request.Sites),
			"resolved_count": len(resolvedSites),
		},
	})
}

// detectFileFormat 检测文件格式
func (h *ImportHandler) detectFileFormat(file *multipart.FileHeader, data []byte) string {
	filename := strings.ToLower(file.Filename)
	
	// 首先根据文件扩展名判断
	if strings.HasSuffix(filename, ".json") {
		return "json"
	}
	if strings.HasSuffix(filename, ".csv") {
		return "csv"
	}
	
	// 如果扩展名不明确，根据内容判断
	if len(data) > 0 {
		// 去除开头的空白字符
		trimmed := strings.TrimSpace(string(data))
		
		// JSON格式通常以 { 或 [ 开头
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			return "json"
		}
		
		// CSV格式通常包含逗号分隔的数据
		if strings.Contains(trimmed, ",") && !strings.HasPrefix(trimmed, "{") {
			return "csv"
		}
	}
	
	return "unknown"
}