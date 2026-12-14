package services

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"

	"gorm.io/gorm"
)

// ImportExportService 数据导入导出服务接口
type ImportExportService interface {
	// 导出功能
	ExportAllData() (*models.ExportData, error)
	ExportSitesToJSON() ([]byte, error)
	ExportSitesToCSV() ([]byte, error)
	ExportCategoriesToJSON() ([]byte, error)
	
	// 导入功能
	ImportFromJSON(data []byte, overwriteExisting bool) (*models.ImportResult, error)
	ImportSitesFromCSV(data []byte, overwriteExisting bool) (*models.ImportResult, error)
	ImportSitesFromData(sites []models.ImportSiteData, overwriteExisting bool) (*models.ImportResult, error)
	BatchImportSites(sites []models.ImportSiteData, batchSize int, overwriteExisting bool) (*models.ImportResult, error)
	
	// 验证功能
	ValidateImportData(sites []models.ImportSiteData) []string
	ValidateJSONFormat(data []byte) error
	ValidateCSVFormat(data []byte) error
	ValidateImportIntegrity(sites []models.ImportSiteData) (*models.ImportValidationResult, error)
	
	// 统计和模板功能
	GetImportStats() (map[string]interface{}, error)
	GetImportTemplate() map[string]interface{}
	PreviewImportData(data []byte, format string) (map[string]interface{}, error)
	
	// 冲突处理功能
	DetectImportConflicts(sites []models.ImportSiteData) (*models.ImportConflictReport, error)
	ResolveImportConflicts(sites []models.ImportSiteData, resolutions map[string]string) ([]models.ImportSiteData, error)
}

// importExportServiceImpl 数据导入导出服务实现
type importExportServiceImpl struct {
	db              *gorm.DB
	siteService     SiteService
	categoryService CategoryService
	auditService    AuditService
}

// NewImportExportService 创建新的数据导入导出服务实例
func NewImportExportService() ImportExportService {
	return &importExportServiceImpl{
		db:              database.DB,
		siteService:     NewSiteService(),
		categoryService: NewCategoryService(),
		auditService:    NewAuditService(),
	}
}

// ExportAllData 导出所有数据
func (ie *importExportServiceImpl) ExportAllData() (*models.ExportData, error) {
	// 获取所有分类
	categories, err := ie.categoryService.GetAllCategories()
	if err != nil {
		return nil, fmt.Errorf("获取分类数据失败: %v", err)
	}
	
	// 获取所有站点
	sites, err := ie.siteService.GetAllSites()
	if err != nil {
		return nil, fmt.Errorf("获取站点数据失败: %v", err)
	}
	
	// 构建导出数据
	exportData := &models.ExportData{
		Categories: categories,
		Sites:      sites,
		ExportedAt: time.Now(),
		Version:    "1.0",
	}
	
	return exportData, nil
}

// ExportSitesToJSON 导出站点数据为JSON格式
func (ie *importExportServiceImpl) ExportSitesToJSON() ([]byte, error) {
	sites, err := ie.siteService.GetAllSites()
	if err != nil {
		return nil, fmt.Errorf("获取站点数据失败: %v", err)
	}
	
	// 转换为导出格式
	exportSites := make([]map[string]interface{}, len(sites))
	for i, site := range sites {
		exportSites[i] = map[string]interface{}{
			"name":         site.Name,
			"url":          site.URL,
			"description":  site.Description,
			"category":     site.Category.Name,
			"is_active":    site.IsActive,
			"order":        site.Order,
			"created_at":   site.CreatedAt.Format(time.RFC3339),
			"updated_at":   site.UpdatedAt.Format(time.RFC3339),
		}
	}
	
	data, err := json.MarshalIndent(exportSites, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化站点数据失败: %v", err)
	}
	
	return data, nil
}

// ExportSitesToCSV 导出站点数据为CSV格式
func (ie *importExportServiceImpl) ExportSitesToCSV() ([]byte, error) {
	sites, err := ie.siteService.GetAllSites()
	if err != nil {
		return nil, fmt.Errorf("获取站点数据失败: %v", err)
	}
	
	// 创建CSV内容
	var csvContent strings.Builder
	
	// 写入CSV头部
	csvContent.WriteString("名称,URL,描述,分类,状态,排序,创建时间,更新时间\n")
	
	// 写入数据行
	for _, site := range sites {
		status := "激活"
		if !site.IsActive {
			status = "未激活"
		}
		
		// 处理可能包含逗号的字段
		name := strings.ReplaceAll(site.Name, ",", "，")
		description := strings.ReplaceAll(site.Description, ",", "，")
		categoryName := strings.ReplaceAll(site.Category.Name, ",", "，")
		
		line := fmt.Sprintf("%s,%s,%s,%s,%s,%d,%s,%s\n",
			name,
			site.URL,
			description,
			categoryName,
			status,
			site.Order,
			site.CreatedAt.Format("2006-01-02 15:04:05"),
			site.UpdatedAt.Format("2006-01-02 15:04:05"),
		)
		csvContent.WriteString(line)
	}
	
	return []byte(csvContent.String()), nil
}

