package database

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"enterprise-site-navigator/internal/interfaces"
	"enterprise-site-navigator/internal/models"

	"gorm.io/gorm"
)

// QueryOptimizer 查询优化器
type QueryOptimizer struct {
	db       *gorm.DB
	recorder interfaces.PerformanceRecorder
}

// NewQueryOptimizer 创建新的查询优化器
func NewQueryOptimizer(db *gorm.DB) *QueryOptimizer {
	return &QueryOptimizer{
		db: db,
	}
}

// SetPerformanceRecorder 设置性能记录器
func (qo *QueryOptimizer) SetPerformanceRecorder(recorder interfaces.PerformanceRecorder) {
	qo.recorder = recorder
}

// OptimizedSiteQuery 优化的站点查询结构
type OptimizedSiteQuery struct {
	optimizer *QueryOptimizer
	query     *gorm.DB
	startTime time.Time
}

// NewOptimizedSiteQuery 创建优化的站点查询
func (qo *QueryOptimizer) NewOptimizedSiteQuery() *OptimizedSiteQuery {
	return &OptimizedSiteQuery{
		optimizer: qo,
		query:     qo.db.Model(&models.Site{}),
		startTime: time.Now(),
	}
}

// WithPreload 添加预加载
func (osq *OptimizedSiteQuery) WithPreload(associations ...string) *OptimizedSiteQuery {
	for _, assoc := range associations {
		osq.query = osq.query.Preload(assoc)
	}
	return osq
}

// WithCategory 按分类过滤
func (osq *OptimizedSiteQuery) WithCategory(categoryID uint) *OptimizedSiteQuery {
	if categoryID > 0 {
		osq.query = osq.query.Where("sites.category_id = ?", categoryID)
	}
	return osq
}

// WithCategories 按多个分类过滤
func (osq *OptimizedSiteQuery) WithCategories(categoryIDs []uint) *OptimizedSiteQuery {
	if len(categoryIDs) > 0 {
		osq.query = osq.query.Where("sites.category_id IN ?", categoryIDs)
	}
	return osq
}

// WithActive 按激活状态过滤
func (osq *OptimizedSiteQuery) WithActive(isActive bool) *OptimizedSiteQuery {
	osq.query = osq.query.Where("sites.is_active = ?", isActive)
	return osq
}

// WithSearch 添加搜索条件（优化的全文搜索）
func (osq *OptimizedSiteQuery) WithSearch(searchTerm string) *OptimizedSiteQuery {
	if searchTerm == "" {
		return osq
	}

	// 清理搜索词
	cleanTerm := strings.TrimSpace(searchTerm)
	if cleanTerm == "" {
		return osq
	}

	// 使用优化的搜索查询
	searchPattern := "%" + strings.ToLower(cleanTerm) + "%"
	
	// 使用子查询优化搜索性能
	osq.query = osq.query.Where(
		osq.optimizer.db.Where("LOWER(sites.name) LIKE ?", searchPattern).
			Or("LOWER(sites.description) LIKE ?", searchPattern).
			Or("LOWER(sites.url) LIKE ?", searchPattern).
			Or("sites.category_id IN (SELECT id FROM categories WHERE LOWER(name) LIKE ? AND deleted_at IS NULL)", searchPattern),
	)
	
	return osq
}

// WithDateRange 按日期范围过滤
func (osq *OptimizedSiteQuery) WithDateRange(startDate, endDate *time.Time) *OptimizedSiteQuery {
	if startDate != nil {
		osq.query = osq.query.Where("sites.created_at >= ?", *startDate)
	}
	if endDate != nil {
		osq.query = osq.query.Where("sites.created_at <= ?", *endDate)
	}
	return osq
}

// WithOrder 添加排序（优化的排序）
func (osq *OptimizedSiteQuery) WithOrder(orderBy, direction string) *OptimizedSiteQuery {
	if orderBy == "" {
		// 默认排序：分类、排序字段、创建时间
		osq.query = osq.query.Order("sites.category_id ASC, sites.`order` ASC, sites.created_at ASC")
		return osq
	}

	// 验证排序字段
	validOrderFields := map[string]string{
		"name":       "sites.name",
		"created_at": "sites.created_at",
		"updated_at": "sites.updated_at",
		"order":      "sites.`order`",
		"category":   "sites.category_id",
	}

	if field, valid := validOrderFields[orderBy]; valid {
		dir := "ASC"
		if strings.ToUpper(direction) == "DESC" {
			dir = "DESC"
		}
		osq.query = osq.query.Order(fmt.Sprintf("%s %s", field, dir))
	} else {
		// 回退到默认排序
		osq.query = osq.query.Order("sites.category_id ASC, sites.`order` ASC, sites.created_at ASC")
	}

	return osq
}

// WithPagination 添加分页
func (osq *OptimizedSiteQuery) WithPagination(limit, offset int) *OptimizedSiteQuery {
	if limit > 0 {
		osq.query = osq.query.Limit(limit)
	}
	if offset > 0 {
		osq.query = osq.query.Offset(offset)
	}
	return osq
}

