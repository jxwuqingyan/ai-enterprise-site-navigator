package performance

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/logging"
	"enterprise-site-navigator/internal/interfaces"
)

// PerformanceMetrics 性能指标结构体
type PerformanceMetrics struct {
	// 内存使用情况
	MemoryUsage    MemoryStats    `json:"memory_usage"`
	// 数据库性能
	DatabaseStats  DatabaseStats  `json:"database_stats"`
	// 缓存性能
	CacheStats     CacheStats     `json:"cache_stats"`
	// 系统性能
	SystemStats    SystemStats    `json:"system_stats"`
	// 采集时间
	Timestamp      time.Time      `json:"timestamp"`
}

// MemoryStats 内存统计信息
type MemoryStats struct {
	// 当前分配的内存（字节）
	Alloc          uint64  `json:"alloc"`
	// 总分配的内存（字节）
	TotalAlloc     uint64  `json:"total_alloc"`
	// 系统内存（字节）
	Sys            uint64  `json:"sys"`
	// 查找次数
	Lookups        uint64  `json:"lookups"`
	// 内存分配次数
	Mallocs        uint64  `json:"mallocs"`
	// 内存释放次数
	Frees          uint64  `json:"frees"`
	// 堆内存（字节）
	HeapAlloc      uint64  `json:"heap_alloc"`
	// 堆系统内存（字节）
	HeapSys        uint64  `json:"heap_sys"`
	// 堆空闲内存（字节）
	HeapIdle       uint64  `json:"heap_idle"`
	// 堆使用中内存（字节）
	HeapInuse      uint64  `json:"heap_inuse"`
	// 堆释放内存（字节）
	HeapReleased   uint64  `json:"heap_released"`
	// 堆对象数量
	HeapObjects    uint64  `json:"heap_objects"`
	// GC次数
	NumGC          uint32  `json:"num_gc"`
	// 上次GC时间
	LastGC         time.Time `json:"last_gc"`
	// GC暂停时间（纳秒）
	PauseTotalNs   uint64  `json:"pause_total_ns"`
	// 内存使用率
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
}

// DatabaseStats 数据库统计信息
type DatabaseStats struct {
	// 连接池统计
	OpenConnections     int           `json:"open_connections"`
	InUseConnections    int           `json:"in_use_connections"`
	IdleConnections     int           `json:"idle_connections"`
	// 查询统计
	TotalQueries        int64         `json:"total_queries"`
	SlowQueries         int64         `json:"slow_queries"`
	AvgQueryTime        time.Duration `json:"avg_query_time"`
	// 数据库大小
	DatabaseSize        int64         `json:"database_size"`
	// 表统计
	TableStats          []TableStat   `json:"table_stats"`
}

// TableStat 表统计信息
type TableStat struct {
	TableName    string `json:"table_name"`
	RowCount     int64  `json:"row_count"`
	SizeBytes    int64  `json:"size_bytes"`
	IndexCount   int    `json:"index_count"`
}

// CacheStats 缓存统计信息
type CacheStats struct {
	// 缓存命中率
	HitRate        float64 `json:"hit_rate"`
	// 缓存大小
	CacheSize      int     `json:"cache_size"`
	// 缓存条目数
	EntryCount     int     `json:"entry_count"`
	// 过期条目数
	ExpiredEntries int     `json:"expired_entries"`
	// 内存使用（字节）
	MemoryUsage    int64   `json:"memory_usage"`
}

// SystemStats 系统统计信息
type SystemStats struct {
	// Goroutine数量
	NumGoroutine   int     `json:"num_goroutine"`
	// CPU核心数
	NumCPU         int     `json:"num_cpu"`
	// 运行时间
	Uptime         time.Duration `json:"uptime"`
	// Go版本
	GoVersion      string  `json:"go_version"`
	// 操作系统
	OS             string  `json:"os"`
	// 架构
	Arch           string  `json:"arch"`
}

// PerformanceMonitor 性能监控器
type PerformanceMonitor struct {
	metrics        *PerformanceMetrics
	mutex          sync.RWMutex
	startTime      time.Time
	queryCounter   int64
	slowQueryCount int64
	totalQueryTime time.Duration
	isRunning      bool
	stopChan       chan struct{}
}

// NewPerformanceMonitor 创建新的性能监控器
func NewPerformanceMonitor() *PerformanceMonitor {
	return &PerformanceMonitor{
		startTime: time.Now(),
		stopChan:  make(chan struct{}),
	}
}

// Start 启动性能监控
func (pm *PerformanceMonitor) Start(ctx context.Context) {
	pm.mutex.Lock()
	if pm.isRunning {
		pm.mutex.Unlock()
		return
	}
	pm.isRunning = true
	pm.mutex.Unlock()

	// 启动监控协程
	go pm.monitorLoop(ctx)
	
	log.Println("性能监控器已启动")
}

