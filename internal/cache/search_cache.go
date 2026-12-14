package cache

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	"enterprise-site-navigator/internal/models"
)

// SearchCacheEntry 搜索缓存条目
type SearchCacheEntry struct {
	Query      string                   `json:"query"`       // 搜索查询
	Results    []models.Site           `json:"results"`     // 搜索结果
	Meta       *models.PaginationMeta  `json:"meta"`        // 分页元数据
	CachedAt   time.Time               `json:"cached_at"`   // 缓存时间
	ExpiresAt  time.Time               `json:"expires_at"`  // 过期时间
}

// SearchCache 搜索缓存管理器
type SearchCache struct {
	entries    map[string]*SearchCacheEntry // 缓存条目
	mutex      sync.RWMutex                 // 读写锁
	ttl        time.Duration                // 缓存生存时间
	maxEntries int                          // 最大缓存条目数
}

// NewSearchCache 创建新的搜索缓存管理器
func NewSearchCache(ttl time.Duration, maxEntries int) *SearchCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute // 默认5分钟
	}
	if maxEntries <= 0 {
		maxEntries = 100 // 默认最多100个缓存条目
	}

	cache := &SearchCache{
		entries:    make(map[string]*SearchCacheEntry),
		ttl:        ttl,
		maxEntries: maxEntries,
	}

	// 启动清理协程
	go cache.cleanupExpired()

	return cache
}

// generateCacheKey 生成缓存键
func (sc *SearchCache) generateCacheKey(query *models.SearchQuery) string {
	// 将查询参数序列化为JSON
	data, _ := json.Marshal(query)
	
	// 生成MD5哈希作为缓存键
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

// Get 获取缓存的搜索结果
func (sc *SearchCache) Get(query *models.SearchQuery) ([]models.Site, *models.PaginationMeta, bool) {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()

	key := sc.generateCacheKey(query)
	entry, exists := sc.entries[key]
	
	if !exists {
		return nil, nil, false
	}

	// 检查是否过期
	if time.Now().After(entry.ExpiresAt) {
		// 异步删除过期条目
		go func() {
			sc.mutex.Lock()
			delete(sc.entries, key)
			sc.mutex.Unlock()
		}()
		return nil, nil, false
	}

	return entry.Results, entry.Meta, true
}

// Set 设置搜索结果缓存
func (sc *SearchCache) Set(query *models.SearchQuery, results []models.Site, meta *models.PaginationMeta) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	// 如果缓存已满，删除最旧的条目
	if len(sc.entries) >= sc.maxEntries {
		sc.evictOldest()
	}

	key := sc.generateCacheKey(query)
	now := time.Now()

	entry := &SearchCacheEntry{
		Query:     sc.serializeQuery(query),
		Results:   results,
		Meta:      meta,
		CachedAt:  now,
		ExpiresAt: now.Add(sc.ttl),
	}

	sc.entries[key] = entry
}

// serializeQuery 序列化查询参数为字符串
func (sc *SearchCache) serializeQuery(query *models.SearchQuery) string {
	data, _ := json.Marshal(query)
	return string(data)
}

// InvalidateByCategory 根据分类ID失效相关缓存
func (sc *SearchCache) InvalidateByCategory(categoryID uint) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	keysToDelete := make([]string, 0)

	for key, entry := range sc.entries {
		var query models.SearchQuery
		if err := json.Unmarshal([]byte(entry.Query), &query); err == nil {
			// 如果缓存条目涉及该分类，则标记删除
			if query.CategoryID == categoryID || query.CategoryID == 0 {
				keysToDelete = append(keysToDelete, key)
			}
		}
	}

	// 删除相关缓存条目
	for _, key := range keysToDelete {
		delete(sc.entries, key)
	}
}

// InvalidateAll 清空所有缓存
func (sc *SearchCache) InvalidateAll() {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	sc.entries = make(map[string]*SearchCacheEntry)
}

// evictOldest 删除最旧的缓存条目
func (sc *SearchCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for key, entry := range sc.entries {
		if oldestKey == "" || entry.CachedAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.CachedAt
		}
	}

	if oldestKey != "" {
		delete(sc.entries, oldestKey)
	}
}

// cleanupExpired 清理过期的缓存条目
func (sc *SearchCache) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute) // 每分钟清理一次
	defer ticker.Stop()

	for range ticker.C {
		sc.mutex.Lock()
		now := time.Now()
		keysToDelete := make([]string, 0)

		for key, entry := range sc.entries {
			if now.After(entry.ExpiresAt) {
				keysToDelete = append(keysToDelete, key)
			}
		}

		for _, key := range keysToDelete {
			delete(sc.entries, key)
		}
		sc.mutex.Unlock()
	}
}

// GetStats 获取缓存统计信息
func (sc *SearchCache) GetStats() map[string]interface{} {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()

	stats := map[string]interface{}{
		"total_entries": len(sc.entries),
		"max_entries":   sc.maxEntries,
		"ttl_seconds":   int(sc.ttl.Seconds()),
	}

	// 计算过期条目数
	now := time.Now()
	expiredCount := 0
	for _, entry := range sc.entries {
		if now.After(entry.ExpiresAt) {
			expiredCount++
		}
	}
	stats["expired_entries"] = expiredCount

	return stats
}

// Clear 清空指定查询的缓存
func (sc *SearchCache) Clear(query *models.SearchQuery) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	key := sc.generateCacheKey(query)
	delete(sc.entries, key)
}

// Size 获取当前缓存条目数量
func (sc *SearchCache) Size() int {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()
	
	return len(sc.entries)
}

// IsExpired 检查指定查询的缓存是否过期
func (sc *SearchCache) IsExpired(query *models.SearchQuery) bool {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()

	key := sc.generateCacheKey(query)
	entry, exists := sc.entries[key]
	
	if !exists {
		return true
	}

	return time.Now().After(entry.ExpiresAt)
}