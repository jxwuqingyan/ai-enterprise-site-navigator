package services

import (
	"fmt"
	"strings"
	"time"

	"enterprise-site-navigator/internal/cache"
	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"

	"gorm.io/gorm"
)

// SiteService 站点服务接口
type SiteService interface {
	// 基础CRUD操作
	GetAllSites() ([]models.Site, error)
	GetSiteByID(id uint) (*models.Site, error)
	CreateSite(site *models.Site) error
	UpdateSite(id uint, site *models.Site) error
	DeleteSite(id uint) error
	
	// 搜索和过滤功能
	SearchSites(query *models.SearchQuery) ([]models.Site, *models.PaginationMeta, error)
	GetSitesByCategory(categoryID uint) ([]models.Site, error)
	SearchSitesWithFilters(filters *models.SearchFilters) ([]models.Site, *models.PaginationMeta, error)
	GetSitesByMultipleCategories(categoryIDs []uint) ([]models.Site, error)
	
	// 缓存管理
	ClearSearchCache()
	GetSearchCacheStats() map[string]interface{}
	
	// 排序功能
	ReorderSites(orders []models.SiteOrder) error
	
	// 批量操作
	CreateSitesInBatch(sites []models.Site) error
	DeleteSitesInBatch(ids []uint) error
	
	// 状态管理
	ToggleSiteStatus(id uint, isActive bool) error
	GetActiveSites() ([]models.Site, error)
	GetInactiveSites() ([]models.Site, error)
	
	// 统计信息
	GetSiteCount() (int64, error)
	GetActiveSiteCount() (int64, error)
	GetSiteCountByCategory(categoryID uint) (int64, error)
	
	// 日期范围查询
	GetSitesByDateRange(startDate, endDate time.Time) ([]models.Site, error)
	GetRecentlyUpdatedSites(limit int) ([]models.Site, error)
}

// siteServiceImpl 站点服务实现
type siteServiceImpl struct {
	db           *gorm.DB
	cacheManager *cache.CacheManager
	optimizer    *database.QueryOptimizer
}

// NewSiteService 创建新的站点服务实例
func NewSiteService() SiteService {
	return &siteServiceImpl{
		db:           database.DB,
		cacheManager: cache.GetGlobalCacheManager(),
		optimizer:    database.GetGlobalQueryOptimizer(),
	}
}

// NewSiteServiceWithDB 创建带指定数据库的站点服务实例（测试用）
func NewSiteServiceWithDB(db *gorm.DB) SiteService {
	return &siteServiceImpl{
		db:           db,
		cacheManager: cache.NewCacheManager(),
		optimizer:    nil, // 测试时不使用优化器
	}
}

// GetAllSites 获取所有站点（优化版本）
func (s *siteServiceImpl) GetAllSites() ([]models.Site, error) {
	if s.optimizer == nil {
		// 回退到原始查询
		var sites []models.Site
		err := s.db.Preload("Category").
			Order("category_id ASC, `order` ASC, created_at ASC").
			Find(&sites).Error
		return sites, err
	}

	// 使用优化查询
	return s.optimizer.NewOptimizedSiteQuery().
		WithPreload("Category").
		WithOrder("", "").
		Find()
}

// GetSiteByID 根据ID获取站点
func (s *siteServiceImpl) GetSiteByID(id uint) (*models.Site, error) {
	var site models.Site
	
	err := s.db.Preload("Category").First(&site, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("站点不存在")
		}
		return nil, fmt.Errorf("获取站点失败: %v", err)
	}
	
	return &site, nil
}

