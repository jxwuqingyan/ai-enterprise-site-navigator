package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ResponseCacheConfig 响应缓存配置
type ResponseCacheConfig struct {
	// 缓存TTL
	TTL time.Duration
	// 最大缓存条目数
	MaxEntries int
	// 缓存的HTTP方法
	Methods []string
	// 缓存的路径模式
	Paths []string
	// 排除的路径模式
	ExcludePaths []string
	// 是否启用缓存
	Enabled bool
	// 缓存键生成函数
	KeyGenerator func(*fiber.Ctx) string
}

// DefaultResponseCacheConfig 默认响应缓存配置
var DefaultResponseCacheConfig = ResponseCacheConfig{
	TTL:        5 * time.Minute,
	MaxEntries: 1000,
	Methods:    []string{"GET"},
	Paths:      []string{"/api/v1/sites", "/api/v1/categories"},
	ExcludePaths: []string{"/api/v1/auth", "/api/v1/admin"},
	Enabled:    true,
	KeyGenerator: defaultKeyGenerator,
}

// CacheEntry 缓存条目
type CacheEntry struct {
	Body        []byte            `json:"body"`
	Headers     map[string]string `json:"headers"`
	StatusCode  int               `json:"status_code"`
	CachedAt    time.Time         `json:"cached_at"`
	ExpiresAt   time.Time         `json:"expires_at"`
	HitCount    int64             `json:"hit_count"`
	LastHit     time.Time         `json:"last_hit"`
}

// ResponseCache 响应缓存管理器
type ResponseCache struct {
	entries    map[string]*CacheEntry
	mutex      sync.RWMutex
	config     ResponseCacheConfig
	stats      CacheStats
}

// CacheStats 缓存统计信息
type CacheStats struct {
	TotalRequests int64   `json:"total_requests"`
	CacheHits     int64   `json:"cache_hits"`
	CacheMisses   int64   `json:"cache_misses"`
	HitRate       float64 `json:"hit_rate"`
	TotalEntries  int     `json:"total_entries"`
	MemoryUsage   int64   `json:"memory_usage"`
}

// NewResponseCache 创建新的响应缓存
func NewResponseCache(config ResponseCacheConfig) *ResponseCache {
	cache := &ResponseCache{
		entries: make(map[string]*CacheEntry),
		config:  config,
	}

	// 启动清理协程
	go cache.cleanupExpired()

	return cache
}

