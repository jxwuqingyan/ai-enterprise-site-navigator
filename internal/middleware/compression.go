package middleware

import (
	"compress/gzip"
	"io"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
)

// CompressionConfig 压缩配置
type CompressionConfig struct {
	// 压缩级别 (1-9, 默认6)
	Level int
	// 最小压缩大小（字节，默认1024）
	MinSize int
	// 支持的MIME类型
	MimeTypes []string
	// 是否启用压缩
	Enabled bool
}

// DefaultCompressionConfig 默认压缩配置
var DefaultCompressionConfig = CompressionConfig{
	Level:   6,
	MinSize: 1024,
	MimeTypes: []string{
		"text/html",
		"text/css",
		"text/javascript",
		"application/javascript",
		"application/json",
		"application/xml",
		"text/xml",
		"text/plain",
		"image/svg+xml",
	},
	Enabled: true,
}

// gzipWriterPool gzip写入器池
var gzipWriterPool = sync.Pool{
	New: func() interface{} {
		w, _ := gzip.NewWriterLevel(io.Discard, DefaultCompressionConfig.Level)
		return w
	},
}

// NewCompressionMiddleware 创建压缩中间件
func NewCompressionMiddleware(config ...CompressionConfig) fiber.Handler {
	cfg := DefaultCompressionConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	// 如果未启用压缩，返回空中间件
	if !cfg.Enabled {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	return func(c *fiber.Ctx) error {
		// 检查客户端是否支持gzip
		if !strings.Contains(c.Get("Accept-Encoding"), "gzip") {
			return c.Next()
		}

		// 检查请求方法
		if c.Method() != "GET" && c.Method() != "POST" {
			return c.Next()
		}

		// 执行下一个处理器
		if err := c.Next(); err != nil {
			return err
		}

		// 检查响应大小
		body := c.Response().Body()
		if len(body) < cfg.MinSize {
			return nil
		}

		// 检查MIME类型
		contentType := c.Get("Content-Type")
		if !shouldCompress(contentType, cfg.MimeTypes) {
			return nil
		}

		// 检查是否已经压缩
		if c.Get("Content-Encoding") != "" {
			return nil
		}

		// 执行压缩
		return compressResponse(c, body, cfg.Level)
	}
}

// shouldCompress 检查是否应该压缩指定的MIME类型
func shouldCompress(contentType string, mimeTypes []string) bool {
	if contentType == "" {
		return false
	}

	// 提取主要的MIME类型（去除参数）
	mainType := strings.Split(contentType, ";")[0]
	mainType = strings.TrimSpace(mainType)

	for _, mimeType := range mimeTypes {
		if strings.EqualFold(mainType, mimeType) {
			return true
		}
	}

	return false
}

// compressResponse 压缩响应
func compressResponse(c *fiber.Ctx, body []byte, level int) error {
	// 从池中获取gzip写入器
	gzipWriter := gzipWriterPool.Get().(*gzip.Writer)
	defer gzipWriterPool.Put(gzipWriter)

	// 重置写入器
	gzipWriter.Reset(c.Response().BodyWriter())

	// 设置压缩级别
	if gzipWriter, err := gzip.NewWriterLevel(c.Response().BodyWriter(), level); err == nil {
		defer gzipWriter.Close()

		// 设置响应头
		c.Set("Content-Encoding", "gzip")
		c.Set("Vary", "Accept-Encoding")

		// 写入压缩数据
		if _, err := gzipWriter.Write(body); err != nil {
			return err
		}

		// 清空原始响应体
		c.Response().SetBody(nil)
	}

	return nil
}

// CompressionStats 压缩统计信息
type CompressionStats struct {
	TotalRequests     int64   `json:"total_requests"`
	CompressedRequests int64   `json:"compressed_requests"`
	OriginalBytes     int64   `json:"original_bytes"`
	CompressedBytes   int64   `json:"compressed_bytes"`
	CompressionRatio  float64 `json:"compression_ratio"`
}

// compressionStatsInstance 压缩统计实例
var compressionStatsInstance = &CompressionStats{}
var compressionStatsMutex sync.RWMutex

// UpdateCompressionStats 更新压缩统计
func UpdateCompressionStats(originalSize, compressedSize int64, wasCompressed bool) {
	compressionStatsMutex.Lock()
	defer compressionStatsMutex.Unlock()

	compressionStatsInstance.TotalRequests++
	compressionStatsInstance.OriginalBytes += originalSize

	if wasCompressed {
		compressionStatsInstance.CompressedRequests++
		compressionStatsInstance.CompressedBytes += compressedSize
	} else {
		compressionStatsInstance.CompressedBytes += originalSize
	}

	// 计算压缩比
	if compressionStatsInstance.OriginalBytes > 0 {
		compressionStatsInstance.CompressionRatio = float64(compressionStatsInstance.CompressedBytes) / float64(compressionStatsInstance.OriginalBytes)
	}
}

// GetCompressionStats 获取压缩统计信息
func GetCompressionStats() CompressionStats {
	compressionStatsMutex.RLock()
	defer compressionStatsMutex.RUnlock()

	return *compressionStatsInstance
}

// ResetCompressionStats 重置压缩统计
func ResetCompressionStats() {
	compressionStatsMutex.Lock()
	defer compressionStatsMutex.Unlock()

	compressionStatsInstance = &CompressionStats{}
}