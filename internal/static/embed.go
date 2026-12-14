package static

import (
	"embed"
	"io"
	"io/fs"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/etag"
)

// 嵌入静态文件
// 使用 all: 前缀，否则 Vite 生成的以 _ 开头的共享 chunk 会被 Go 忽略
//
//go:embed all:web
var embeddedFiles embed.FS

// StaticConfig 静态文件服务配置
type StaticConfig struct {
	// 是否启用压缩
	EnableCompression bool
	// 是否启用ETag
	EnableETag bool
	// 缓存控制头
	CacheControl string
	// 最大缓存时间（秒）
	MaxAge int
	// 是否启用开发模式（从文件系统读取而不是嵌入文件）
	DevMode bool
	// 开发模式下的根目录
	DevRoot string
}

// DefaultStaticConfig 默认静态文件配置
var DefaultStaticConfig = StaticConfig{
	EnableCompression: true,
	EnableETag:        true,
	CacheControl:      "public, max-age=86400", // 24小时
	MaxAge:            86400,                   // 24小时
	DevMode:           false,
	DevRoot:           "./web",
}

// SetupStaticFileServer 设置静态文件服务器
func SetupStaticFileServer(app *fiber.App, config StaticConfig) error {
	// 如果是开发模式，使用文件系统
	if config.DevMode {
		return setupDevStaticServer(app, config)
	}

	// 生产模式使用嵌入文件
	return setupEmbeddedStaticServer(app, config)
}

// setupEmbeddedStaticServer 设置嵌入文件静态服务器
func setupEmbeddedStaticServer(app *fiber.App, config StaticConfig) error {
	// 创建子文件系统，去掉 "web/" 前缀
	webFS, err := fs.Sub(embeddedFiles, "web")
	if err != nil {
		return err
	}

	// 设置压缩中间件
	if config.EnableCompression {
		app.Use(compress.New(compress.Config{
			Level: compress.LevelBestSpeed,
		}))
	}

	// 设置ETag中间件
	if config.EnableETag {
		app.Use(etag.New())
	}

	// 静态文件处理中间件
	// 说明：直接读取 embed 文件并交给响应体，不额外做内存缓存。
	// 曾尝试用 map 缓存文件内容，但响应体底层是复用缓冲，
	// 缓存与 fasthttp 的缓冲回收叠加会导致不同文件内容互相污染，
	// 命中错误 MIME 与内容；embed 读取本身极快，缓存收益不值得承担该风险。
	app.Use("/", func(c *fiber.Ctx) error {
		path := c.Path()

		// 跳过API路径
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/health") {
			return c.Next()
		}

		// 处理根路径
		if path == "/" {
			path = "/index.html"
		}

		cleanPath := strings.TrimPrefix(path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		file, err := webFS.Open(cleanPath)
		// 允许 /admin/sites 这类前端路由回退到 index.html，
		// 但带扩展名的资源缺失时必须返回 404，否则会把 HTML 当成 JS/CSS 下发
		if err != nil {
			if strings.Contains(filepath.Base(cleanPath), ".") {
				return c.Status(fiber.StatusNotFound).SendString("资源不存在")
			}
			file, err = webFS.Open("index.html")
			if err != nil {
				return c.Status(fiber.StatusNotFound).SendString("文件未找到")
			}
			cleanPath = "index.html"
		}
		defer file.Close()

		content, err := io.ReadAll(file)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("读取文件失败")
		}

		c.Set("Content-Type", GetMimeType(cleanPath))
		c.Set("Cache-Control", getCacheControlForPath(cleanPath, config))
		c.Response().SetBody(content)
		return nil
	})

	return nil
}

