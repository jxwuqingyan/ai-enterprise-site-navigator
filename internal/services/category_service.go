package services

import (
	"fmt"
	"strings"

	"enterprise-site-navigator/internal/cache"
	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"

	"gorm.io/gorm"
)

// CategoryService 分类服务接口
type CategoryService interface {
	// 基础CRUD操作
	GetAllCategories() ([]models.Category, error)
	GetCategoryByID(id uint) (*models.Category, error)
	CreateCategory(category *models.Category) error
	UpdateCategory(id uint, category *models.Category) error
	DeleteCategory(id uint) error
	
	// 分类管理功能
	GetCategoriesWithSites() ([]models.Category, error)
	GetDefaultCategory() (*models.Category, error)
	SetDefaultCategory(id uint) error
	GetCategoryWithSites(id uint) (*models.Category, error)
	SearchCategories(searchTerm string) ([]models.Category, error)
	GetCategoriesWithActiveSitesOnly() ([]models.Category, error)
	GetCategoriesByIDs(ids []uint) ([]models.Category, error)
	
	// 排序功能
	ReorderCategories(orders []models.CategoryOrder) error
	UpdateCategoryOrder(id uint, order int) error
	
	// 验证功能
	ValidateCategoryName(name string, excludeID uint) error
	
	// 统计信息
	GetCategoryCount() (int64, error)
	GetCategoryStats() (map[uint]int64, error)
}

// categoryServiceImpl 分类服务实现
type categoryServiceImpl struct {
	db           *gorm.DB
	cacheManager *cache.CacheManager
}

// NewCategoryService 创建新的分类服务实例
func NewCategoryService() CategoryService {
	return &categoryServiceImpl{
		db:           database.DB,
		cacheManager: cache.GetGlobalCacheManager(),
	}
}

// NewCategoryServiceWithDB 创建带指定数据库的分类服务实例（测试用）
func NewCategoryServiceWithDB(db *gorm.DB) CategoryService {
	return &categoryServiceImpl{
		db:           db,
		cacheManager: cache.NewCacheManager(),
	}
}

// GetAllCategories 获取所有分类
func (c *categoryServiceImpl) GetAllCategories() ([]models.Category, error) {
	var categories []models.Category
	
	err := c.db.Order("`order` ASC, created_at ASC").Find(&categories).Error
	if err != nil {
		return nil, fmt.Errorf("获取分类列表失败: %v", err)
	}
	
	return categories, nil
}

// GetCategoryByID 根据ID获取分类
func (c *categoryServiceImpl) GetCategoryByID(id uint) (*models.Category, error) {
	var category models.Category
	
	err := c.db.First(&category, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("分类不存在")
		}
		return nil, fmt.Errorf("获取分类失败: %v", err)
	}
	
	return &category, nil
}

// CreateCategory 创建新分类
func (c *categoryServiceImpl) CreateCategory(category *models.Category) error {
	// 验证分类数据
	if err := ValidateCategoryData(category); err != nil {
		return fmt.Errorf("分类数据验证失败: %v", err)
	}
	
	// 验证分类名称唯一性
	if err := c.ValidateCategoryName(category.Name, 0); err != nil {
		return err
	}
	
	// 验证颜色格式
	if err := category.ValidateColor(); err != nil {
		return fmt.Errorf("颜色格式验证失败: %v", err)
	}
	
	// 如果没有设置排序，则设置为最大排序值+1
	if category.Order == 0 {
		var maxOrder int
		c.db.Model(&models.Category{}).
			Select("COALESCE(MAX(`order`), 0)").
			Scan(&maxOrder)
		category.Order = maxOrder + 1
	}
	
	// 创建分类
	if err := c.db.Create(category).Error; err != nil {
		return fmt.Errorf("创建分类失败: %v", err)
	}
	
	// 清理搜索缓存，因为新分类可能影响搜索结果
	c.cacheManager.InvalidateAllSearch()
	
	return nil
}