// Stop 停止性能监控
func (pm *PerformanceMonitor) Stop() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	
	if !pm.isRunning {
		return
	}
	
	pm.isRunning = false
	close(pm.stopChan)
	
	log.Println("性能监控器已停止")
}

// monitorLoop 监控循环
func (pm *PerformanceMonitor) monitorLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second) // 每30秒收集一次指标
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pm.stopChan:
			return
		case <-ticker.C:
			pm.collectMetrics()
		}
	}
}

// collectMetrics 收集性能指标
func (pm *PerformanceMonitor) collectMetrics() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	metrics := &PerformanceMetrics{
		MemoryUsage:   pm.collectMemoryStats(),
		DatabaseStats: pm.collectDatabaseStats(),
		CacheStats:    pm.collectCacheStats(),
		SystemStats:   pm.collectSystemStats(),
		Timestamp:     time.Now(),
	}

	pm.metrics = metrics

	// 检查内存使用情况，如果过高则触发GC
	if metrics.MemoryUsage.MemoryUsagePercent > 80.0 {
		logging.L().Warn("内存使用率过高，触发垃圾回收",
			slog.Float64("memory_percent", metrics.MemoryUsage.MemoryUsagePercent),
			slog.Float64("alloc_mb", float64(metrics.MemoryUsage.Alloc)/1024/1024),
		)
		runtime.GC()
		debug.FreeOSMemory()
	}

	// 记录性能指标
	pm.logPerformanceMetrics(metrics)
}

// collectMemoryStats 收集内存统计信息
func (pm *PerformanceMonitor) collectMemoryStats() MemoryStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 计算内存使用率
	var memUsagePercent float64
	if m.Sys > 0 {
		memUsagePercent = float64(m.Alloc) / float64(m.Sys) * 100
	}

	var lastGC time.Time
	if m.LastGC > 0 {
		lastGC = time.Unix(0, int64(m.LastGC))
	}

	return MemoryStats{
		Alloc:              m.Alloc,
		TotalAlloc:         m.TotalAlloc,
		Sys:                m.Sys,
		Lookups:            m.Lookups,
		Mallocs:            m.Mallocs,
		Frees:              m.Frees,
		HeapAlloc:          m.HeapAlloc,
		HeapSys:            m.HeapSys,
		HeapIdle:           m.HeapIdle,
		HeapInuse:          m.HeapInuse,
		HeapReleased:       m.HeapReleased,
		HeapObjects:        m.HeapObjects,
		NumGC:              m.NumGC,
		LastGC:             lastGC,
		PauseTotalNs:       m.PauseTotalNs,
		MemoryUsagePercent: memUsagePercent,
	}
}

// collectDatabaseStats 收集数据库统计信息
func (pm *PerformanceMonitor) collectDatabaseStats() DatabaseStats {
	stats := DatabaseStats{
		TotalQueries: pm.queryCounter,
		SlowQueries:  pm.slowQueryCount,
	}

	// 计算平均查询时间
	if pm.queryCounter > 0 {
		stats.AvgQueryTime = pm.totalQueryTime / time.Duration(pm.queryCounter)
	}

	// 获取数据库连接池统计
	if database.DB != nil {
		if sqlDB, err := database.DB.DB(); err == nil {
			dbStats := sqlDB.Stats()
			stats.OpenConnections = dbStats.OpenConnections
			stats.InUseConnections = dbStats.InUse
			stats.IdleConnections = dbStats.Idle
		}

		// 获取表统计信息
		stats.TableStats = pm.collectTableStats()
		
		// 获取数据库文件大小
		stats.DatabaseSize = pm.getDatabaseSize()
	}

	return stats
}

// collectTableStats 收集表统计信息
func (pm *PerformanceMonitor) collectTableStats() []TableStat {
	var tableStats []TableStat

	if database.DB == nil {
		return tableStats
	}

	tables := []string{"categories", "sites", "audit_logs"}
	
	for _, tableName := range tables {
		var count int64
		if err := database.DB.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName)).Scan(&count).Error; err != nil {
			log.Printf("获取表 %s 行数失败: %v", tableName, err)
			continue
		}

		// 获取表大小（SQLite特定查询）
		var pageCount, pageSize int64
		database.DB.Raw("PRAGMA page_count").Scan(&pageCount)
		database.DB.Raw("PRAGMA page_size").Scan(&pageSize)
		
		// 估算表大小（简化计算）
		estimatedSize := (pageCount * pageSize) / int64(len(tables))

		// 获取索引数量
		var indexCount int
		database.DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND tbl_name=?", tableName).Scan(&indexCount)

		tableStats = append(tableStats, TableStat{
			TableName:  tableName,
			RowCount:   count,
			SizeBytes:  estimatedSize,
			IndexCount: indexCount,
		})
	}

	return tableStats
}