// setupDevStaticServer 设置开发模式静态服务器
func setupDevStaticServer(app *fiber.App, config StaticConfig) error {
	// 开发模式下禁用缓存
	app.Static("/", config.DevRoot, fiber.Static{
		Index:    "index.html",
		Browse:   false,
		MaxAge:   0, // 开发模式不缓存
		CacheDuration: 0,
	})

	// 开发模式下的缓存头设置
	app.Use(func(c *fiber.Ctx) error {
		path := c.Path()
		if isStaticResource(path) {
			// 开发模式下禁用缓存
			c.Set("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Set("Pragma", "no-cache")
			c.Set("Expires", "0")
		}
		return c.Next()
	})

	return nil
}

// getCacheControlForPath 根据路径获取缓存控制头
func getCacheControlForPath(path string, config StaticConfig) string {
	// 构建产物文件名带内容哈希，可安全长缓存；
	// 入口 HTML 保持不缓存，保证发版后立刻拿到新的资源引用。
	if strings.HasPrefix(path, "assets/") {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache, must-revalidate"
}

// isStaticResource 判断是否为静态资源
func isStaticResource(path string) bool {
	// 排除API路径
	if strings.HasPrefix(path, "/api/") {
		return false
	}
	if strings.HasPrefix(path, "/health") {
		return false
	}

	// 检查文件扩展名
	ext := filepath.Ext(path)
	staticExts := []string{
		".html", ".css", ".js", ".json",
		".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico",
		".woff", ".woff2", ".ttf", ".eot",
		".pdf", ".txt", ".xml",
	}

	for _, staticExt := range staticExts {
		if ext == staticExt {
			return true
		}
	}

	// 如果没有扩展名，可能是SPA路由，也当作静态资源处理
	return ext == ""
}

// GetMimeType 获取文件的MIME类型
func GetMimeType(filename string) string {
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		// 设置默认MIME类型
		switch ext {
		case ".js":
			return "application/javascript; charset=utf-8"
		case ".css":
			return "text/css; charset=utf-8"
		case ".html":
			return "text/html; charset=utf-8"
		case ".json":
			return "application/json; charset=utf-8"
		case ".svg":
			return "image/svg+xml"
		case ".woff":
			return "font/woff"
		case ".woff2":
			return "font/woff2"
		default:
			return "application/octet-stream"
		}
	}
	return mimeType
}

// GetEmbeddedFile 获取嵌入的文件内容
func GetEmbeddedFile(path string) ([]byte, error) {
	// 确保路径以 web/ 开头
	if !strings.HasPrefix(path, "web/") {
		path = "web/" + strings.TrimPrefix(path, "/")
	}
	return embeddedFiles.ReadFile(path)
}

// ListEmbeddedFiles 列出所有嵌入的文件
func ListEmbeddedFiles() ([]string, error) {
	var files []string
	err := fs.WalkDir(embeddedFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// GetFileInfo 获取嵌入文件的信息
func GetFileInfo(path string) (fs.FileInfo, error) {
	// 确保路径以 web/ 开头
	if !strings.HasPrefix(path, "web/") {
		path = "web/" + strings.TrimPrefix(path, "/")
	}
	
	file, err := embeddedFiles.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	return file.Stat()
}

// StaticFileStats 静态文件统计信息
type StaticFileStats struct {
	TotalFiles    int                    `json:"total_files"`
	TotalSize     int64                  `json:"total_size"`
	FilesByType   map[string]int         `json:"files_by_type"`
	SizesByType   map[string]int64       `json:"sizes_by_type"`
	LastModified  time.Time              `json:"last_modified"`
	CompressionEnabled bool              `json:"compression_enabled"`
	ETagEnabled   bool                   `json:"etag_enabled"`
	CacheConfig   string                 `json:"cache_config"`
}

// GetStaticFileStats 获取静态文件统计信息
func GetStaticFileStats(config StaticConfig) (*StaticFileStats, error) {
	stats := &StaticFileStats{
		FilesByType:        make(map[string]int),
		SizesByType:        make(map[string]int64),
		CompressionEnabled: config.EnableCompression,
		ETagEnabled:        config.EnableETag,
		CacheConfig:        config.CacheControl,
	}

	err := fs.WalkDir(embeddedFiles, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		
		if !d.IsDir() {
			stats.TotalFiles++
			
			// 获取文件信息
			info, err := d.Info()
			if err == nil {
				size := info.Size()
				stats.TotalSize += size
				
				// 更新最后修改时间
				if info.ModTime().After(stats.LastModified) {
					stats.LastModified = info.ModTime()
				}
				
				// 按文件类型统计
				ext := filepath.Ext(path)
				if ext == "" {
					ext = "no-extension"
				}
				stats.FilesByType[ext]++
				stats.SizesByType[ext] += size
			}
		}
		return nil
	})

	return stats, err
}