// CreateSite 创建新站点
func (s *siteServiceImpl) CreateSite(site *models.Site) error {
	// 首先验证站点数据
	if err := ValidateSiteData(site); err != nil {
		return err
	}
	
	// 验证URL格式
	if err := site.ValidateURL(); err != nil {
		return fmt.Errorf("URL验证失败: %v", err)
	}
	
	// 验证分类是否存在
	var category models.Category
	if err := s.db.First(&category, site.CategoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("指定的分类不存在")
		}
		return fmt.Errorf("验证分类失败: %v", err)
	}
	
	// 检查站点名称在同一分类下是否重复
	var existingCount int64
	err := s.db.Model(&models.Site{}).
		Where("name = ? AND category_id = ?", site.Name, site.CategoryID).
		Count(&existingCount).Error
	if err != nil {
		return fmt.Errorf("检查站点名称重复失败: %v", err)
	}
	if existingCount > 0 {
		return fmt.Errorf("同一分类下已存在名称为 '%s' 的站点", site.Name)
	}
	
	// 如果没有设置排序，则设置为该分类下的最大排序值+1
	if site.Order == 0 {
		var maxOrder int
		s.db.Model(&models.Site{}).
			Where("category_id = ?", site.CategoryID).
			Select("COALESCE(MAX(`order`), 0)").
			Scan(&maxOrder)
		site.Order = maxOrder + 1
	}
	
	// 设置默认值
	if site.IsActive == false && site.ID == 0 { // 新创建的站点默认激活
		site.IsActive = true
	}
	
	// 创建站点
	if err := s.db.Create(site).Error; err != nil {
		return fmt.Errorf("创建站点失败: %v", err)
	}
	
	// 清理相关缓存
	s.cacheManager.InvalidateSearchByCategory(site.CategoryID)
	s.cacheManager.InvalidateAllSearch() // 清理所有搜索缓存，因为新站点可能影响全局搜索
	
	// 重新加载站点数据（包含关联的分类信息）
	if err := s.db.Preload("Category").First(site, site.ID).Error; err != nil {
		return fmt.Errorf("重新加载站点数据失败: %v", err)
	}
	
	return nil
}

// UpdateSite 更新站点
func (s *siteServiceImpl) UpdateSite(id uint, site *models.Site) error {
	// 检查站点是否存在
	var existingSite models.Site
	if err := s.db.First(&existingSite, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("站点不存在")
		}
		return fmt.Errorf("查找站点失败: %v", err)
	}
	
	// 验证URL格式
	if err := site.ValidateURL(); err != nil {
		return fmt.Errorf("URL验证失败: %v", err)
	}
	
	// 验证分类是否存在
	var category models.Category
	if err := s.db.First(&category, site.CategoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("指定的分类不存在")
		}
		return fmt.Errorf("验证分类失败: %v", err)
	}
	
	// 检查站点名称在同一分类下是否重复（排除自己）
	var existingCount int64
	err := s.db.Model(&models.Site{}).
		Where("name = ? AND category_id = ? AND id != ?", site.Name, site.CategoryID, id).
		Count(&existingCount).Error
	if err != nil {
		return fmt.Errorf("检查站点名称重复失败: %v", err)
	}
	if existingCount > 0 {
		return fmt.Errorf("同一分类下已存在名称为 '%s' 的站点", site.Name)
	}
	
	// 更新站点信息
	site.ID = id
	site.CreatedAt = existingSite.CreatedAt // 保持原创建时间
	
	if err := s.db.Save(site).Error; err != nil {
		return fmt.Errorf("更新站点失败: %v", err)
	}
	
	// 清理相关缓存
	s.cacheManager.InvalidateSearchByCategory(site.CategoryID)
	s.cacheManager.InvalidateSearchByCategory(existingSite.CategoryID) // 如果分类发生变化，也要清理原分类的缓存
	s.cacheManager.InvalidateAllSearch() // 清理所有搜索缓存
	
	// 重新加载站点数据（包含关联的分类信息）
	if err := s.db.Preload("Category").First(site, site.ID).Error; err != nil {
		return fmt.Errorf("重新加载站点数据失败: %v", err)
	}
	
	return nil
}

// DeleteSite 删除站点
func (s *siteServiceImpl) DeleteSite(id uint) error {
	// 检查站点是否存在
	var site models.Site
	if err := s.db.First(&site, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("站点不存在")
		}
		return fmt.Errorf("查找站点失败: %v", err)
	}
	
	// 软删除站点
	if err := s.db.Delete(&site).Error; err != nil {
		return fmt.Errorf("删除站点失败: %v", err)
	}
	
	// 清理相关缓存
	s.cacheManager.InvalidateSearchByCategory(site.CategoryID)
	s.cacheManager.InvalidateAllSearch() // 清理所有搜索缓存
	
	return nil
}

