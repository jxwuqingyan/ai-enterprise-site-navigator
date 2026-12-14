package interfaces

import "time"

// PerformanceRecorder 性能记录器接口
type PerformanceRecorder interface {
	// RecordQuery 记录查询性能
	RecordQuery(duration time.Duration)
	
	// IsHealthy 检查系统健康状况
	IsHealthy() bool
	
	// OptimizeMemory 优化内存使用
	OptimizeMemory()
}

// QueryPerformanceTracker 查询性能跟踪器接口
type QueryPerformanceTracker interface {
	// TrackQuery 跟踪查询执行
	TrackQuery(queryType string, duration time.Duration)
	
	// GetSlowQueryCount 获取慢查询数量
	GetSlowQueryCount() int64
	
	// GetAverageQueryTime 获取平均查询时间
	GetAverageQueryTime() time.Duration
}