// NewResponseCacheMiddleware 创建响应缓存中间件
func NewResponseCacheMiddleware(config ...ResponseCacheConfig) fiber.Handler {
	cfg := DefaultResponseCacheConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	// 如果未启用缓存，返回空中间件
	if !cfg.Enabled {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	cache := NewResponseCache(cfg)

	return func(c *fiber.Ctx) error {
		// 检查是否应该缓存此请求
		if !cache.shouldCache(c) {
			return c.Next()
		}

		// 生成缓存键
		key := cache.config.KeyGenerator(c)

		// 尝试从缓存获取响应
		if entry := cache.get(key); entry != nil {
			// 缓存命中
			cache.updateStats(true)
			
			// 设置响应头
			for headerKey, headerValue := range entry.Headers {
				c.Set(headerKey, headerValue)
			}
			
			// 设置缓存相关头部
			c.Set("X-Cache", "HIT")
			c.Set("X-Cache-Expires", entry.ExpiresAt.Format(time.RFC3339))
			
			return c.Status(entry.StatusCode).Send(entry.Body)
		}

		// 缓存未命中，执行请求
		cache.updateStats(false)
		
		if err := c.Next(); err != nil {
			return err
		}

		// 缓存响应
		cache.set(key, c)
		
		// 设置缓存相关头部
		c.Set("X-Cache", "MISS")
		
		return nil
	}
}

// shouldCache 检查是否应该缓存此请求
func (rc *ResponseCache) shouldCache(c *fiber.Ctx) bool {
	// 检查HTTP方法
	method := c.Method()
	methodAllowed := false
	for _, allowedMethod := range rc.config.Methods {
		if method == allowedMethod {
			methodAllowed = true
			break
		}
	}
	if !methodAllowed {
		return false
	}

	// 检查路径
	path := c.Path()
	
	// 检查排除路径
	for _, excludePath := range rc.config.ExcludePaths {
		if strings.HasPrefix(path, excludePath) {
			return false
		}
	}
	
	// 检查包含路径
	if len(rc.config.Paths) > 0 {
		pathAllowed := false
		for _, allowedPath := range rc.config.Paths {
			if strings.HasPrefix(path, allowedPath) {
				pathAllowed = true
				break
			}
		}
		if !pathAllowed {
			return false
		}
	}

	// 检查查询参数（某些查询参数可能不适合缓存）
	if c.Query("no-cache") != "" {
		return false
	}

	return true
}

// get 从缓存获取条目
func (rc *ResponseCache) get(key string) *CacheEntry {
	rc.mutex.RLock()
	defer rc.mutex.RUnlock()

	entry, exists := rc.entries[key]
	if !exists {
		return nil
	}

	// 检查是否过期
	if time.Now().After(entry.ExpiresAt) {
		// 异步删除过期条目
		go func() {
			rc.mutex.Lock()
			delete(rc.entries, key)
			rc.mutex.Unlock()
		}()
		return nil
	}

	// 更新命中统计
	entry.HitCount++
	entry.LastHit = time.Now()

	return entry
}

// set 设置缓存条目
func (rc *ResponseCache) set(key string, c *fiber.Ctx) {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	// 检查缓存是否已满
	if len(rc.entries) >= rc.config.MaxEntries {
		rc.evictLRU()
	}

	// 复制响应头
	headers := make(map[string]string)
	c.Response().Header.VisitAll(func(key, value []byte) {
		headers[string(key)] = string(value)
	})

	// 创建缓存条目
	now := time.Now()
	entry := &CacheEntry{
		Body:       append([]byte(nil), c.Response().Body()...),
		Headers:    headers,
		StatusCode: c.Response().StatusCode(),
		CachedAt:   now,
		ExpiresAt:  now.Add(rc.config.TTL),
		HitCount:   0,
		LastHit:    now,
	}

	rc.entries[key] = entry
}

// evictLRU 驱逐最近最少使用的条目
func (rc *ResponseCache) evictLRU() {
	var oldestKey string
	var oldestTime time.Time

	for key, entry := range rc.entries {
		if oldestKey == "" || entry.LastHit.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.LastHit
		}
	}

	if oldestKey != "" {
		delete(rc.entries, oldestKey)
	}
}

// cleanupExpired 清理过期条目
func (rc *ResponseCache) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rc.mutex.Lock()
		now := time.Now()
		keysToDelete := make([]string, 0)

		for key, entry := range rc.entries {
			if now.After(entry.ExpiresAt) {
				keysToDelete = append(keysToDelete, key)
			}
		}

		for _, key := range keysToDelete {
			delete(rc.entries, key)
		}
		rc.mutex.Unlock()
	}
}

// updateStats 更新统计信息
func (rc *ResponseCache) updateStats(hit bool) {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	rc.stats.TotalRequests++
	if hit {
		rc.stats.CacheHits++
	} else {
		rc.stats.CacheMisses++
	}

	// 计算命中率
	if rc.stats.TotalRequests > 0 {
		rc.stats.HitRate = float64(rc.stats.CacheHits) / float64(rc.stats.TotalRequests) * 100
	}

	// 更新条目数量
	rc.stats.TotalEntries = len(rc.entries)

	// 估算内存使用
	var memoryUsage int64
	for _, entry := range rc.entries {
		memoryUsage += int64(len(entry.Body))
		for k, v := range entry.Headers {
			memoryUsage += int64(len(k) + len(v))
		}
	}
	rc.stats.MemoryUsage = memoryUsage
}

// GetStats 获取缓存统计信息
func (rc *ResponseCache) GetStats() CacheStats {
	rc.mutex.RLock()
	defer rc.mutex.RUnlock()

	// 更新当前统计
	stats := rc.stats
	stats.TotalEntries = len(rc.entries)

	return stats
}

// Clear 清空缓存
func (rc *ResponseCache) Clear() {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	rc.entries = make(map[string]*CacheEntry)
}