// ExportCategoriesToJSON 导出分类数据为JSON格式
func (ie *importExportServiceImpl) ExportCategoriesToJSON() ([]byte, error) {
	categories, err := ie.categoryService.GetAllCategories()
	if err != nil {
		return nil, fmt.Errorf("获取分类数据失败: %v", err)
	}
	
	// 转换为导出格式
	exportCategories := make([]map[string]interface{}, len(categories))
	for i, category := range categories {
		exportCategories[i] = map[string]interface{}{
			"name":       category.Name,
			"color":      category.Color,
			"icon":       category.Icon,
			"is_default": category.IsDefault,
			"order":      category.Order,
			"created_at": category.CreatedAt.Format(time.RFC3339),
			"updated_at": category.UpdatedAt.Format(time.RFC3339),
		}
	}
	
	data, err := json.MarshalIndent(exportCategories, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化分类数据失败: %v", err)
	}
	
	return data, nil
}

// ImportFromJSON 从JSON数据导入
func (ie *importExportServiceImpl) ImportFromJSON(data []byte, overwriteExisting bool) (*models.ImportResult, error) {
	// 验证JSON格式
	if err := ie.ValidateJSONFormat(data); err != nil {
		return nil, fmt.Errorf("JSON格式验证失败: %v", err)
	}
	
	// 尝试解析为完整导出数据格式
	var exportData models.ExportData
	if err := json.Unmarshal(data, &exportData); err == nil && len(exportData.Sites) > 0 {
		return ie.importFromExportData(&exportData, overwriteExisting)
	}
	
	// 尝试解析为站点数据数组
	var importSites []models.ImportSiteData
	if err := json.Unmarshal(data, &importSites); err != nil {
		return nil, fmt.Errorf("解析JSON数据失败: %v", err)
	}
	
	return ie.ImportSitesFromData(importSites, overwriteExisting)
}

// importFromExportData 从完整导出数据导入
func (ie *importExportServiceImpl) importFromExportData(exportData *models.ExportData, overwriteExisting bool) (*models.ImportResult, error) {
	result := &models.ImportResult{
		TotalSites: len(exportData.Sites),
	}
	
	// 开始事务
	tx := ie.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 首先导入分类
	categoryMap := make(map[string]uint) // 分类名称到ID的映射
	
	for _, category := range exportData.Categories {
		var existingCategory models.Category
		err := tx.Where("name = ?", category.Name).First(&existingCategory).Error
		
		if err == gorm.ErrRecordNotFound {
			// 创建新分类
			newCategory := models.Category{
				Name:      category.Name,
				Color:     category.Color,
				Icon:      category.Icon,
				IsDefault: category.IsDefault,
				Order:     category.Order,
			}
			if err := tx.Create(&newCategory).Error; err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("创建分类 '%s' 失败: %v", category.Name, err)
			}
			categoryMap[category.Name] = newCategory.ID
			result.CreatedCategories++
		} else if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("查找分类 '%s' 失败: %v", category.Name, err)
		} else {
			// 分类已存在
			categoryMap[category.Name] = existingCategory.ID
			if overwriteExisting {
				// 更新现有分类
				existingCategory.Color = category.Color
				existingCategory.Icon = category.Icon
				existingCategory.Order = category.Order
				if err := tx.Save(&existingCategory).Error; err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("更新分类 '%s' 失败: %v", category.Name, err)
				}
			}
		}
	}
	
	// 然后导入站点
	for _, site := range exportData.Sites {
		categoryID, exists := categoryMap[site.Category.Name]
		if !exists {
			result.Errors = append(result.Errors, fmt.Sprintf("站点 '%s' 的分类 '%s' 不存在", site.Name, site.Category.Name))
			result.SkippedSites++
			continue
		}
		
		var existingSite models.Site
		err := tx.Where("name = ? AND category_id = ?", site.Name, categoryID).First(&existingSite).Error
		
		if err == gorm.ErrRecordNotFound {
			// 创建新站点
			newSite := models.Site{
				Name:        site.Name,
				URL:         site.URL,
				Description: site.Description,
				CategoryID:  categoryID,
				IsActive:    site.IsActive,
				Order:       site.Order,
			}
			if err := tx.Create(&newSite).Error; err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("创建站点 '%s' 失败: %v", site.Name, err))
				result.SkippedSites++
				continue
			}
			result.ImportedSites++
		} else if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("查找站点 '%s' 失败: %v", site.Name, err))
			result.SkippedSites++
			continue
		} else {
			// 站点已存在
			if overwriteExisting {
				// 更新现有站点
				existingSite.URL = site.URL
				existingSite.Description = site.Description
				existingSite.IsActive = site.IsActive
				existingSite.Order = site.Order
				if err := tx.Save(&existingSite).Error; err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("更新站点 '%s' 失败: %v", site.Name, err))
					result.SkippedSites++
					continue
				}
				result.ImportedSites++
			} else {
				result.SkippedSites++
			}
		}
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交导入事务失败: %v", err)
	}
	
	return result, nil
}