// Count 获取总数（优化的计数查询）
func (osq *OptimizedSiteQuery) Count() (int64, error) {
	var count int64
	
	// 创建计数查询（不包含预加载和排序）
	countQuery := osq.optimizer.db.Model(&models.Site{})
	
	// 复制WHERE条件
	if osq.query.Statement.SQL.String() != "" {
		countQuery = countQuery.Where(osq.query.Statement.SQL.String(), osq.query.Statement.Vars...)
	}
	
	err := countQuery.Count(&count).Error
	
	// 记录查询性能
	osq.recordQueryPerformance("COUNT")
	
	return count, err
}

// Find 执行查询
func (osq *OptimizedSiteQuery) Find() ([]models.Site, error) {
	var sites []models.Site
	
	err := osq.query.Find(&sites).Error
	
	// 记录查询性能
	osq.recordQueryPerformance("SELECT")
	
	return sites, err
}

// First 查询第一条记录
func (osq *OptimizedSiteQuery) First() (*models.Site, error) {
	var site models.Site
	
	err := osq.query.First(&site).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	
	// 记录查询性能
	osq.recordQueryPerformance("SELECT_FIRST")
	
	return &site, nil
}

// FindWithCount 查询数据和总数（优化的分页查询）
func (osq *OptimizedSiteQuery) FindWithCount() ([]models.Site, int64, error) {
	// 先获取总数
	count, err := osq.Count()
	if err != nil {
		return nil, 0, err
	}
	
	// 如果总数为0，直接返回
	if count == 0 {
		return []models.Site{}, 0, nil
	}
	
	// 获取数据
	sites, err := osq.Find()
	if err != nil {
		return nil, 0, err
	}
	
	return sites, count, nil
}

// recordQueryPerformance 记录查询性能
func (osq *OptimizedSiteQuery) recordQueryPerformance(queryType string) {
	duration := time.Since(osq.startTime)
	
	// 记录到性能监控器
	if osq.optimizer.recorder != nil {
		osq.optimizer.recorder.RecordQuery(duration)
	}
	
	// 如果查询时间过长，记录警告
	if duration > 100*time.Millisecond {
		log.Printf("慢查询警告: %s 查询耗时 %v", queryType, duration)
	}
}

// OptimizedCategoryQuery 优化的分类查询结构
type OptimizedCategoryQuery struct {
	optimizer *QueryOptimizer
	query     *gorm.DB
	startTime time.Time
}

// NewOptimizedCategoryQuery 创建优化的分类查询
func (qo *QueryOptimizer) NewOptimizedCategoryQuery() *OptimizedCategoryQuery {
	return &OptimizedCategoryQuery{
		optimizer: qo,
		query:     qo.db.Model(&models.Category{}),
		startTime: time.Now(),
	}
}

// WithSites 预加载站点
func (ocq *OptimizedCategoryQuery) WithSites() *OptimizedCategoryQuery {
	ocq.query = ocq.query.Preload("Sites", func(db *gorm.DB) *gorm.DB {
		return db.Where("is_active = true").Order("`order` ASC, created_at ASC")
	})
	return ocq
}

// WithActiveSitesOnly 只预加载激活的站点
func (ocq *OptimizedCategoryQuery) WithActiveSitesOnly() *OptimizedCategoryQuery {
	ocq.query = ocq.query.Preload("Sites", "is_active = true")
	return ocq
}

// WithOrder 添加排序
func (ocq *OptimizedCategoryQuery) WithOrder() *OptimizedCategoryQuery {
	ocq.query = ocq.query.Order("categories.`order` ASC, categories.created_at ASC")
	return ocq
}

// Find 执行查询
func (ocq *OptimizedCategoryQuery) Find() ([]models.Category, error) {
	var categories []models.Category
	
	err := ocq.query.Find(&categories).Error
	
	// 记录查询性能
	ocq.recordQueryPerformance("SELECT")
	
	return categories, err
}

// recordQueryPerformance 记录查询性能
func (ocq *OptimizedCategoryQuery) recordQueryPerformance(queryType string) {
	duration := time.Since(ocq.startTime)
	
	// 记录到性能监控器
	if ocq.optimizer.recorder != nil {
		ocq.optimizer.recorder.RecordQuery(duration)
	}
	
	// 如果查询时间过长，记录警告
	if duration > 50*time.Millisecond {
		log.Printf("慢查询警告: %s 分类查询耗时 %v", queryType, duration)
	}
}

// BatchOperations 批量操作优化
type BatchOperations struct {
	optimizer *QueryOptimizer
}

// NewBatchOperations 创建批量操作
func (qo *QueryOptimizer) NewBatchOperations() *BatchOperations {
	return &BatchOperations{
		optimizer: qo,
	}
}