// SearchSites 搜索站点（带缓存支持，优化版本）
func (s *siteServiceImpl) SearchSites(query *models.SearchQuery) ([]models.Site, *models.PaginationMeta, error) {
	// 尝试从缓存获取结果
	if sites, meta, found := s.cacheManager.GetSearchResults(query); found {
		return sites, meta, nil
	}

	var sites []models.Site
	var total int64
	
	if s.optimizer != nil {
		// 使用优化查询
		optimizedQuery := s.optimizer.NewOptimizedSiteQuery().
			WithPreload("Category").
			WithSearch(query.Query).
			WithCategory(query.CategoryID)
		
		if query.OnlyActive {
			optimizedQuery = optimizedQuery.WithActive(true)
		}
		
		// 获取总数和数据
		var err error
		sites, total, err = optimizedQuery.
			WithPagination(query.GetLimit(), query.GetOffset()).
			WithOrder("", "").
			FindWithCount()
		
		if err != nil {
			return nil, nil, fmt.Errorf("搜索站点失败: %v", err)
		}
	} else {
		// 回退到原始查询逻辑
		db := s.db.Model(&models.Site{}).Preload("Category")
		
		if query.Query != "" {
			searchTerm := "%" + strings.ToLower(query.Query) + "%"
			db = db.Where(
				"LOWER(sites.name) LIKE ? OR LOWER(sites.description) LIKE ? OR LOWER(sites.url) LIKE ?",
				searchTerm, searchTerm, searchTerm,
			).Or(
				"sites.category_id IN (SELECT id FROM categories WHERE LOWER(name) LIKE ?)",
				searchTerm,
			)
		}
		
		if query.CategoryID > 0 {
			db = db.Where("sites.category_id = ?", query.CategoryID)
		}
		
		if query.OnlyActive {
			db = db.Where("sites.is_active = true")
		}
		
		if err := db.Count(&total).Error; err != nil {
			return nil, nil, fmt.Errorf("统计搜索结果失败: %v", err)
		}
		
		limit := query.GetLimit()
		offset := query.GetOffset()
		
		err := db.Order("sites.category_id ASC, sites.`order` ASC, sites.created_at ASC").
			Limit(limit).
			Offset(offset).
			Find(&sites).Error
		
		if err != nil {
			return nil, nil, fmt.Errorf("搜索站点失败: %v", err)
		}
	}
	
	// 构建分页元数据
	limit := query.GetLimit()
	offset := query.GetOffset()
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
		To:          offset + len(sites),
	}
	
	if total == 0 {
		meta.From = 0
		meta.To = 0
	}
	
	// 将结果缓存
	s.cacheManager.SetSearchResults(query, sites, meta)
	
	return sites, meta, nil
}

// GetSitesByCategory 根据分类获取站点
func (s *siteServiceImpl) GetSitesByCategory(categoryID uint) ([]models.Site, error) {
	var sites []models.Site
	
	// 验证分类是否存在
	var category models.Category
	if err := s.db.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("分类不存在")
		}
		return nil, fmt.Errorf("验证分类失败: %v", err)
	}
	
	err := s.db.Preload("Category").
		Where("category_id = ?", categoryID).
		Order("`order` ASC, created_at ASC").
		Find(&sites).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取分类站点失败: %v", err)
	}
	
	return sites, nil
}

// ReorderSites 重新排序站点
func (s *siteServiceImpl) ReorderSites(orders []models.SiteOrder) error {
	if len(orders) == 0 {
		return fmt.Errorf("排序列表不能为空")
	}
	
	// 开始事务
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 更新每个站点的排序
	for _, order := range orders {
		// 检查站点是否存在
		var site models.Site
		if err := tx.First(&site, order.ID).Error; err != nil {
			tx.Rollback()
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("站点 ID %d 不存在", order.ID)
			}
			return fmt.Errorf("查找站点失败: %v", err)
		}
		
		// 更新排序
		if err := tx.Model(&site).Update("order", order.Order).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("更新站点排序失败: %v", err)
		}
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交排序更新失败: %v", err)
	}
	
	// 清理所有搜索缓存，因为排序变化会影响搜索结果
	s.cacheManager.InvalidateAllSearch()
	
	return nil
}