// ImportSitesFromCSV 从CSV数据导入站点
func (ie *importExportServiceImpl) ImportSitesFromCSV(data []byte, overwriteExisting bool) (*models.ImportResult, error) {
	// 验证CSV格式
	if err := ie.ValidateCSVFormat(data); err != nil {
		return nil, fmt.Errorf("CSV格式验证失败: %v", err)
	}
	
	// 解析CSV数据
	reader := csv.NewReader(strings.NewReader(string(data)))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("解析CSV数据失败: %v", err)
	}
	
	if len(records) < 2 { // 至少需要头部和一行数据
		return nil, fmt.Errorf("CSV数据为空或格式不正确")
	}
	
	// 跳过头部，解析数据行
	var importSites []models.ImportSiteData
	for i, record := range records[1:] {
		if len(record) < 4 { // 至少需要名称、URL、描述、分类
			return nil, fmt.Errorf("第 %d 行数据不完整", i+2)
		}
		
		site := models.ImportSiteData{
			Name:        strings.TrimSpace(record[0]),
			URL:         strings.TrimSpace(record[1]),
			Description: strings.TrimSpace(record[2]),
			Category:    strings.TrimSpace(record[3]),
		}
		
		importSites = append(importSites, site)
	}
	
	return ie.ImportSitesFromData(importSites, overwriteExisting)
}

// ImportSitesFromData 从站点数据数组导入
func (ie *importExportServiceImpl) ImportSitesFromData(sites []models.ImportSiteData, overwriteExisting bool) (*models.ImportResult, error) {
	result := &models.ImportResult{
		TotalSites: len(sites),
	}
	
	// 验证导入数据
	if validationErrors := ie.ValidateImportData(sites); len(validationErrors) > 0 {
		result.Errors = validationErrors
		result.SkippedSites = len(sites)
		return result, nil
	}
	
	// 开始事务
	tx := ie.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 获取或创建分类映射
	categoryMap := make(map[string]uint)
	for _, site := range sites {
		if _, exists := categoryMap[site.Category]; !exists {
			var category models.Category
			err := tx.Where("name = ?", site.Category).First(&category).Error
			
			if err == gorm.ErrRecordNotFound {
				// 创建新分类
				newCategory := models.Category{
					Name:  site.Category,
					Color: "#3B82F6", // 默认分类颜色
					Icon:  "folder",   // 默认分类图标
				}
				if err := tx.Create(&newCategory).Error; err != nil {
					tx.Rollback()
					return nil, fmt.Errorf("创建分类 '%s' 失败: %v", site.Category, err)
				}
				categoryMap[site.Category] = newCategory.ID
				result.CreatedCategories++
			} else if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("查找分类 '%s' 失败: %v", site.Category, err)
			} else {
				categoryMap[site.Category] = category.ID
			}
		}
	}
	
	// 导入站点 - 使用更智能的冲突检测
	for _, siteData := range sites {
		categoryID := categoryMap[siteData.Category]
		
		// 检查是否存在相同名称和分类的站点
		var existingSite models.Site
		err := tx.Where("name = ? AND category_id = ?", siteData.Name, categoryID).First(&existingSite).Error
		
		if err == gorm.ErrRecordNotFound {
			// 检查是否存在相同URL的站点（可能是重复数据）
			var duplicateURLSite models.Site
			urlErr := tx.Where("url = ?", siteData.URL).First(&duplicateURLSite).Error
			
			if urlErr == nil && !overwriteExisting {
				// 存在相同URL的站点，但不覆盖现有数据
				result.Errors = append(result.Errors, 
					fmt.Sprintf("站点 '%s' 的URL '%s' 已被站点 '%s' 使用", 
						siteData.Name, siteData.URL, duplicateURLSite.Name))
				result.SkippedSites++
				continue
			}
			
			// 创建新站点
			newSite := models.Site{
				Name:        siteData.Name,
				URL:         siteData.URL,
				Description: siteData.Description,
				CategoryID:  categoryID,
				IsActive:    true,
			}
			
			// 验证URL格式
			if err := newSite.ValidateURL(); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("站点 '%s' URL格式无效: %v", siteData.Name, err))
				result.SkippedSites++
				continue
			}
			
			if err := tx.Create(&newSite).Error; err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("创建站点 '%s' 失败: %v", siteData.Name, err))
				result.SkippedSites++
				continue
			}
			result.ImportedSites++
		} else if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("查找站点 '%s' 失败: %v", siteData.Name, err))
			result.SkippedSites++
			continue
		} else {
			// 站点已存在
			if overwriteExisting {
				// 检查URL冲突（如果URL被其他站点使用）
				var urlConflictSite models.Site
				urlErr := tx.Where("url = ? AND id != ?", siteData.URL, existingSite.ID).First(&urlConflictSite).Error
				
				if urlErr == nil {
					result.Errors = append(result.Errors, 
						fmt.Sprintf("无法更新站点 '%s'，URL '%s' 已被站点 '%s' 使用", 
							siteData.Name, siteData.URL, urlConflictSite.Name))
					result.SkippedSites++
					continue
				}
				
				// 更新现有站点
				existingSite.URL = siteData.URL
				existingSite.Description = siteData.Description
				
				// 验证URL格式
				if err := existingSite.ValidateURL(); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("站点 '%s' URL格式无效: %v", siteData.Name, err))
					result.SkippedSites++
					continue
				}
				
				if err := tx.Save(&existingSite).Error; err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("更新站点 '%s' 失败: %v", siteData.Name, err))
					result.SkippedSites++
					continue
				}
				result.ImportedSites++
			} else {
				result.SkippedSites++
			}
		}
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交导入事务失败: %v", err)
	}
	
	return result, nil
}