// UpdateCategory 更新分类
func (c *categoryServiceImpl) UpdateCategory(id uint, category *models.Category) error {
	// 检查分类是否存在
	var existingCategory models.Category
	if err := c.db.First(&existingCategory, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("分类不存在")
		}
		return fmt.Errorf("查找分类失败: %v", err)
	}
	
	// 验证分类数据
	if err := ValidateCategoryData(category); err != nil {
		return fmt.Errorf("分类数据验证失败: %v", err)
	}
	
	// 验证分类名称唯一性（排除自己）
	if err := c.ValidateCategoryName(category.Name, id); err != nil {
		return err
	}
	
	// 验证颜色格式
	if err := category.ValidateColor(); err != nil {
		return fmt.Errorf("颜色格式验证失败: %v", err)
	}
	
	// 不允许修改默认分类的默认状态（通过其他方法设置）
	category.IsDefault = existingCategory.IsDefault
	
	// 更新分类信息
	category.ID = id
	category.CreatedAt = existingCategory.CreatedAt // 保持原创建时间
	
	if err := c.db.Save(category).Error; err != nil {
		return fmt.Errorf("更新分类失败: %v", err)
	}
	
	// 清理相关搜索缓存
	c.cacheManager.InvalidateSearchByCategory(id)
	c.cacheManager.InvalidateAllSearch()
	
	return nil
}

// DeleteCategory 删除分类
func (c *categoryServiceImpl) DeleteCategory(id uint) error {
	// 检查分类是否存在
	var category models.Category
	if err := c.db.First(&category, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("分类不存在")
		}
		return fmt.Errorf("查找分类失败: %v", err)
	}
	
	// 不允许删除默认分类
	if category.IsDefault {
		return fmt.Errorf("不能删除默认分类")
	}
	
	// 开始事务
	tx := c.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 查找或创建默认分类
	var defaultCategory models.Category
	if err := tx.Where("is_default = true").First(&defaultCategory).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建默认分类
			defaultCategory = models.Category{
				Name:      "其他",
				Color:     "#6B7280",
				Icon:      "folder",
				IsDefault: true,
				Order:     999,
			}
			if err := tx.Create(&defaultCategory).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("创建默认分类失败: %v", err)
			}
		} else {
			tx.Rollback()
			return fmt.Errorf("查找默认分类失败: %v", err)
		}
	}
	
	// 将该分类下的所有站点移动到默认分类
	if err := tx.Exec("UPDATE sites SET category_id = ? WHERE category_id = ? AND deleted_at IS NULL", defaultCategory.ID, id).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("移动站点到默认分类失败: %v", err)
	}
	
	// 软删除分类
	if err := tx.Delete(&category).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除分类失败: %v", err)
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交删除操作失败: %v", err)
	}
	
	// 清理相关搜索缓存
	c.cacheManager.InvalidateSearchByCategory(id)
	c.cacheManager.InvalidateAllSearch()
	
	return nil
}

// GetCategoriesWithSites 获取包含站点信息的分类列表
func (c *categoryServiceImpl) GetCategoriesWithSites() ([]models.Category, error) {
	var categories []models.Category
	
	err := c.db.Preload("Sites", func(db *gorm.DB) *gorm.DB {
		return db.Where("is_active = true").Order("`order` ASC, created_at ASC")
	}).Order("`order` ASC, created_at ASC").Find(&categories).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取分类和站点信息失败: %v", err)
	}
	
	return categories, nil
}

// GetDefaultCategory 获取默认分类
func (c *categoryServiceImpl) GetDefaultCategory() (*models.Category, error) {
	var category models.Category
	
	err := c.db.Where("is_default = true").First(&category).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 如果没有默认分类，创建一个
			defaultCategory := models.Category{
				Name:      "其他",
				Color:     "#6B7280",
				Icon:      "folder",
				IsDefault: true,
				Order:     999,
			}
			if err := c.db.Create(&defaultCategory).Error; err != nil {
				return nil, fmt.Errorf("创建默认分类失败: %v", err)
			}
			return &defaultCategory, nil
		}
		return nil, fmt.Errorf("获取默认分类失败: %v", err)
	}
	
	return &category, nil
}

