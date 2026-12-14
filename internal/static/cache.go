package static

import (
	"crypto/md5"
	"fmt"
	"sync"
	"time"
)

// CacheEntry 缓存条目
type CacheEntry struct {
	Content     []byte    `json:"-"`          // 文件内容
	ContentType string    `json:"content_type"` // MIME类型
	ETag        string    `json:"etag"`        // ETag值
	Size        int64     `json:"size"`        // 文件大小
	ModTime     time.Time `json:"mod_time"`    // 修改时间
	Compressed  bool      `json:"compressed"`  // 是否已压缩
	Fingerprint string    `json:"fingerprint"` // 文件指纹
	AccessCount int64     `json:"access_count"` // 访问次数
	LastAccess  time.Time `json:"last_access"` // 最后访问时间
	CreatedAt   time.Time `json:"created_at"`  // 创建时间
}

// StaticCache 静态文件缓存管理器
type StaticCache struct {
	entries    map[string]*CacheEntry
	mutex      sync.RWMutex
	maxSize    int64         // 最大缓存大小（字节）
	currentSize int64        // 当前缓存大小
	ttl        time.Duration // 缓存生存时间
	enabled    bool          // 是否启用缓存
}

// CacheStats 缓存统计信息
type CacheStats struct {
	TotalEntries    int           `json:"total_entries"`
	TotalSize       int64         `json:"total_size"`
	MaxSize         int64         `json:"max_size"`
	HitCount        int64         `json:"hit_count"`
	MissCount       int64         `json:"miss_count"`
	HitRate         float64       `json:"hit_rate"`
	EvictionCount   int64         `json:"eviction_count"`
	TTL             time.Duration `json:"ttl"`
	Enabled         bool          `json:"enabled"`
	OldestEntry     time.Time     `json:"oldest_entry"`
	NewestEntry     time.Time     `json:"newest_entry"`
	MostAccessed    string        `json:"most_accessed"`
	LeastAccessed   string        `json:"least_accessed"`
}

// NewStaticCache 创建新的静态文件缓存
func NewStaticCache(maxSize int64, ttl time.Duration) *StaticCache {
	return &StaticCache{
		entries:     make(map[string]*CacheEntry),
		maxSize:     maxSize,
		ttl:         ttl,
		enabled:     true,
	}
}

// Get 获取缓存条目
func (sc *StaticCache) Get(key string) (*CacheEntry, bool) {
	if !sc.enabled {
		return nil, false
	}

	sc.mutex.RLock()
	entry, exists := sc.entries[key]
	sc.mutex.RUnlock()

	if !exists {
		return nil, false
	}

	// 检查是否过期
	if sc.ttl > 0 && time.Since(entry.CreatedAt) > sc.ttl {
		sc.Delete(key)
		return nil, false
	}

	// 更新访问统计
	sc.mutex.Lock()
	entry.AccessCount++
	entry.LastAccess = time.Now()
	sc.mutex.Unlock()

	return entry, true
}

// Set 设置缓存条目
func (sc *StaticCache) Set(key string, content []byte, contentType string) {
	if !sc.enabled {
		return
	}

	// 创建新的缓存条目
	entry := &CacheEntry{
		Content:     content,
		ContentType: contentType,
		ETag:        sc.generateETag(content),
		Size:        int64(len(content)),
		ModTime:     time.Now(),
		Fingerprint: sc.generateFingerprint(content),
		AccessCount: 0,
		LastAccess:  time.Now(),
		CreatedAt:   time.Now(),
	}

	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	// 检查是否需要清理空间
	if sc.currentSize+entry.Size > sc.maxSize {
		sc.evictLRU(entry.Size)
	}

	// 如果key已存在，先删除旧条目
	if oldEntry, exists := sc.entries[key]; exists {
		sc.currentSize -= oldEntry.Size
	}

	// 添加新条目
	sc.entries[key] = entry
	sc.currentSize += entry.Size
}

// Delete 删除缓存条目
func (sc *StaticCache) Delete(key string) bool {
	if !sc.enabled {
		return false
	}

	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	entry, exists := sc.entries[key]
	if !exists {
		return false
	}

	delete(sc.entries, key)
	sc.currentSize -= entry.Size
	return true
}

// Clear 清空所有缓存
func (sc *StaticCache) Clear() {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	sc.entries = make(map[string]*CacheEntry)
	sc.currentSize = 0
}

