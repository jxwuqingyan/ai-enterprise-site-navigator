package cache

import (
	"sync"
	"time"

	"enterprise-site-navigator/internal/models"
)

// CacheManager 缓存管理器
type CacheManager struct {
	searchCache *SearchCache // 搜索结果缓存
	mutex       sync.RWMutex // 读写锁
}

// NewCacheManager 创建新的缓存管理器
func NewCacheManager() *CacheManager {
	return &CacheManager{
		searchCache: NewSearchCache(5*time.Minute, 100), // 5分钟TTL，最多100个条目
	}
}

// GetSearchResults 获取缓存的搜索结果
func (cm *CacheManager) GetSearchResults(query *models.SearchQuery) ([]models.Site, *models.PaginationMeta, bool) {
	return cm.searchCache.Get(query)
}

// SetSearchResults 设置搜索结果缓存
func (cm *CacheManager) SetSearchResults(query *models.SearchQuery, results []models.Site, meta *models.PaginationMeta) {
	cm.searchCache.Set(query, results, meta)
}

// InvalidateSearchByCategory 根据分类ID失效搜索缓存
func (cm *CacheManager) InvalidateSearchByCategory(categoryID uint) {
	cm.searchCache.InvalidateByCategory(categoryID)
}

// InvalidateAllSearch 清空所有搜索缓存
func (cm *CacheManager) InvalidateAllSearch() {
	cm.searchCache.InvalidateAll()
}

// GetSearchCacheStats 获取搜索缓存统计信息
func (cm *CacheManager) GetSearchCacheStats() map[string]interface{} {
	return cm.searchCache.GetStats()
}

// ClearSearchCache 清空指定查询的搜索缓存
func (cm *CacheManager) ClearSearchCache(query *models.SearchQuery) {
	cm.searchCache.Clear(query)
}

// GetCacheStats 获取所有缓存的统计信息
func (cm *CacheManager) GetCacheStats() map[string]interface{} {
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	stats := map[string]interface{}{
		"search_cache": cm.searchCache.GetStats(),
	}

	return stats
}

// Cleanup 清理所有过期缓存
func (cm *CacheManager) Cleanup() {
	// 搜索缓存有自动清理机制，这里可以添加其他缓存的清理逻辑
}

// Reset 重置所有缓存
func (cm *CacheManager) Reset() {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	cm.searchCache.InvalidateAll()
}

// 全局缓存管理器实例
var globalCacheManager *CacheManager
var once sync.Once

// GetGlobalCacheManager 获取全局缓存管理器实例
func GetGlobalCacheManager() *CacheManager {
	once.Do(func() {
		globalCacheManager = NewCacheManager()
	})
	return globalCacheManager
}