// SetDefaultCategory 设置默认分类
func (c *categoryServiceImpl) SetDefaultCategory(id uint) error {
	// 检查分类是否存在
	var category models.Category
	if err := c.db.First(&category, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("分类不存在")
		}
		return fmt.Errorf("查找分类失败: %v", err)
	}
	
	// 开始事务
	tx := c.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 取消所有分类的默认状态
	if err := tx.Exec("UPDATE categories SET is_default = false WHERE deleted_at IS NULL").Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("取消默认分类状态失败: %v", err)
	}
	
	// 设置新的默认分类
	if err := tx.Exec("UPDATE categories SET is_default = true WHERE id = ? AND deleted_at IS NULL", id).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("设置默认分类失败: %v", err)
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交默认分类设置失败: %v", err)
	}
	
	return nil
}

// ReorderCategories 重新排序分类
func (c *categoryServiceImpl) ReorderCategories(orders []models.CategoryOrder) error {
	if len(orders) == 0 {
		return fmt.Errorf("排序列表不能为空")
	}
	
	// 开始事务
	tx := c.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	// 更新每个分类的排序
	for _, order := range orders {
		// 检查分类是否存在
		var category models.Category
		if err := tx.First(&category, order.ID).Error; err != nil {
			tx.Rollback()
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("分类 ID %d 不存在", order.ID)
			}
			return fmt.Errorf("查找分类失败: %v", err)
		}
		
		// 更新排序
		if err := tx.Model(&category).Update("order", order.Order).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("更新分类排序失败: %v", err)
		}
	}
	
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交排序更新失败: %v", err)
	}
	
	// 清理所有搜索缓存，因为分类排序变化会影响搜索结果
	c.cacheManager.InvalidateAllSearch()
	
	return nil
}

// ValidateCategoryName 验证分类名称唯一性
func (c *categoryServiceImpl) ValidateCategoryName(name string, excludeID uint) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("分类名称不能为空")
	}
	
	var count int64
	query := c.db.Model(&models.Category{}).Where("name = ?", name)
	
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	
	if err := query.Count(&count).Error; err != nil {
		return fmt.Errorf("检查分类名称唯一性失败: %v", err)
	}
	
	if count > 0 {
		return fmt.Errorf("分类名称 '%s' 已存在", name)
	}
	
	return nil
}

// GetCategoryCount 获取分类总数
func (c *categoryServiceImpl) GetCategoryCount() (int64, error) {
	var count int64
	
	if err := c.db.Model(&models.Category{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计分类总数失败: %v", err)
	}
	
	return count, nil
}

// GetCategoryStats 获取分类统计信息（每个分类下的站点数量）
func (c *categoryServiceImpl) GetCategoryStats() (map[uint]int64, error) {
	type CategoryStat struct {
		CategoryID uint  `json:"category_id"`
		SiteCount  int64 `json:"site_count"`
	}
	
	var stats []CategoryStat
	
	err := c.db.Model(&models.Site{}).
		Select("category_id, COUNT(*) as site_count").
		Group("category_id").
		Find(&stats).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取分类统计信息失败: %v", err)
	}
	
	// 转换为map格式
	result := make(map[uint]int64)
	for _, stat := range stats {
		result[stat.CategoryID] = stat.SiteCount
	}
	
	return result, nil
}

// ValidateCategoryData 验证分类数据完整性
func ValidateCategoryData(category *models.Category) error {
	if category == nil {
		return fmt.Errorf("分类数据不能为空")
	}
	
	// 验证必需字段
	if strings.TrimSpace(category.Name) == "" {
		return fmt.Errorf("分类名称不能为空")
	}
	
	if len(category.Name) > 50 {
		return fmt.Errorf("分类名称长度不能超过50个字符")
	}
	
	if strings.TrimSpace(category.Color) == "" {
		return fmt.Errorf("分类颜色不能为空")
	}
	
	if strings.TrimSpace(category.Icon) == "" {
		return fmt.Errorf("分类图标不能为空")
	}
	
	if len(category.Icon) > 50 {
		return fmt.Errorf("分类图标名称长度不能超过50个字符")
	}
	
	// 验证颜色格式
	if err := category.ValidateColor(); err != nil {
		return err
	}
	
	return nil
}