// CreateSitesInBatch 批量创建站点（优化版本）
func (s *siteServiceImpl) CreateSitesInBatch(sites []models.Site) error {
	if len(sites) == 0 {
		return fmt.Errorf("站点列表不能为空")
	}
	
	// 使用优化的批量操作
	if s.optimizer != nil {
		return s.optimizer.NewBatchOperations().BatchCreateSites(sites, 50)
	}
	
	// 回退到原始实现
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 验证每个站点
	for i := range sites {
		site := &sites[i]
		
		if err := site.ValidateURL(); err != nil {
			tx.Rollback()
			return fmt.Errorf("站点 '%s' URL验证失败: %v", site.Name, err)
		}
		
		var category models.Category
		if err := tx.First(&category, site.CategoryID).Error; err != nil {
			tx.Rollback()
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("站点 '%s' 指定的分类不存在", site.Name)
			}
			return fmt.Errorf("验证分类失败: %v", err)
		}
		
		if site.IsActive == false && site.ID == 0 {
			site.IsActive = true
		}
		
		if site.Order == 0 {
			var maxOrder int
			tx.Model(&models.Site{}).
				Where("category_id = ?", site.CategoryID).
				Select("COALESCE(MAX(`order`), 0)").
				Scan(&maxOrder)
			site.Order = maxOrder + 1
		}
	}
	
	if err := tx.Create(&sites).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("批量创建站点失败: %v", err)
	}
	
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交批量创建失败: %v", err)
	}
	
	return nil
}

// DeleteSitesInBatch 批量删除站点
func (s *siteServiceImpl) DeleteSitesInBatch(ids []uint) error {
	if len(ids) == 0 {
		return fmt.Errorf("站点ID列表不能为空")
	}
	
	// 检查所有站点是否存在
	var existingCount int64
	if err := s.db.Model(&models.Site{}).Where("id IN ?", ids).Count(&existingCount).Error; err != nil {
		return fmt.Errorf("检查站点存在性失败: %v", err)
	}
	
	if int(existingCount) != len(ids) {
		return fmt.Errorf("部分站点不存在，无法批量删除")
	}
	
	// 批量软删除
	if err := s.db.Where("id IN ?", ids).Delete(&models.Site{}).Error; err != nil {
		return fmt.Errorf("批量删除站点失败: %v", err)
	}
	
	return nil
}

// ToggleSiteStatus 切换站点状态
func (s *siteServiceImpl) ToggleSiteStatus(id uint, isActive bool) error {
	// 检查站点是否存在
	var site models.Site
	if err := s.db.First(&site, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("站点不存在")
		}
		return fmt.Errorf("查找站点失败: %v", err)
	}
	
	// 更新状态
	if err := s.db.Model(&site).Update("is_active", isActive).Error; err != nil {
		return fmt.Errorf("更新站点状态失败: %v", err)
	}
	
	return nil
}

// GetActiveSites 获取所有激活的站点
func (s *siteServiceImpl) GetActiveSites() ([]models.Site, error) {
	var sites []models.Site
	
	err := s.db.Preload("Category").
		Where("is_active = true").
		Order("category_id ASC, `order` ASC, created_at ASC").
		Find(&sites).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取激活站点失败: %v", err)
	}
	
	return sites, nil
}

// GetInactiveSites 获取所有未激活的站点
func (s *siteServiceImpl) GetInactiveSites() ([]models.Site, error) {
	var sites []models.Site
	
	err := s.db.Preload("Category").
		Where("is_active = false").
		Order("category_id ASC, `order` ASC, created_at ASC").
		Find(&sites).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取未激活站点失败: %v", err)
	}
	
	return sites, nil
}

// GetSiteCount 获取站点总数
func (s *siteServiceImpl) GetSiteCount() (int64, error) {
	var count int64
	
	if err := s.db.Model(&models.Site{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计站点总数失败: %v", err)
	}
	
	return count, nil
}

// GetActiveSiteCount 获取激活站点数量
func (s *siteServiceImpl) GetActiveSiteCount() (int64, error) {
	var count int64
	
	if err := s.db.Model(&models.Site{}).Where("is_active = ?", true).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计激活站点数量失败: %v", err)
	}
	
	return count, nil
}