// evictLRU 使用LRU策略清理缓存
func (sc *StaticCache) evictLRU(neededSize int64) {
	// 找到最少使用的条目
	var oldestKey string
	var oldestTime time.Time = time.Now()

	for key, entry := range sc.entries {
		if entry.LastAccess.Before(oldestTime) {
			oldestTime = entry.LastAccess
			oldestKey = key
		}
	}

	// 删除最旧的条目
	if oldestKey != "" {
		if entry, exists := sc.entries[oldestKey]; exists {
			delete(sc.entries, oldestKey)
			sc.currentSize -= entry.Size

			// 如果还需要更多空间，继续清理
			if sc.currentSize+neededSize > sc.maxSize && len(sc.entries) > 0 {
				sc.evictLRU(neededSize)
			}
		}
	}
}

// generateETag 生成ETag
func (sc *StaticCache) generateETag(content []byte) string {
	hash := md5.Sum(content)
	return fmt.Sprintf(`"%x"`, hash)
}

// generateFingerprint 生成文件指纹
func (sc *StaticCache) generateFingerprint(content []byte) string {
	hash := md5.Sum(content)
	return fmt.Sprintf("%x", hash)[:8]
}

// GetStats 获取缓存统计信息
func (sc *StaticCache) GetStats() *CacheStats {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()

	stats := &CacheStats{
		TotalEntries: len(sc.entries),
		TotalSize:    sc.currentSize,
		MaxSize:      sc.maxSize,
		TTL:          sc.ttl,
		Enabled:      sc.enabled,
	}

	// 计算命中率（这里需要额外的计数器来跟踪）
	// 为简化，这里设置为0
	stats.HitRate = 0.0

	// 找到最旧和最新的条目
	var oldestTime, newestTime time.Time
	var mostAccessedKey, leastAccessedKey string
	var maxAccess, minAccess int64 = 0, -1

	for key, entry := range sc.entries {
		// 最旧和最新条目
		if oldestTime.IsZero() || entry.CreatedAt.Before(oldestTime) {
			oldestTime = entry.CreatedAt
		}
		if newestTime.IsZero() || entry.CreatedAt.After(newestTime) {
			newestTime = entry.CreatedAt
		}

		// 最多和最少访问的条目
		if entry.AccessCount > maxAccess {
			maxAccess = entry.AccessCount
			mostAccessedKey = key
		}
		if minAccess == -1 || entry.AccessCount < minAccess {
			minAccess = entry.AccessCount
			leastAccessedKey = key
		}
	}

	stats.OldestEntry = oldestTime
	stats.NewestEntry = newestTime
	stats.MostAccessed = mostAccessedKey
	stats.LeastAccessed = leastAccessedKey

	return stats
}

// Enable 启用缓存
func (sc *StaticCache) Enable() {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	sc.enabled = true
}

// Disable 禁用缓存
func (sc *StaticCache) Disable() {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	sc.enabled = false
}

// IsEnabled 检查缓存是否启用
func (sc *StaticCache) IsEnabled() bool {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()
	return sc.enabled
}

// SetMaxSize 设置最大缓存大小
func (sc *StaticCache) SetMaxSize(maxSize int64) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	sc.maxSize = maxSize

	// 如果当前大小超过新的最大值，清理缓存
	if sc.currentSize > maxSize {
		sc.evictLRU(0)
	}
}

// SetTTL 设置缓存生存时间
func (sc *StaticCache) SetTTL(ttl time.Duration) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	sc.ttl = ttl
}

// CleanExpired 清理过期的缓存条目
func (sc *StaticCache) CleanExpired() int {
	if sc.ttl <= 0 {
		return 0
	}

	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	var expiredKeys []string
	now := time.Now()

	for key, entry := range sc.entries {
		if now.Sub(entry.CreatedAt) > sc.ttl {
			expiredKeys = append(expiredKeys, key)
		}
	}

	// 删除过期条目
	for _, key := range expiredKeys {
		if entry, exists := sc.entries[key]; exists {
			delete(sc.entries, key)
			sc.currentSize -= entry.Size
		}
	}

	return len(expiredKeys)
}

// GetKeys 获取所有缓存键
func (sc *StaticCache) GetKeys() []string {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()

	keys := make([]string, 0, len(sc.entries))
	for key := range sc.entries {
		keys = append(keys, key)
	}
	return keys
}

// GetEntry 获取指定键的缓存条目信息（不更新访问统计）
func (sc *StaticCache) GetEntry(key string) (*CacheEntry, bool) {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()

	entry, exists := sc.entries[key]
	return entry, exists
}

// 全局缓存实例
var globalCache *StaticCache

// InitGlobalCache 初始化全局缓存
func InitGlobalCache(maxSize int64, ttl time.Duration) {
	globalCache = NewStaticCache(maxSize, ttl)
}

// GetGlobalCache 获取全局缓存实例
func GetGlobalCache() *StaticCache {
	if globalCache == nil {
		// 默认配置：10MB缓存，1小时TTL
		globalCache = NewStaticCache(10*1024*1024, time.Hour)
	}
	return globalCache
}