// GetCategoriesWithActiveSitesOnly 获取只包含激活站点的分类列表
func (c *categoryServiceImpl) GetCategoriesWithActiveSitesOnly() ([]models.Category, error) {
	var categories []models.Category
	
	err := c.db.Preload("Sites", "is_active = true").
		Order("`order` ASC, created_at ASC").
		Find(&categories).Error
	
	if err != nil {
		return nil, fmt.Errorf("获取分类和激活站点信息失败: %v", err)
	}
	
	// 过滤掉没有激活站点的分类（可选）
	var filteredCategories []models.Category
	for _, category := range categories {
		if len(category.Sites) > 0 {
			filteredCategories = append(filteredCategories, category)
		}
	}
	
	return filteredCategories, nil
}

// SearchCategories 搜索分类
func (c *categoryServiceImpl) SearchCategories(searchTerm string) ([]models.Category, error) {
	var categories []models.Category
	
	query := c.db.Model(&models.Category{})
	
	if searchTerm != "" {
		searchPattern := "%" + strings.ToLower(searchTerm) + "%"
		query = query.Where("LOWER(name) LIKE ?", searchPattern)
	}
	
	err := query.Order("`order` ASC, created_at ASC").Find(&categories).Error
	if err != nil {
		return nil, fmt.Errorf("搜索分类失败: %v", err)
	}
	
	return categories, nil
}

// GetCategoryWithSites 获取指定分类及其站点信息
func (c *categoryServiceImpl) GetCategoryWithSites(id uint) (*models.Category, error) {
	var category models.Category
	
	err := c.db.Preload("Sites", func(db *gorm.DB) *gorm.DB {
		return db.Order("`order` ASC, created_at ASC")
	}).First(&category, id).Error
	
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("分类不存在")
		}
		return nil, fmt.Errorf("获取分类和站点信息失败: %v", err)
	}
	
	return &category, nil
}

// EnsureDefaultCategoryExists 确保默认分类存在
func (c *categoryServiceImpl) EnsureDefaultCategoryExists() error {
	var count int64
	if err := c.db.Model(&models.Category{}).Where("is_default = true").Count(&count).Error; err != nil {
		return fmt.Errorf("检查默认分类失败: %v", err)
	}
	
	if count == 0 {
		// 创建默认分类
		defaultCategory := models.Category{
			Name:      "其他",
			Color:     "#6B7280",
			Icon:      "folder",
			IsDefault: true,
			Order:     999,
		}
		if err := c.db.Create(&defaultCategory).Error; err != nil {
			return fmt.Errorf("创建默认分类失败: %v", err)
		}
	}
	
	return nil
}

// GetCategoriesByIDs 根据ID列表获取分类
func (c *categoryServiceImpl) GetCategoriesByIDs(ids []uint) ([]models.Category, error) {
	if len(ids) == 0 {
		return []models.Category{}, nil
	}
	
	var categories []models.Category
	
	err := c.db.Where("id IN ?", ids).
		Order("`order` ASC, created_at ASC").
		Find(&categories).Error
	
	if err != nil {
		return nil, fmt.Errorf("根据ID列表获取分类失败: %v", err)
	}
	
	return categories, nil
}

// UpdateCategoryOrder 更新单个分类的排序
func (c *categoryServiceImpl) UpdateCategoryOrder(id uint, order int) error {
	// 检查分类是否存在
	var category models.Category
	if err := c.db.First(&category, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("分类不存在")
		}
		return fmt.Errorf("查找分类失败: %v", err)
	}
	
	// 更新排序
	if err := c.db.Model(&category).Update("order", order).Error; err != nil {
		return fmt.Errorf("更新分类排序失败: %v", err)
	}
	
	return nil
}