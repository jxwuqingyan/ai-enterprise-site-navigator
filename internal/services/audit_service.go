package services

import (
	"encoding/json"
	"fmt"
	"time"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"

	"gorm.io/gorm"
)

// AuditService 审计日志服务接口
type AuditService interface {
	// 记录审计日志
	LogAction(action, resource string, resourceID uint, details interface{}, ip, userAgent string) error
	LogSiteAction(action string, site *models.Site, ip, userAgent string) error
	LogCategoryAction(action string, category *models.Category, ip, userAgent string) error
	LogAuthAction(action, details, ip, userAgent string) error
	
	// 查询审计日志
	GetAuditLogs(limit, offset int) ([]models.AuditLog, *models.PaginationMeta, error)
	GetAuditLogsByResource(resource string, resourceID uint, limit, offset int) ([]models.AuditLog, error)
	GetAuditLogsByAction(action string, limit, offset int) ([]models.AuditLog, error)
	GetAuditLogsByDateRange(startDate, endDate time.Time, limit, offset int) ([]models.AuditLog, error)
	GetRecentAuditLogs(limit int) ([]models.AuditLog, error)
	SearchAuditLogs(searchTerm string, action, resource string, startDate, endDate *time.Time, limit, offset int) ([]models.AuditLog, *models.PaginationMeta, error)
	GetAuditLogsByIP(ip string, limit, offset int) ([]models.AuditLog, error)
	
	// 统计信息
	GetAuditLogCount() (int64, error)
	GetAuditLogCountByAction(action string) (int64, error)
	GetAuditLogCountByResource(resource string) (int64, error)
	GetAuditLogStats() (map[string]interface{}, error)
	
	// 清理功能
	CleanupOldLogs(olderThan time.Time) (int64, error)
}

// auditServiceImpl 审计日志服务实现
type auditServiceImpl struct {
	db *gorm.DB
}

// NewAuditService 创建新的审计日志服务实例
func NewAuditService() AuditService {
	return &auditServiceImpl{
		db: database.DB,
	}
}

// LogAction 记录通用审计日志
func (a *auditServiceImpl) LogAction(action, resource string, resourceID uint, details interface{}, ip, userAgent string) error {
	// 如果数据库未初始化，跳过审计日志记录（通常在测试环境中）
	if a.db == nil {
		return nil
	}
	
	// 将详情转换为JSON字符串
	var detailsJSON string
	if details != nil {
		detailsBytes, err := json.Marshal(details)
		if err != nil {
			return fmt.Errorf("序列化审计日志详情失败: %v", err)
		}
		detailsJSON = string(detailsBytes)
	}
	
	// 创建审计日志记录
	auditLog := models.AuditLog{
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Details:    detailsJSON,
		IP:         ip,
		UserAgent:  userAgent,
		CreatedAt:  time.Now(),
	}
	
	// 保存到数据库
	if err := a.db.Create(&auditLog).Error; err != nil {
		return fmt.Errorf("保存审计日志失败: %v", err)
	}
	
	return nil
}

// LogSiteAction 记录站点相关的审计日志
func (a *auditServiceImpl) LogSiteAction(action string, site *models.Site, ip, userAgent string) error {
	if site == nil {
		return fmt.Errorf("站点信息不能为空")
	}
	
	// 构建详情信息
	details := map[string]interface{}{
		"site_id":     site.ID,
		"site_name":   site.Name,
		"site_url":    site.URL,
		"category_id": site.CategoryID,
		"is_active":   site.IsActive,
	}
	
	// 根据操作类型添加额外信息
	switch action {
	case models.AuditActionCreate:
		details["description"] = site.Description
		details["order"] = site.Order
	case models.AuditActionUpdate:
		details["description"] = site.Description
		details["order"] = site.Order
		details["updated_at"] = site.UpdatedAt
	case models.AuditActionDelete:
		details["deleted_at"] = time.Now()
	}
	
	return a.LogAction(action, models.AuditResourceSite, site.ID, details, ip, userAgent)
}