// ValidateImportData 验证导入数据
func (ie *importExportServiceImpl) ValidateImportData(sites []models.ImportSiteData) []string {
	var errors []string
	
	for i, site := range sites {
		lineNum := i + 1
		
		// 验证必需字段
		if strings.TrimSpace(site.Name) == "" {
			errors = append(errors, fmt.Sprintf("第 %d 行：站点名称不能为空", lineNum))
		}
		
		if strings.TrimSpace(site.URL) == "" {
			errors = append(errors, fmt.Sprintf("第 %d 行：站点URL不能为空", lineNum))
		}
		
		if strings.TrimSpace(site.Category) == "" {
			errors = append(errors, fmt.Sprintf("第 %d 行：站点分类不能为空", lineNum))
		}
		
		// 验证字段长度
		if len(site.Name) > 100 {
			errors = append(errors, fmt.Sprintf("第 %d 行：站点名称长度不能超过100个字符", lineNum))
		}
		
		if len(site.Description) > 500 {
			errors = append(errors, fmt.Sprintf("第 %d 行：站点描述长度不能超过500个字符", lineNum))
		}
		
		if len(site.Category) > 50 {
			errors = append(errors, fmt.Sprintf("第 %d 行：分类名称长度不能超过50个字符", lineNum))
		}
		
		// 验证URL格式（基本验证）
		if site.URL != "" {
			tempSite := models.Site{URL: site.URL}
			if err := tempSite.ValidateURL(); err != nil {
				errors = append(errors, fmt.Sprintf("第 %d 行：URL格式无效 - %v", lineNum, err))
			}
		}
	}
	
	return errors
}

// ValidateJSONFormat 验证JSON格式
func (ie *importExportServiceImpl) ValidateJSONFormat(data []byte) error {
	// 尝试解析为站点数据数组
	var sites []models.ImportSiteData
	if err := json.Unmarshal(data, &sites); err == nil {
		return nil
	}
	
	// 尝试解析为完整导出数据
	var exportData models.ExportData
	if err := json.Unmarshal(data, &exportData); err == nil {
		return nil
	}
	
	// 尝试解析为通用JSON
	var jsonData interface{}
	if err := json.Unmarshal(data, &jsonData); err != nil {
		return fmt.Errorf("无效的JSON格式: %v", err)
	}
	
	return fmt.Errorf("JSON数据格式不符合预期的站点导入格式")
}

// ValidateCSVFormat 验证CSV格式
func (ie *importExportServiceImpl) ValidateCSVFormat(data []byte) error {
	reader := csv.NewReader(strings.NewReader(string(data)))
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("无效的CSV格式: %v", err)
	}
	
	if len(records) < 1 {
		return fmt.Errorf("CSV文件为空")
	}
	
	// 检查头部（可选）
	if len(records) > 0 && len(records[0]) < 4 {
		return fmt.Errorf("CSV格式不正确，至少需要4列：名称、URL、描述、分类")
	}
	
	// 检查数据行
	for i, record := range records[1:] {
		if len(record) < 4 {
			return fmt.Errorf("第 %d 行数据不完整，至少需要4列", i+2)
		}
	}
	
	return nil
}

