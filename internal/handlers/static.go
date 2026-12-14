package handlers

import (
	"encoding/base64"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"enterprise-site-navigator/internal/static"

	"github.com/gofiber/fiber/v2"
)

// StaticHandler 静态文件处理器
type StaticHandler struct{}

// NewStaticHandler 创建新的静态文件处理器
func NewStaticHandler() *StaticHandler {
	return &StaticHandler{}
}

// GetStaticFileStats 获取静态文件统计信息
func (h *StaticHandler) GetStaticFileStats(c *fiber.Ctx) error {
	// 获取当前静态文件配置
	config := static.StaticConfig{
		EnableCompression: true,
		EnableETag:        true,
		CacheControl:      "public, max-age=86400",
		MaxAge:            86400,
		DevMode:           false, // 这里应该从配置中读取
	}

	stats, err := static.GetStaticFileStats(config)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "STATS_ERROR",
				"message": "获取静态文件统计信息失败",
				"details": err.Error(),
			},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// ListStaticFiles 列出所有静态文件
func (h *StaticHandler) ListStaticFiles(c *fiber.Ctx) error {
	files, err := static.ListEmbeddedFiles()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "LIST_ERROR",
				"message": "列出静态文件失败",
				"details": err.Error(),
			},
		})
	}

	// 过滤和格式化文件列表
	var formattedFiles []fiber.Map
	for _, file := range files {
		if strings.HasPrefix(file, "web/") {
			// 获取文件信息
			info, err := static.GetFileInfo(file)
			var fileInfo fiber.Map
			if err == nil {
				fileInfo = fiber.Map{
					"path":         strings.TrimPrefix(file, "web/"),
					"full_path":    file,
					"size":         info.Size(),
					"modified":     info.ModTime().Format(time.RFC3339),
					"mime_type":    static.GetMimeType(file),
					"extension":    filepath.Ext(file),
				}
			} else {
				fileInfo = fiber.Map{
					"path":      strings.TrimPrefix(file, "web/"),
					"full_path": file,
					"error":     "无法获取文件信息",
				}
			}
			formattedFiles = append(formattedFiles, fileInfo)
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"files": formattedFiles,
			"total": len(formattedFiles),
		},
	})
}

// ClearStaticCache 清理静态文件缓存
func (h *StaticHandler) ClearStaticCache(c *fiber.Ctx) error {
	// 在实际应用中，这里可能需要清理CDN缓存或其他缓存层
	// 目前我们只是返回成功响应，表示缓存已清理
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message":   "静态文件缓存已清理",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	})
}

// GetFileInfo 获取特定文件信息
func (h *StaticHandler) GetFileInfo(c *fiber.Ctx) error {
	// 获取路径参数并解码
	encodedPath := c.Params("path")
	if encodedPath == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "INVALID_PATH",
				"message": "文件路径不能为空",
			},
		})
	}

	// URL解码路径
	decodedPath, err := url.QueryUnescape(encodedPath)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "DECODE_ERROR",
				"message": "路径解码失败",
				"details": err.Error(),
			},
		})
	}

	// 确保路径安全（防止路径遍历攻击）
	if strings.Contains(decodedPath, "..") || strings.HasPrefix(decodedPath, "/") || strings.Contains(decodedPath, "\\") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "INVALID_PATH",
				"message": "无效的文件路径",
			},
		})
	}

	// 获取文件信息
	info, err := static.GetFileInfo(decodedPath)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "FILE_NOT_FOUND",
				"message": "文件不存在",
				"details": err.Error(),
			},
		})
	}

	// 获取文件内容（仅用于小文件）
	var content string
	var contentBase64 string
	fileSize := info.Size()
	
	if fileSize < 1024*1024 { // 小于1MB的文件才读取内容
		fileContent, err := static.GetEmbeddedFile(decodedPath)
		if err == nil {
			// 检查是否为文本文件
			mimeType := static.GetMimeType(decodedPath)
			if strings.HasPrefix(mimeType, "text/") || 
			   strings.Contains(mimeType, "javascript") || 
			   strings.Contains(mimeType, "json") {
				content = string(fileContent)
			} else {
				// 二进制文件使用base64编码
				contentBase64 = base64.StdEncoding.EncodeToString(fileContent)
			}
		}
	}

	response := fiber.Map{
		"success": true,
		"data": fiber.Map{
			"path":       decodedPath,
			"size":       fileSize,
			"modified":   info.ModTime().Format(time.RFC3339),
			"mime_type":  static.GetMimeType(decodedPath),
			"extension":  filepath.Ext(decodedPath),
			"is_dir":     info.IsDir(),
			"mode":       info.Mode().String(),
		},
	}

	// 添加内容（如果可用）
	if content != "" {
		response["data"].(fiber.Map)["content"] = content
		response["data"].(fiber.Map)["content_type"] = "text"
	} else if contentBase64 != "" {
		response["data"].(fiber.Map)["content_base64"] = contentBase64
		response["data"].(fiber.Map)["content_type"] = "binary"
	} else if fileSize >= 1024*1024 {
		response["data"].(fiber.Map)["content_note"] = "文件过大，未读取内容"
	}

	return c.JSON(response)
}

// GetStaticFileContent 获取静态文件内容（用于调试）
func (h *StaticHandler) GetStaticFileContent(c *fiber.Ctx) error {
	path := c.Query("path")
	if path == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "INVALID_PATH",
				"message": "文件路径不能为空",
			},
		})
	}

	// 安全检查
	if strings.Contains(path, "..") || strings.HasPrefix(path, "/") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "INVALID_PATH",
				"message": "无效的文件路径",
			},
		})
	}

	content, err := static.GetEmbeddedFile(path)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "FILE_NOT_FOUND",
				"message": "文件不存在",
				"details": err.Error(),
			},
		})
	}

	// 设置正确的Content-Type
	mimeType := static.GetMimeType(path)
	c.Set("Content-Type", mimeType)

	return c.Send(content)
}

// OptimizeStaticFiles 优化静态文件（压缩、合并等）
func (h *StaticHandler) OptimizeStaticFiles(c *fiber.Ctx) error {
	// 这是一个占位符方法，用于未来的静态文件优化功能
	// 可以实现CSS/JS压缩、图片优化等功能
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "静态文件优化功能正在开发中",
			"features": []string{
				"CSS/JS压缩",
				"图片优化",
				"文件合并",
				"缓存优化",
			},
		},
	})
}