// getDatabaseSize 获取数据库文件大小
func (pm *PerformanceMonitor) getDatabaseSize() int64 {
	var size int64
	if database.DB != nil {
		// SQLite特定查询获取数据库大小
		database.DB.Raw("SELECT page_count * page_size as size FROM pragma_page_count(), pragma_page_size()").Scan(&size)
	}
	return size
}

// collectCacheStats 收集缓存统计信息
func (pm *PerformanceMonitor) collectCacheStats() CacheStats {
	// 这里需要从缓存管理器获取统计信息
	// 暂时返回默认值，后续会集成实际的缓存统计
	return CacheStats{
		HitRate:        0.0,
		CacheSize:      0,
		EntryCount:     0,
		ExpiredEntries: 0,
		MemoryUsage:    0,
	}
}

// collectSystemStats 收集系统统计信息
func (pm *PerformanceMonitor) collectSystemStats() SystemStats {
	return SystemStats{
		NumGoroutine: runtime.NumGoroutine(),
		NumCPU:       runtime.NumCPU(),
		Uptime:       time.Since(pm.startTime),
		GoVersion:    runtime.Version(),
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
	}
}

// logPerformanceMetrics 记录性能指标。
// 每 30 秒采集一次，属于内部运行指标，正常情况下已有 /metrics 端点供 Prometheus 采集，
// 因此用 debug 级别，避免 INFO 日志被周期性的采样数据淹没。
func (pm *PerformanceMonitor) logPerformanceMetrics(metrics *PerformanceMetrics) {
	logging.L().Debug("性能采样",
		slog.Float64("memory_alloc_mb", float64(metrics.MemoryUsage.Alloc)/1024/1024),
		slog.Float64("memory_percent", metrics.MemoryUsage.MemoryUsagePercent),
		slog.Int("goroutines", metrics.SystemStats.NumGoroutine),
		slog.Int("db_in_use", metrics.DatabaseStats.InUseConnections),
		slog.Int("db_open", metrics.DatabaseStats.OpenConnections),
		slog.Int64("db_queries", int64(metrics.DatabaseStats.TotalQueries)),
		slog.Int64("db_slow_queries", int64(metrics.DatabaseStats.SlowQueries)),
	)
}

// GetMetrics 获取当前性能指标
func (pm *PerformanceMonitor) GetMetrics() *PerformanceMetrics {
	pm.mutex.RLock()
	defer pm.mutex.RUnlock()
	
	if pm.metrics == nil {
		// 如果还没有收集过指标，立即收集一次
		pm.mutex.RUnlock()
		pm.collectMetrics()
		pm.mutex.RLock()
	}
	
	return pm.metrics
}

// RecordQuery 记录查询统计
func (pm *PerformanceMonitor) RecordQuery(duration time.Duration) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	
	pm.queryCounter++
	pm.totalQueryTime += duration
	
	// 如果查询时间超过100ms，记录为慢查询
	if duration > 100*time.Millisecond {
		pm.slowQueryCount++
		log.Printf("慢查询检测: 查询耗时 %v", duration)
	}
}

// OptimizeMemory 优化内存使用
func (pm *PerformanceMonitor) OptimizeMemory() {
	log.Println("开始内存优化...")
	
	// 强制垃圾回收
	runtime.GC()
	
	// 释放未使用的内存给操作系统
	debug.FreeOSMemory()
	
	// 设置GC目标百分比（降低内存使用）
	debug.SetGCPercent(50)
	
	log.Println("内存优化完成")
}

// GetMemoryUsage 获取当前内存使用情况
func (pm *PerformanceMonitor) GetMemoryUsage() MemoryStats {
	return pm.collectMemoryStats()
}

// IsHealthy 检查系统健康状况
func (pm *PerformanceMonitor) IsHealthy() bool {
	metrics := pm.GetMetrics()
	if metrics == nil {
		return false
	}
	
	// 检查内存使用率
	if metrics.MemoryUsage.MemoryUsagePercent > 90.0 {
		return false
	}
	
	// 检查Goroutine数量
	if metrics.SystemStats.NumGoroutine > 1000 {
		return false
	}
	
	// 检查数据库连接
	if metrics.DatabaseStats.OpenConnections > 10 {
		return false
	}
	
	return true
}

// 确保PerformanceMonitor实现了PerformanceRecorder接口
var _ interfaces.PerformanceRecorder = (*PerformanceMonitor)(nil)

// 全局性能监控器实例
var globalMonitor *PerformanceMonitor
var monitorOnce sync.Once

// GetGlobalMonitor 获取全局性能监控器实例
func GetGlobalMonitor() *PerformanceMonitor {
	monitorOnce.Do(func() {
		globalMonitor = NewPerformanceMonitor()
	})
	return globalMonitor
}

// InitializeQueryOptimizer 初始化查询优化器与性能监控器的连接
func InitializeQueryOptimizer() {
	optimizer := database.GetGlobalQueryOptimizer()
	if optimizer != nil {
		monitor := GetGlobalMonitor()
		optimizer.SetPerformanceRecorder(monitor)
	}
}