// GetSiteCountByCategory 根据分类获取站点数量
func (s *siteServiceImpl) GetSiteCountByCategory(categoryID uint) (int64, error) {
	var count int64
	
	// 验证分类是否存在
	var category models.Category
	if err := s.db.First(&category, categoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, fmt.Errorf("分类不存在")
		}
		return 0, fmt.Errorf("验证分类失败: %v", err)
	}
	
	if err := s.db.Model(&models.Site{}).Where("category_id = ?", categoryID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计分类站点数量失败: %v", err)
	}
	
	return count, nil
}

// ValidateSiteData 验证站点数据完整性
func ValidateSiteData(site *models.Site) error {
	if site == nil {
		return fmt.Errorf("站点数据不能为空")
	}
	
	// 验证必需字段
	if strings.TrimSpace(site.Name) == "" {
		return fmt.Errorf("站点名称不能为空")
	}
	
	if len(site.Name) > 100 {
		return fmt.Errorf("站点名称长度不能超过100个字符")
	}
	
	if strings.TrimSpace(site.URL) == "" {
		return fmt.Errorf("站点URL不能为空")
	}
	
	if site.CategoryID == 0 {
		return fmt.Errorf("必须指定站点分类")
	}
	
	// 验证描述长度
	if len(site.Description) > 500 {
		return fmt.Errorf("站点描述长度不能超过500个字符")
	}
	
	// 验证URL格式
	if err := site.ValidateURL(); err != nil {
		return err
	}
	
	return nil
}

// SearchSitesAdvanced 高级搜索功能
func (s *siteServiceImpl) SearchSitesAdvanced(searchTerm string, categoryIDs []uint, isActive *bool, orderBy string, orderDirection string) ([]models.Site, error) {
	var sites []models.Site
	
	// 构建查询
	db := s.db.Model(&models.Site{}).Preload("Category")
	
	// 添加搜索条件
	if searchTerm != "" {
		searchPattern := "%" + strings.ToLower(searchTerm) + "%"
		db = db.Where(
			"LOWER(sites.name) LIKE ? OR LOWER(sites.description) LIKE ? OR LOWER(sites.url) LIKE ?",
			searchPattern, searchPattern, searchPattern,
		).Or(
			"sites.category_id IN (SELECT id FROM categories WHERE LOWER(name) LIKE ?)",
			searchPattern,
		)
	}
	
	// 添加分类过滤
	if len(categoryIDs) > 0 {
		db = db.Where("sites.category_id IN ?", categoryIDs)
	}
	
	// 添加状态过滤
	if isActive != nil {
		db = db.Where("sites.is_active = ?", *isActive)
	}
	
	// 添加排序
	orderClause := "sites.category_id ASC, sites.`order` ASC, sites.created_at ASC"
	if orderBy != "" {
		direction := "ASC"
		if strings.ToUpper(orderDirection) == "DESC" {
			direction = "DESC"
		}
		
		switch orderBy {
		case "name":
			orderClause = fmt.Sprintf("sites.name %s", direction)
		case "created_at":
			orderClause = fmt.Sprintf("sites.created_at %s", direction)
		case "updated_at":
			orderClause = fmt.Sprintf("sites.updated_at %s", direction)
		case "order":
			orderClause = fmt.Sprintf("sites.`order` %s", direction)
		}
	}
	
	// 执行查询
	err := db.Order(orderClause).Find(&sites).Error
	if err != nil {
		return nil, fmt.Errorf("高级搜索失败: %v", err)
	}
	
	return sites, nil
}

// GetSitesByDateRange 根据日期范围获取站点
func (s *siteServiceImpl) GetSitesByDateRange(startDate, endDate time.Time) ([]models.Site, error) {
	var sites []models.Site
	
	err := s.db.Preload("Category").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Order("created_at DESC").
		Find(&sites).Error
	
	if err != nil {
		return nil, fmt.Errorf("根据日期范围获取站点失败: %v", err)
	}
	
	return sites, nil
}