// GetImportTemplate 获取导入模板
func (ie *importExportServiceImpl) GetImportTemplate() map[string]interface{} {
	return map[string]interface{}{
		"json_template": []models.ImportSiteData{
			{
				Name:        "示例站点",
				URL:         "https://example.com",
				Description: "这是一个示例站点",
				Category:    "示例分类",
			},
		},
		"csv_template": "名称,URL,描述,分类\n示例站点,https://example.com,这是一个示例站点,示例分类",
		"csv_headers":  []string{"名称", "URL", "描述", "分类"},
	}
}

// GetImportStats 获取导入统计信息
func (ie *importExportServiceImpl) GetImportStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 获取站点总数
	siteCount, err := ie.siteService.GetSiteCount()
	if err != nil {
		return nil, fmt.Errorf("获取站点总数失败: %v", err)
	}
	stats["total_sites"] = siteCount
	
	// 获取分类总数
	categoryCount, err := ie.categoryService.GetCategoryCount()
	if err != nil {
		return nil, fmt.Errorf("获取分类总数失败: %v", err)
	}
	stats["total_categories"] = categoryCount
	
	// 获取最近导入的站点（通过创建时间判断）
	recentSites, err := ie.siteService.GetSitesByDateRange(time.Now().Add(-7*24*time.Hour), time.Now())
	if err != nil {
		// 如果获取失败，设置为0而不是返回错误
		stats["recent_sites"] = 0
	} else {
		stats["recent_sites"] = len(recentSites)
	}
	
	return stats, nil
}

// PreviewImportData 预览导入数据
func (ie *importExportServiceImpl) PreviewImportData(data []byte, format string) (map[string]interface{}, error) {
	preview := make(map[string]interface{})
	
	var sites []models.ImportSiteData
	
	switch strings.ToLower(format) {
	case "json":
		if err := json.Unmarshal(data, &sites); err != nil {
			return nil, fmt.Errorf("解析JSON数据失败: %v", err)
		}
	case "csv":
		reader := csv.NewReader(strings.NewReader(string(data)))
		records, err := reader.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("解析CSV数据失败: %v", err)
		}
		
		if len(records) < 2 {
			return nil, fmt.Errorf("CSV数据为空或格式不正确")
		}
		
		// 解析数据行
		for i, record := range records[1:] {
			if len(record) < 4 {
				return nil, fmt.Errorf("第 %d 行数据不完整", i+2)
			}
			
			site := models.ImportSiteData{
				Name:        strings.TrimSpace(record[0]),
				URL:         strings.TrimSpace(record[1]),
				Description: strings.TrimSpace(record[2]),
				Category:    strings.TrimSpace(record[3]),
			}
			sites = append(sites, site)
		}
	default:
		return nil, fmt.Errorf("不支持的格式: %s", format)
	}
	
	// 统计信息
	preview["total_sites"] = len(sites)
	
	// 分类统计
	categoryMap := make(map[string]int)
	for _, site := range sites {
		categoryMap[site.Category]++
	}
	preview["categories"] = categoryMap
	preview["total_categories"] = len(categoryMap)
	
	// 验证错误
	validationErrors := ie.ValidateImportData(sites)
	preview["validation_errors"] = validationErrors
	preview["has_errors"] = len(validationErrors) > 0
	
	// 预览前几条数据
	previewCount := 5
	if len(sites) < previewCount {
		previewCount = len(sites)
	}
	preview["preview_data"] = sites[:previewCount]
	
	return preview, nil
}

// BatchImportSites 批量导入站点（支持大量数据的分批处理）
func (ie *importExportServiceImpl) BatchImportSites(sites []models.ImportSiteData, batchSize int, overwriteExisting bool) (*models.ImportResult, error) {
	if batchSize <= 0 {
		batchSize = 100 // 默认批次大小
	}
	
	result := &models.ImportResult{
		TotalSites: len(sites),
	}
	
	// 验证导入数据
	if validationErrors := ie.ValidateImportData(sites); len(validationErrors) > 0 {
		result.Errors = validationErrors
		result.SkippedSites = len(sites)
		return result, nil
	}
	
	// 预先创建所有需要的分类
	categoryMap, err := ie.prepareCategories(sites)
	if err != nil {
		return nil, fmt.Errorf("准备分类失败: %v", err)
	}
	result.CreatedCategories = len(categoryMap)
	
	// 分批处理站点
	for i := 0; i < len(sites); i += batchSize {
		end := i + batchSize
		if end > len(sites) {
			end = len(sites)
		}
		
		batch := sites[i:end]
		batchResult, err := ie.processSiteBatch(batch, categoryMap, overwriteExisting)
		if err != nil {
			return nil, fmt.Errorf("处理批次 %d-%d 失败: %v", i+1, end, err)
		}
		
		// 合并结果
		result.ImportedSites += batchResult.ImportedSites
		result.SkippedSites += batchResult.SkippedSites
		result.Errors = append(result.Errors, batchResult.Errors...)
	}
	
	return result, nil
}