// LogCategoryAction 记录分类相关的审计日志
func (a *auditServiceImpl) LogCategoryAction(action string, category *models.Category, ip, userAgent string) error {
	if category == nil {
		return fmt.Errorf("分类信息不能为空")
	}
	
	// 构建详情信息
	details := map[string]interface{}{
		"category_id":   category.ID,
		"category_name": category.Name,
		"color":         category.Color,
		"icon":          category.Icon,
		"is_default":    category.IsDefault,
		"order":         category.Order,
	}
	
	// 根据操作类型添加额外信息
	switch action {
	case models.AuditActionUpdate:
		details["updated_at"] = category.UpdatedAt
	case models.AuditActionDelete:
		details["deleted_at"] = time.Now()
		// 如果删除分类，记录受影响的站点数量
		var siteCount int64
		a.db.Model(&models.Site{}).Where("category_id = ?", category.ID).Count(&siteCount)
		details["affected_sites"] = siteCount
	}
	
	return a.LogAction(action, models.AuditResourceCategory, category.ID, details, ip, userAgent)
}

// LogAuthAction 记录认证相关的审计日志
func (a *auditServiceImpl) LogAuthAction(action, details, ip, userAgent string) error {
	authDetails := map[string]interface{}{
		"action_details": details,
		"timestamp":      time.Now(),
	}
	
	return a.LogAction(action, models.AuditResourceAuth, 0, authDetails, ip, userAgent)
}

// GetAuditLogs 获取审计日志列表（分页）
func (a *auditServiceImpl) GetAuditLogs(limit, offset int) ([]models.AuditLog, *models.PaginationMeta, error) {
	var logs []models.AuditLog
	var total int64
	
	// 设置默认限制
	if limit <= 0 {
		limit = 20 // 默认分页限制
	}
	if limit > 100 {
		limit = 100 // 最大分页限制
	}
	if offset < 0 {
		offset = 0
	}
	
	// 获取总数
	if err := a.db.Model(&models.AuditLog{}).Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("统计审计日志总数失败: %v", err)
	}
	
	// 获取数据
	err := a.db.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	
	if err != nil {
		return nil, nil, fmt.Errorf("获取审计日志失败: %v", err)
	}
	
	// 构建分页元数据
	currentPage := (offset / limit) + 1
	lastPage := int((total + int64(limit) - 1) / int64(limit))
	if lastPage == 0 {
		lastPage = 1
	}
	
	meta := &models.PaginationMeta{
		Total:       total,
		PerPage:     limit,
		CurrentPage: currentPage,
		LastPage:    lastPage,
		From:        offset + 1,
		To:          offset + len(logs),
	}
	
	if total == 0 {
		meta.From = 0
		meta.To = 0
	}
	
	return logs, meta, nil
}

// GetAuditLogsByResource 根据资源类型和ID获取审计日志
func (a *auditServiceImpl) GetAuditLogsByResource(resource string, resourceID uint, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	
	// 设置默认限制
	if limit <= 0 {
		limit = 20 // 默认分页限制
	}
	if limit > 100 {
		limit = 100 // 最大分页限制
	}
	if offset < 0 {
		offset = 0
	}
	
	query := a.db.Where("resource = ?", resource)
	if resourceID > 0 {
		query = query.Where("resource_id = ?", resourceID)
	}
	
	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	
	if err != nil {
		return nil, fmt.Errorf("根据资源获取审计日志失败: %v", err)
	}
	
	return logs, nil
}

// GetAuditLogsByAction 根据操作类型获取审计日志
func (a *auditServiceImpl) GetAuditLogsByAction(action string, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	
	// 设置默认限制
	if limit <= 0 {
		limit = 20 // 默认分页限制
	}
	if limit > 100 {
		limit = 100 // 最大分页限制
	}
	if offset < 0 {
		offset = 0
	}
	
	err := a.db.Where("action = ?", action).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	
	if err != nil {
		return nil, fmt.Errorf("根据操作类型获取审计日志失败: %v", err)
	}
	
	return logs, nil
}