// GetRecentlyUpdatedSites 获取最近更新的站点
func (s *siteServiceImpl) GetRecentlyUpdatedSites(limit int) ([]models.Site, error) {
	var sites []models.Site
	
	if limit <= 0 {
		limit = 10
	}
	
	err := s.db.Preload("Category").
		Order("updated_at DESC").
		Limit(limit).
		Find(&sites).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取最近更新站点失败: %v", err)
	}
	
	return sites, nil
}
// SearchSitesWithFilters 使用高级过滤器搜索站点
func (s *siteServiceImpl) SearchSitesWithFilters(filters *models.SearchFilters) ([]models.Site, *models.PaginationMeta, error) {
	var sites []models.Site
	var total int64
	
	// 构建查询
	db := s.db.Model(&models.Site{}).Preload("Category")
	
	// 添加搜索条件
	if filters.Query != "" {
		searchTerm := "%" + strings.ToLower(filters.Query) + "%"
		db = db.Where(
			"LOWER(sites.name) LIKE ? OR LOWER(sites.description) LIKE ? OR LOWER(sites.url) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		).Or(
			"sites.category_id IN (SELECT id FROM categories WHERE LOWER(name) LIKE ?)",
			searchTerm,
		)
	}
	
	// 添加分类过滤
	if len(filters.CategoryIDs) > 0 {
		db = db.Where("sites.category_id IN ?", filters.CategoryIDs)
	}
	
	// 添加状态过滤
	if filters.IsActive != nil {
		db = db.Where("sites.is_active = ?", *filters.IsActive)
	}
	
	// 添加创建时间过滤
	if filters.CreatedAfter != nil {
		db = db.Where("sites.created_at >= ?", *filters.CreatedAfter)
	}
	if filters.CreatedBefore != nil {
		db = db.Where("sites.created_at <= ?", *filters.CreatedBefore)
	}
	
	// 添加更新时间过滤
	if filters.UpdatedAfter != nil {
		db = db.Where("sites.updated_at >= ?", *filters.UpdatedAfter)
	}
	if filters.UpdatedBefore != nil {
		db = db.Where("sites.updated_at <= ?", *filters.UpdatedBefore)
	}
	
	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, nil, fmt.Errorf("统计搜索结果失败: %v", err)
	}
	
	// 应用排序
	orderBy := filters.GetOrderBy()
	orderDir := filters.GetOrderDir()
	
	var orderClause string
	switch orderBy {
	case "name":
		orderClause = fmt.Sprintf("sites.name %s", strings.ToUpper(orderDir))
	case "created_at":
		orderClause = fmt.Sprintf("sites.created_at %s", strings.ToUpper(orderDir))
	case "updated_at":
		orderClause = fmt.Sprintf("sites.updated_at %s", strings.ToUpper(orderDir))
	case "order":
		orderClause = fmt.Sprintf("sites.`order` %s, sites.created_at ASC", strings.ToUpper(orderDir))
	default:
		orderClause = "sites.category_id ASC, sites.`order` ASC, sites.created_at ASC"
	}
	
	// 应用分页
	limit := filters.GetLimit()
	offset := filters.GetOffset()
	
	// 获取数据
	err := db.Order(orderClause).
		Limit(limit).
		Offset(offset).
		Find(&sites).Error
	
	if err != nil {
		return nil, nil, fmt.Errorf("搜索站点失败: %v", err)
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
		To:          offset + len(sites),
	}
	
	if total == 0 {
		meta.From = 0
		meta.To = 0
	}
	
	return sites, meta, nil
}

// GetSitesByMultipleCategories 根据多个分类ID获取站点
func (s *siteServiceImpl) GetSitesByMultipleCategories(categoryIDs []uint) ([]models.Site, error) {
	if len(categoryIDs) == 0 {
		return []models.Site{}, nil
	}
	
	var sites []models.Site
	
	// 验证分类是否存在
	var categoryCount int64
	if err := s.db.Model(&models.Category{}).Where("id IN ?", categoryIDs).Count(&categoryCount).Error; err != nil {
		return nil, fmt.Errorf("验证分类失败: %v", err)
	}
	
	if int(categoryCount) != len(categoryIDs) {
		return nil, fmt.Errorf("部分分类不存在")
	}
	
	err := s.db.Preload("Category").
		Where("category_id IN ?", categoryIDs).
		Order("category_id ASC, `order` ASC, created_at ASC").
		Find(&sites).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取多分类站点失败: %v", err)
	}
	
	return sites, nil
}