// prepareCategories 预先创建所有需要的分类
func (ie *importExportServiceImpl) prepareCategories(sites []models.ImportSiteData) (map[string]uint, error) {
	categoryMap := make(map[string]uint)
	uniqueCategories := make(map[string]bool)
	
	// 收集所有唯一的分类名称
	for _, site := range sites {
		uniqueCategories[site.Category] = true
	}
	
	// 开始事务
	tx := ie.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 处理每个分类
	for categoryName := range uniqueCategories {
		var category models.Category
		err := tx.Where("name = ?", categoryName).First(&category).Error
		
		if err == gorm.ErrRecordNotFound {
			// 创建新分类
			newCategory := models.Category{
				Name:  categoryName,
				Color: "#3B82F6", // 默认分类颜色
				Icon:  "folder",   // 默认分类图标
			}
			if err := tx.Create(&newCategory).Error; err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("创建分类 '%s' 失败: %v", categoryName, err)
			}
			categoryMap[categoryName] = newCategory.ID
		} else if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("查找分类 '%s' 失败: %v", categoryName, err)
		} else {
			categoryMap[categoryName] = category.ID
		}
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交分类创建事务失败: %v", err)
	}
	
	return categoryMap, nil
}

// processSiteBatch 处理一批站点数据
func (ie *importExportServiceImpl) processSiteBatch(sites []models.ImportSiteData, categoryMap map[string]uint, overwriteExisting bool) (*models.ImportResult, error) {
	result := &models.ImportResult{}
	
	// 开始事务
	tx := ie.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	for _, siteData := range sites {
		categoryID := categoryMap[siteData.Category]
		
		// 检查是否存在相同名称和分类的站点
		var existingSite models.Site
		err := tx.Where("name = ? AND category_id = ?", siteData.Name, categoryID).First(&existingSite).Error
		
		if err == gorm.ErrRecordNotFound {
			// 检查URL冲突
			var duplicateURLSite models.Site
			urlErr := tx.Where("url = ?", siteData.URL).First(&duplicateURLSite).Error
			
			if urlErr == nil && !overwriteExisting {
				result.Errors = append(result.Errors, 
					fmt.Sprintf("站点 '%s' 的URL '%s' 已被站点 '%s' 使用", 
						siteData.Name, siteData.URL, duplicateURLSite.Name))
				result.SkippedSites++
				continue
			}
			
			// 创建新站点
			newSite := models.Site{
				Name:        siteData.Name,
				URL:         siteData.URL,
				Description: siteData.Description,
				CategoryID:  categoryID,
				IsActive:    true,
			}
			
			if err := tx.Create(&newSite).Error; err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("创建站点 '%s' 失败: %v", siteData.Name, err))
				result.SkippedSites++
				continue
			}
			result.ImportedSites++
		} else if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("查找站点 '%s' 失败: %v", siteData.Name, err))
			result.SkippedSites++
			continue
		} else {
			// 站点已存在
			if overwriteExisting {
				// 检查URL冲突
				var urlConflictSite models.Site
				urlErr := tx.Where("url = ? AND id != ?", siteData.URL, existingSite.ID).First(&urlConflictSite).Error
				
				if urlErr == nil {
					result.Errors = append(result.Errors, 
						fmt.Sprintf("无法更新站点 '%s'，URL '%s' 已被站点 '%s' 使用", 
							siteData.Name, siteData.URL, urlConflictSite.Name))
					result.SkippedSites++
					continue
				}
				
				// 更新现有站点
				existingSite.URL = siteData.URL
				existingSite.Description = siteData.Description
				
				if err := tx.Save(&existingSite).Error; err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("更新站点 '%s' 失败: %v", siteData.Name, err))
					result.SkippedSites++
					continue
				}
				result.ImportedSites++
			} else {
				result.SkippedSites++
			}
		}
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交批次处理事务失败: %v", err)
	}
	
	return result, nil
}