// InvalidatePattern 根据模式失效缓存
func (rc *ResponseCache) InvalidatePattern(pattern string) int {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	keysToDelete := make([]string, 0)
	for key := range rc.entries {
		if strings.Contains(key, pattern) {
			keysToDelete = append(keysToDelete, key)
		}
	}

	for _, key := range keysToDelete {
		delete(rc.entries, key)
	}

	return len(keysToDelete)
}

// defaultKeyGenerator 默认缓存键生成器
func defaultKeyGenerator(c *fiber.Ctx) string {
	// 使用方法、路径和查询参数生成缓存键
	key := fmt.Sprintf("%s:%s", c.Method(), c.Path())
	
	// 添加查询参数
	if queryString := c.Context().QueryArgs().String(); queryString != "" {
		key += "?" + queryString
	}
	
	// 添加相关头部（如Accept-Language）
	if acceptLang := c.Get("Accept-Language"); acceptLang != "" {
		key += "|lang:" + acceptLang
	}
	
	// 生成MD5哈希
	hash := md5.Sum([]byte(key))
	return hex.EncodeToString(hash[:])
}

// 全局响应缓存实例
var globalResponseCache *ResponseCache
var responseCacheOnce sync.Once

// GetGlobalResponseCache 获取全局响应缓存实例
func GetGlobalResponseCache() *ResponseCache {
	responseCacheOnce.Do(func() {
		globalResponseCache = NewResponseCache(DefaultResponseCacheConfig)
	})
	return globalResponseCache
}

// CacheControlMiddleware 缓存控制中间件
func CacheControlMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 为静态资源设置缓存头
		path := c.Path()
		
		if strings.HasSuffix(path, ".css") || strings.HasSuffix(path, ".js") || 
		   strings.HasSuffix(path, ".png") || strings.HasSuffix(path, ".jpg") || 
		   strings.HasSuffix(path, ".jpeg") || strings.HasSuffix(path, ".gif") || 
		   strings.HasSuffix(path, ".svg") || strings.HasSuffix(path, ".ico") {
			// 静态资源缓存1天
			c.Set("Cache-Control", "public, max-age=86400")
			c.Set("Expires", time.Now().Add(24*time.Hour).Format(time.RFC1123))
		} else if strings.HasPrefix(path, "/api/v1/sites") || strings.HasPrefix(path, "/api/v1/categories") {
			// API响应缓存5分钟
			c.Set("Cache-Control", "public, max-age=300")
			c.Set("Expires", time.Now().Add(5*time.Minute).Format(time.RFC1123))
		} else {
			// 其他资源不缓存
			c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Set("Pragma", "no-cache")
			c.Set("Expires", "0")
		}
		
		return c.Next()
	}
}

// ETagMiddleware ETag中间件
func ETagMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 执行请求
		if err := c.Next(); err != nil {
			return err
		}
		
		// 为GET请求生成ETag
		if c.Method() == "GET" && c.Response().StatusCode() == 200 {
			body := c.Response().Body()
			if len(body) > 0 {
				// 生成ETag
				hash := md5.Sum(body)
				etag := `"` + hex.EncodeToString(hash[:]) + `"`
				
				// 检查If-None-Match头
				if ifNoneMatch := c.Get("If-None-Match"); ifNoneMatch == etag {
					return c.SendStatus(304) // Not Modified
				}
				
				// 设置ETag头
				c.Set("ETag", etag)
			}
		}
		
		return nil
	}
}

// NoCacheMiddleware 禁用缓存中间件 - 强制所有响应不使用缓存
func NoCacheMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 前端构建产物文件名带内容哈希，可安全长缓存。
		// 若在这里一并禁掉，移动端每次进入页面都要重新下载数十个 chunk，
		// 既慢又容易触发限流，故对该目录放行，交由静态服务设置缓存头。
		if strings.HasPrefix(c.Path(), "/assets/") {
			return c.Next()
		}

		// 其余资源（入口 HTML、favicon 等）保持不缓存，保证发版后立即生效
		c.Set("Cache-Control", "no-cache, no-store, must-revalidate, private, max-age=0")
		c.Set("Pragma", "no-cache")
		c.Set("Expires", "0")

		if err := c.Next(); err != nil {
			return err
		}

		c.Set("Cache-Control", "no-cache, no-store, must-revalidate, private, max-age=0")
		c.Set("Pragma", "no-cache")
		c.Set("Expires", "0")

		return nil
	}
}