// GetSitesWithAdvancedSearch 高级搜索功能（支持更复杂的查询条件）
func (s *siteServiceImpl) GetSitesWithAdvancedSearch(searchOptions map[string]interface{}) ([]models.Site, error) {
	var sites []models.Site
	
	// 构建查询
	db := s.db.Model(&models.Site{}).Preload("Category")
	
	// 处理各种搜索选项
	if query, ok := searchOptions["query"].(string); ok && query != "" {
		searchTerm := "%" + strings.ToLower(query) + "%"
		db = db.Where(
			"LOWER(sites.name) LIKE ? OR LOWER(sites.description) LIKE ? OR LOWER(sites.url) LIKE ?",
			searchTerm, searchTerm, searchTerm,
		)
	}
	
	if categoryIDs, ok := searchOptions["category_ids"].([]uint); ok && len(categoryIDs) > 0 {
		db = db.Where("sites.category_id IN ?", categoryIDs)
	}
	
	if isActive, ok := searchOptions["is_active"].(bool); ok {
		db = db.Where("sites.is_active = ?", isActive)
	}
	
	if minOrder, ok := searchOptions["min_order"].(int); ok {
		db = db.Where("sites.`order` >= ?", minOrder)
	}
	
	if maxOrder, ok := searchOptions["max_order"].(int); ok {
		db = db.Where("sites.`order` <= ?", maxOrder)
	}
	
	// 应用排序
	orderBy := "sites.category_id ASC, sites.`order` ASC, sites.created_at ASC"
	if customOrder, ok := searchOptions["order_by"].(string); ok && customOrder != "" {
		orderBy = customOrder
	}
	
	// 执行查询
	err := db.Order(orderBy).Find(&sites).Error
	if err != nil {
		return nil, fmt.Errorf("高级搜索失败: %v", err)
	}
	
	return sites, nil
}

// GetSitesBySearchCriteria 根据搜索条件获取站点（支持缓存）
func (s *siteServiceImpl) GetSitesBySearchCriteria(criteria map[string]interface{}) ([]models.Site, error) {
	// 这个方法可以用于更灵活的搜索，支持动态条件
	var sites []models.Site
	
	db := s.db.Model(&models.Site{}).Preload("Category")
	
	// 动态构建查询条件
	for key, value := range criteria {
		switch key {
		case "name_contains":
			if str, ok := value.(string); ok && str != "" {
				db = db.Where("LOWER(sites.name) LIKE ?", "%"+strings.ToLower(str)+"%")
			}
		case "url_contains":
			if str, ok := value.(string); ok && str != "" {
				db = db.Where("LOWER(sites.url) LIKE ?", "%"+strings.ToLower(str)+"%")
			}
		case "description_contains":
			if str, ok := value.(string); ok && str != "" {
				db = db.Where("LOWER(sites.description) LIKE ?", "%"+strings.ToLower(str)+"%")
			}
		case "category_id":
			if id, ok := value.(uint); ok && id > 0 {
				db = db.Where("sites.category_id = ?", id)
			}
		case "category_ids":
			if ids, ok := value.([]uint); ok && len(ids) > 0 {
				db = db.Where("sites.category_id IN ?", ids)
			}
		case "is_active":
			if active, ok := value.(bool); ok {
				db = db.Where("sites.is_active = ?", active)
			}
		case "created_after":
			if date, ok := value.(time.Time); ok {
				db = db.Where("sites.created_at >= ?", date)
			}
		case "created_before":
			if date, ok := value.(time.Time); ok {
				db = db.Where("sites.created_at <= ?", date)
			}
		}
	}
	
	// 默认排序
	db = db.Order("sites.category_id ASC, sites.`order` ASC, sites.created_at ASC")
	
	err := db.Find(&sites).Error
	if err != nil {
		return nil, fmt.Errorf("根据搜索条件获取站点失败: %v", err)
	}
	
	return sites, nil
}

// ClearSearchCache 清理搜索缓存
func (s *siteServiceImpl) ClearSearchCache() {
	s.cacheManager.InvalidateAllSearch()
}

// GetSearchCacheStats 获取搜索缓存统计信息
func (s *siteServiceImpl) GetSearchCacheStats() map[string]interface{} {
	return s.cacheManager.GetSearchCacheStats()
}