// GetAuditLogsByDateRange 根据日期范围获取审计日志
func (a *auditServiceImpl) GetAuditLogsByDateRange(startDate, endDate time.Time, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	
	// 设置默认限制
	if limit <= 0 {
		limit = 20 // 默认分页限制
	}
	if limit > 100 {
		limit = 100 // 最大分页限制
	}
	if offset < 0 {
		offset = 0
	}
	
	err := a.db.Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	
	if err != nil {
		return nil, fmt.Errorf("根据日期范围获取审计日志失败: %v", err)
	}
	
	return logs, nil
}

// GetRecentAuditLogs 获取最近的审计日志
func (a *auditServiceImpl) GetRecentAuditLogs(limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	
	err := a.db.Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取最近审计日志失败: %v", err)
	}
	
	return logs, nil
}

// GetAuditLogCount 获取审计日志总数
func (a *auditServiceImpl) GetAuditLogCount() (int64, error) {
	var count int64
	
	if err := a.db.Model(&models.AuditLog{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计审计日志总数失败: %v", err)
	}
	
	return count, nil
}

// GetAuditLogCountByAction 根据操作类型统计审计日志数量
func (a *auditServiceImpl) GetAuditLogCountByAction(action string) (int64, error) {
	var count int64
	
	if err := a.db.Model(&models.AuditLog{}).Where("action = ?", action).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("根据操作类型统计审计日志失败: %v", err)
	}
	
	return count, nil
}

// GetAuditLogCountByResource 根据资源类型统计审计日志数量
func (a *auditServiceImpl) GetAuditLogCountByResource(resource string) (int64, error) {
	var count int64
	
	if err := a.db.Model(&models.AuditLog{}).Where("resource = ?", resource).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("根据资源类型统计审计日志失败: %v", err)
	}
	
	return count, nil
}

// CleanupOldLogs 清理旧的审计日志
func (a *auditServiceImpl) CleanupOldLogs(olderThan time.Time) (int64, error) {
	// 统计要删除的记录数
	var count int64
	if err := a.db.Model(&models.AuditLog{}).Where("created_at < ?", olderThan).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计待清理日志数量失败: %v", err)
	}
	
	// 删除旧记录
	result := a.db.Where("created_at < ?", olderThan).Delete(&models.AuditLog{})
	if result.Error != nil {
		return 0, fmt.Errorf("清理旧审计日志失败: %v", result.Error)
	}
	
	return result.RowsAffected, nil
}

// GetAuditLogStats 获取审计日志统计信息
func (a *auditServiceImpl) GetAuditLogStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 总数统计
	var totalCount int64
	if err := a.db.Model(&models.AuditLog{}).Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("统计总数失败: %v", err)
	}
	stats["total"] = totalCount
	
	// 按操作类型统计
	type ActionStat struct {
		Action string `json:"action"`
		Count  int64  `json:"count"`
	}
	var actionStats []ActionStat
	if err := a.db.Model(&models.AuditLog{}).
		Select("action, COUNT(*) as count").
		Group("action").
		Find(&actionStats).Error; err != nil {
		return nil, fmt.Errorf("按操作类型统计失败: %v", err)
	}
	
	actionMap := make(map[string]int64)
	for _, stat := range actionStats {
		actionMap[stat.Action] = stat.Count
	}
	stats["by_action"] = actionMap
	
	// 按资源类型统计
	type ResourceStat struct {
		Resource string `json:"resource"`
		Count    int64  `json:"count"`
	}
	var resourceStats []ResourceStat
	if err := a.db.Model(&models.AuditLog{}).
		Select("resource, COUNT(*) as count").
		Group("resource").
		Find(&resourceStats).Error; err != nil {
		return nil, fmt.Errorf("按资源类型统计失败: %v", err)
	}
	
	resourceMap := make(map[string]int64)
	for _, stat := range resourceStats {
		resourceMap[stat.Resource] = stat.Count
	}
	stats["by_resource"] = resourceMap
	
	// 最近24小时统计
	var recentCount int64
	if err := a.db.Model(&models.AuditLog{}).
		Where("created_at > ?", time.Now().Add(-24*time.Hour)).
		Count(&recentCount).Error; err != nil {
		return nil, fmt.Errorf("统计最近24小时日志失败: %v", err)
	}
	stats["recent_24h"] = recentCount
	
	// 最近7天统计
	var weekCount int64
	if err := a.db.Model(&models.AuditLog{}).
		Where("created_at > ?", time.Now().Add(-7*24*time.Hour)).
		Count(&weekCount).Error; err != nil {
		return nil, fmt.Errorf("统计最近7天日志失败: %v", err)
	}
	stats["recent_7d"] = weekCount
	
	return stats, nil
}