// BatchCreateSites 批量创建站点（优化版本）
func (bo *BatchOperations) BatchCreateSites(sites []models.Site, batchSize int) error {
	if len(sites) == 0 {
		return nil
	}
	
	if batchSize <= 0 {
		batchSize = 100 // 默认批次大小
	}
	
	startTime := time.Now()
	
	// 分批处理
	for i := 0; i < len(sites); i += batchSize {
		end := i + batchSize
		if end > len(sites) {
			end = len(sites)
		}
		
		batch := sites[i:end]
		
		// 使用事务批量插入
		err := bo.optimizer.db.Transaction(func(tx *gorm.DB) error {
			return tx.CreateInBatches(batch, len(batch)).Error
		})
		
		if err != nil {
			return fmt.Errorf("批量创建站点失败 (批次 %d-%d): %v", i, end-1, err)
		}
	}
	
	// 记录性能
	duration := time.Since(startTime)
	log.Printf("批量创建 %d 个站点完成，耗时: %v", len(sites), duration)
	
	return nil
}

// BatchUpdateSiteOrders 批量更新站点排序（优化版本）
func (bo *BatchOperations) BatchUpdateSiteOrders(orders []models.SiteOrder) error {
	if len(orders) == 0 {
		return nil
	}
	
	startTime := time.Now()
	
	// 使用事务批量更新
	err := bo.optimizer.db.Transaction(func(tx *gorm.DB) error {
		for _, order := range orders {
			if err := tx.Model(&models.Site{}).Where("id = ?", order.ID).Update("order", order.Order).Error; err != nil {
				return err
			}
		}
		return nil
	})
	
	if err != nil {
		return fmt.Errorf("批量更新站点排序失败: %v", err)
	}
	
	// 记录性能
	duration := time.Since(startTime)
	log.Printf("批量更新 %d 个站点排序完成，耗时: %v", len(orders), duration)
	
	return nil
}

// OptimizeDatabase 数据库优化操作
func (qo *QueryOptimizer) OptimizeDatabase(ctx context.Context) error {
	log.Println("开始数据库优化...")
	
	// 分析表统计信息
	if err := qo.analyzeTableStats(); err != nil {
		log.Printf("分析表统计信息失败: %v", err)
	}
	
	// 重建索引统计信息
	if err := qo.rebuildIndexStats(); err != nil {
		log.Printf("重建索引统计信息失败: %v", err)
	}
	
	// 清理碎片
	if err := qo.vacuum(); err != nil {
		log.Printf("清理数据库碎片失败: %v", err)
	}
	
	log.Println("数据库优化完成")
	return nil
}

// analyzeTableStats 分析表统计信息
func (qo *QueryOptimizer) analyzeTableStats() error {
	tables := []string{"categories", "sites", "audit_logs"}
	
	for _, table := range tables {
		if err := qo.db.Exec(fmt.Sprintf("ANALYZE %s", table)).Error; err != nil {
			return fmt.Errorf("分析表 %s 失败: %v", table, err)
		}
	}
	
	return nil
}

// rebuildIndexStats 重建索引统计信息
func (qo *QueryOptimizer) rebuildIndexStats() error {
	// SQLite的REINDEX命令
	if err := qo.db.Exec("REINDEX").Error; err != nil {
		return fmt.Errorf("重建索引失败: %v", err)
	}
	
	return nil
}

// vacuum 清理数据库碎片
func (qo *QueryOptimizer) vacuum() error {
	// SQLite的VACUUM命令
	if err := qo.db.Exec("VACUUM").Error; err != nil {
		return fmt.Errorf("清理数据库碎片失败: %v", err)
	}
	
	return nil
}

// GetQueryStats 获取查询统计信息
func (qo *QueryOptimizer) GetQueryStats() map[string]interface{} {
	stats := make(map[string]interface{})
	
	// 获取SQLite统计信息
	var pageCount, pageSize, freePages int64
	qo.db.Raw("PRAGMA page_count").Scan(&pageCount)
	qo.db.Raw("PRAGMA page_size").Scan(&pageSize)
	qo.db.Raw("PRAGMA freelist_count").Scan(&freePages)
	
	stats["page_count"] = pageCount
	stats["page_size"] = pageSize
	stats["free_pages"] = freePages
	stats["database_size"] = pageCount * pageSize
	stats["free_space"] = freePages * pageSize
	
	// 获取表行数统计
	tableStats := make(map[string]int64)
	tables := []string{"categories", "sites", "audit_logs"}
	
	for _, table := range tables {
		var count int64
		if err := qo.db.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count).Error; err == nil {
			tableStats[table] = count
		}
	}
	
	stats["table_stats"] = tableStats
	
	return stats
}

// 全局查询优化器实例
var globalQueryOptimizer *QueryOptimizer

// GetGlobalQueryOptimizer 获取全局查询优化器
func GetGlobalQueryOptimizer() *QueryOptimizer {
	if globalQueryOptimizer == nil && DB != nil {
		globalQueryOptimizer = NewQueryOptimizer(DB)
	}
	return globalQueryOptimizer
}