// ValidateImportIntegrity 验证导入数据的完整性
func (ie *importExportServiceImpl) ValidateImportIntegrity(sites []models.ImportSiteData) (*models.ImportValidationResult, error) {
	result := &models.ImportValidationResult{
		IsValid: true,
	}
	
	// 基本数据验证
	basicErrors := ie.ValidateImportData(sites)
	result.ValidationErrors = basicErrors
	if len(basicErrors) > 0 {
		result.IsValid = false
	}
	
	// 检查重复条目
	duplicates := ie.findDuplicateEntries(sites)
	result.DuplicateEntries = duplicates
	if len(duplicates) > 0 {
		result.IsValid = false
		result.Warnings = append(result.Warnings, fmt.Sprintf("发现 %d 个重复条目", len(duplicates)))
	}
	
	// 检查无效URL
	invalidURLs := ie.findInvalidURLs(sites)
	result.InvalidURLs = invalidURLs
	if len(invalidURLs) > 0 {
		result.IsValid = false
	}
	
	// 检查缺失的分类
	missingCategories := ie.findMissingCategories(sites)
	result.MissingCategories = missingCategories
	if len(missingCategories) > 0 {
		result.Warnings = append(result.Warnings, fmt.Sprintf("将创建 %d 个新分类", len(missingCategories)))
	}
	
	return result, nil
}

// findDuplicateEntries 查找重复条目
func (ie *importExportServiceImpl) findDuplicateEntries(sites []models.ImportSiteData) []models.ImportDuplicateEntry {
	var duplicates []models.ImportDuplicateEntry
	seen := make(map[string]int) // key: name+category, value: first occurrence line
	
	for i, site := range sites {
		key := fmt.Sprintf("%s|%s", site.Name, site.Category)
		if firstLine, exists := seen[key]; exists {
			duplicates = append(duplicates, models.ImportDuplicateEntry{
				Name:     site.Name,
				URL:      site.URL,
				Category: site.Category,
				LineNum:  i + 1,
			})
			// 也添加第一次出现的条目
			if firstLine > 0 {
				duplicates = append(duplicates, models.ImportDuplicateEntry{
					Name:     sites[firstLine-1].Name,
					URL:      sites[firstLine-1].URL,
					Category: sites[firstLine-1].Category,
					LineNum:  firstLine,
				})
				seen[key] = -1 // 标记已添加
			}
		} else {
			seen[key] = i + 1
		}
	}
	
	return duplicates
}

// findInvalidURLs 查找无效URL
func (ie *importExportServiceImpl) findInvalidURLs(sites []models.ImportSiteData) []models.ImportInvalidURL {
	var invalidURLs []models.ImportInvalidURL
	
	for i, site := range sites {
		tempSite := models.Site{URL: site.URL}
		if err := tempSite.ValidateURL(); err != nil {
			invalidURLs = append(invalidURLs, models.ImportInvalidURL{
				Name:    site.Name,
				URL:     site.URL,
				LineNum: i + 1,
				Error:   err.Error(),
			})
		}
	}
	
	return invalidURLs
}

// findMissingCategories 查找缺失的分类
func (ie *importExportServiceImpl) findMissingCategories(sites []models.ImportSiteData) []string {
	var missingCategories []string
	uniqueCategories := make(map[string]bool)
	
	// 收集所有唯一的分类名称
	for _, site := range sites {
		uniqueCategories[site.Category] = true
	}
	
	// 检查哪些分类不存在
	for categoryName := range uniqueCategories {
		var category models.Category
		err := ie.db.Where("name = ?", categoryName).First(&category).Error
		if err == gorm.ErrRecordNotFound {
			missingCategories = append(missingCategories, categoryName)
		}
	}
	
	return missingCategories
}

// DetectImportConflicts 检测导入冲突
func (ie *importExportServiceImpl) DetectImportConflicts(sites []models.ImportSiteData) (*models.ImportConflictReport, error) {
	report := &models.ImportConflictReport{}
	
	// 检测名称冲突
	nameConflicts, err := ie.detectNameConflicts(sites)
	if err != nil {
		return nil, fmt.Errorf("检测名称冲突失败: %v", err)
	}
	report.NameConflicts = nameConflicts
	
	// 检测URL冲突
	urlConflicts, err := ie.detectURLConflicts(sites)
	if err != nil {
		return nil, fmt.Errorf("检测URL冲突失败: %v", err)
	}
	report.URLConflicts = urlConflicts
	
	// 检测分类冲突
	categoryConflicts, err := ie.detectCategoryConflicts(sites)
	if err != nil {
		return nil, fmt.Errorf("检测分类冲突失败: %v", err)
	}
	report.CategoryConflicts = categoryConflicts
	
	// 判断是否有冲突
	report.HasConflicts = len(nameConflicts) > 0 || len(urlConflicts) > 0 || len(categoryConflicts) > 0
	
	return report, nil
}