// SearchAuditLogs 搜索审计日志
func (a *auditServiceImpl) SearchAuditLogs(searchTerm string, action, resource string, startDate, endDate *time.Time, limit, offset int) ([]models.AuditLog, *models.PaginationMeta, error) {
	var logs []models.AuditLog
	var total int64
	
	// 设置默认限制
	if limit <= 0 {
		limit = 20 // 默认分页限制
	}
	if limit > 100 {
		limit = 100 // 最大分页限制
	}
	if offset < 0 {
		offset = 0
	}
	
	// 构建查询
	query := a.db.Model(&models.AuditLog{})
	
	// 添加搜索条件
	if searchTerm != "" {
		searchPattern := "%" + searchTerm + "%"
		query = query.Where("details LIKE ? OR ip LIKE ?", searchPattern, searchPattern)
	}
	
	// 添加操作类型过滤
	if action != "" {
		query = query.Where("action = ?", action)
	}
	
	// 添加资源类型过滤
	if resource != "" {
		query = query.Where("resource = ?", resource)
	}
	
	// 添加日期范围过滤
	if startDate != nil && endDate != nil {
		query = query.Where("created_at BETWEEN ? AND ?", *startDate, *endDate)
	} else if startDate != nil {
		query = query.Where("created_at >= ?", *startDate)
	} else if endDate != nil {
		query = query.Where("created_at <= ?", *endDate)
	}
	
	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("统计搜索结果总数失败: %v", err)
	}
	
	// 获取数据
	err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	
	if err != nil {
		return nil, nil, fmt.Errorf("搜索审计日志失败: %v", err)
	}
	
	// 构建分页元数据
	currentPage := (offset / limit) + 1
	lastPage := int((total + int64(limit) - 1) / int64(limit))
	if lastPage == 0 {
		lastPage = 1
	}
	
	meta := &models.PaginationMeta{
		Total:       total,
		PerPage:     limit,
		CurrentPage: currentPage,
		LastPage:    lastPage,
		From:        offset + 1,
		To:          offset + len(logs),
	}
	
	if total == 0 {
		meta.From = 0
		meta.To = 0
	}
	
	return logs, meta, nil
}

// GetAuditLogsByIP 根据IP地址获取审计日志
func (a *auditServiceImpl) GetAuditLogsByIP(ip string, limit, offset int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	
	// 设置默认限制
	if limit <= 0 {
		limit = 20 // 默认分页限制
	}
	if limit > 100 {
		limit = 100 // 最大分页限制
	}
	if offset < 0 {
		offset = 0
	}
	
	err := a.db.Where("ip = ?", ip).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	
	if err != nil {
		return nil, fmt.Errorf("根据IP获取审计日志失败: %v", err)
	}
	
	return logs, nil
}