// detectNameConflicts 检测名称冲突
func (ie *importExportServiceImpl) detectNameConflicts(sites []models.ImportSiteData) ([]models.ImportNameConflict, error) {
	var conflicts []models.ImportNameConflict
	
	for i, site := range sites {
		// 查找同名站点
		var existingSites []models.Site
		err := ie.db.Preload("Category").Where("name = ?", site.Name).Find(&existingSites).Error
		if err != nil {
			return nil, err
		}
		
		for _, existing := range existingSites {
			// 如果分类不同，也算冲突
			if existing.Category.Name != site.Category {
				conflicts = append(conflicts, models.ImportNameConflict{
					ImportName:     site.Name,
					ImportCategory: site.Category,
					ExistingID:     existing.ID,
					ExistingURL:    existing.URL,
					LineNum:        i + 1,
				})
			}
		}
	}
	
	return conflicts, nil
}

// detectURLConflicts 检测URL冲突
func (ie *importExportServiceImpl) detectURLConflicts(sites []models.ImportSiteData) ([]models.ImportURLConflict, error) {
	var conflicts []models.ImportURLConflict
	
	for i, site := range sites {
		var existingSite models.Site
		err := ie.db.Where("url = ?", site.URL).First(&existingSite).Error
		if err == nil {
			// 找到相同URL的站点
			conflicts = append(conflicts, models.ImportURLConflict{
				ImportName:   site.Name,
				ImportURL:    site.URL,
				ExistingID:   existingSite.ID,
				ExistingName: existingSite.Name,
				LineNum:      i + 1,
			})
		} else if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}
	
	return conflicts, nil
}

// detectCategoryConflicts 检测分类冲突
func (ie *importExportServiceImpl) detectCategoryConflicts(sites []models.ImportSiteData) ([]models.ImportCategoryConflict, error) {
	var conflicts []models.ImportCategoryConflict
	categoryCount := make(map[string]int)
	
	// 统计每个分类的站点数量
	for _, site := range sites {
		categoryCount[site.Category]++
	}
	
	// 检查每个分类
	for categoryName, siteCount := range categoryCount {
		var category models.Category
		err := ie.db.Where("name = ?", categoryName).First(&category).Error
		
		if err == gorm.ErrRecordNotFound {
			// 分类不存在，将被创建
			conflicts = append(conflicts, models.ImportCategoryConflict{
				CategoryName:  categoryName,
				WillBeCreated: true,
				SiteCount:     siteCount,
			})
		} else if err != nil {
			return nil, err
		} else {
			// 分类存在，检查是否有潜在冲突
			conflicts = append(conflicts, models.ImportCategoryConflict{
				CategoryName:  categoryName,
				WillBeCreated: false,
				ExistingID:    category.ID,
				SiteCount:     siteCount,
			})
		}
	}
	
	return conflicts, nil
}

// ResolveImportConflicts 解决导入冲突
func (ie *importExportServiceImpl) ResolveImportConflicts(sites []models.ImportSiteData, resolutions map[string]string) ([]models.ImportSiteData, error) {
	resolvedSites := make([]models.ImportSiteData, len(sites))
	copy(resolvedSites, sites)
	
	// 应用冲突解决方案
	for i, site := range resolvedSites {
		key := fmt.Sprintf("%d", i)
		if resolution, exists := resolutions[key]; exists {
			switch resolution {
			case "skip":
				// 标记为跳过（可以通过设置特殊标记）
				resolvedSites[i].Name = ""
			case "rename":
				// 自动重命名
				resolvedSites[i].Name = ie.generateUniqueName(site.Name, site.Category)
			case "update_url":
				// 更新URL（需要在resolutions中提供新URL）
				if newURL, exists := resolutions[key+"_url"]; exists {
					resolvedSites[i].URL = newURL
				}
			case "change_category":
				// 更改分类（需要在resolutions中提供新分类）
				if newCategory, exists := resolutions[key+"_category"]; exists {
					resolvedSites[i].Category = newCategory
				}
			}
		}
	}
	
	// 过滤掉被标记为跳过的站点
	var finalSites []models.ImportSiteData
	for _, site := range resolvedSites {
		if site.Name != "" {
			finalSites = append(finalSites, site)
		}
	}
	
	return finalSites, nil
}

// generateUniqueName 生成唯一的站点名称
func (ie *importExportServiceImpl) generateUniqueName(baseName, category string) string {
	// 查找分类ID
	var categoryModel models.Category
	if err := ie.db.Where("name = ?", category).First(&categoryModel).Error; err != nil {
		return baseName // 如果找不到分类，返回原名称
	}
	
	// 检查名称是否已存在
	for i := 1; i <= 100; i++ { // 最多尝试100次
		testName := fmt.Sprintf("%s (%d)", baseName, i)
		var count int64
		ie.db.Model(&models.Site{}).Where("name = ? AND category_id = ?", testName, categoryModel.ID).Count(&count)
		if count == 0 {
			return testName
		}
	}
	
	// 如果都失败了，使用时间戳
	return fmt.Sprintf("%s (%d)", baseName, time.Now().Unix())
}