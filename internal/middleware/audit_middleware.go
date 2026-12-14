package middleware

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/gofiber/fiber/v2"
)

// AuditMiddleware 审计日志中间件
func AuditMiddleware() fiber.Handler {
	auditService := services.NewAuditService()

	return func(c *fiber.Ctx) error {
		// 只记录管理API的操作和认证操作
		path := c.Path()
		if !strings.HasPrefix(path, "/api/v1/admin/") && !strings.HasPrefix(path, "/api/v1/auth/") {
			return c.Next()
		}

		// 记录请求开始时间
		startTime := time.Now()

		// 获取请求信息
		method := c.Method()
		ip := c.IP()
		userAgent := c.Get("User-Agent")

		// 读取请求体（如果有）
		var requestBody []byte
		if c.Body() != nil {
			requestBody = make([]byte, len(c.Body()))
			copy(requestBody, c.Body())
		}

		// 继续处理请求
		err := c.Next()

		// 获取响应状态码（在请求处理完成后立即获取）
		statusCode := c.Response().StatusCode()

		// 请求处理完成后记录审计日志
		go func() {
			// 确定操作类型和资源类型
			action, resource := determineActionAndResource(method, path)
			if action == "" || resource == "" {
				return // 不需要记录的操作
			}

			// 构建审计日志详情
			details := map[string]interface{}{
				"method":       method,
				"path":         path,
				"status_code":  statusCode,
				"duration_ms":  time.Since(startTime).Milliseconds(),
				"request_size": len(requestBody),
			}

			// 如果有请求体，尝试解析并添加到详情中
			if len(requestBody) > 0 {
				var requestData interface{}
				if json.Unmarshal(requestBody, &requestData) == nil {
					details["request_data"] = requestData
				}
			}

			// 从路径中提取资源ID
			resourceID := extractResourceID(path)

			// 记录审计日志
			auditService.LogAction(action, resource, resourceID, details, ip, userAgent)
		}()

		return err
	}
}

// determineActionAndResource 根据HTTP方法和路径确定操作类型和资源类型
func determineActionAndResource(method, path string) (string, string) {
	// 站点相关操作
	if strings.Contains(path, "/sites") {
		switch method {
		case "POST":
			if strings.Contains(path, "/batch") {
				return models.AuditActionCreate, models.AuditResourceSite
			}
			return models.AuditActionCreate, models.AuditResourceSite
		case "PUT":
			if strings.Contains(path, "/status") {
				return models.AuditActionUpdate, models.AuditResourceSite
			}
			return models.AuditActionUpdate, models.AuditResourceSite
		case "DELETE":
			if strings.Contains(path, "/batch") {
				return models.AuditActionDelete, models.AuditResourceSite
			}
			return models.AuditActionDelete, models.AuditResourceSite
		}
	}

	// 分类相关操作
	if strings.Contains(path, "/categories") {
		switch method {
		case "POST":
			if strings.Contains(path, "/batch") {
				return models.AuditActionCreate, models.AuditResourceCategory
			}
			return models.AuditActionCreate, models.AuditResourceCategory
		case "PUT":
			return models.AuditActionUpdate, models.AuditResourceCategory
		case "DELETE":
			if strings.Contains(path, "/batch") {
				return models.AuditActionDelete, models.AuditResourceCategory
			}
			return models.AuditActionDelete, models.AuditResourceCategory
		}
	}

	// 认证相关操作
	if strings.Contains(path, "/auth") {
		switch method {
		case "POST":
			if strings.Contains(path, "/login") {
				return models.AuditActionLogin, models.AuditResourceAuth
			}
			if strings.Contains(path, "/logout") {
				return models.AuditActionLogout, models.AuditResourceAuth
			}
		}
	}

	return "", ""
}

// extractResourceID 从路径中提取资源ID
func extractResourceID(path string) uint {
	// 简单的ID提取逻辑，匹配 /resource/:id 模式
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if (part == "sites" || part == "categories") && i+1 < len(parts) {
			// 尝试解析下一个部分为ID
			if id := parseUintFromString(parts[i+1]); id > 0 {
				return id
			}
		}
	}
	return 0
}

// parseUintFromString 尝试将字符串解析为uint
func parseUintFromString(s string) uint {
	// 简单的数字检查
	if s == "" {
		return 0
	}
	
	var result uint
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		result = result*10 + uint(r-'0')
	}
	return result
}

// AuditLogWriter 用于捕获响应内容的写入器
type AuditLogWriter struct {
	fiber.Ctx
	body *bytes.Buffer
}

// Write 实现io.Writer接口
func (w *AuditLogWriter) Write(p []byte) (int, error) {
	w.body.Write(p)
	return len(p), nil
}

// AuditMiddlewareWithResponseCapture 带响应捕获的审计中间件
func AuditMiddlewareWithResponseCapture() fiber.Handler {
	auditService := services.NewAuditService()

	return func(c *fiber.Ctx) error {
		// 只记录管理API的操作和认证操作
		requestPath := c.Path()
		if !strings.HasPrefix(requestPath, "/api/v1/admin/") && !strings.HasPrefix(requestPath, "/api/v1/auth/") {
			return c.Next()
		}

		// 记录请求开始时间
		startTime := time.Now()

		// 获取请求信息
		requestMethod := c.Method()
		requestIP := c.IP()
		requestUserAgent := c.Get("User-Agent")

		// 读取请求体（如果有）
		var requestBody []byte
		if c.Body() != nil {
			requestBody = make([]byte, len(c.Body()))
			copy(requestBody, c.Body())
		}

		// 创建响应捕获器
		responseBuffer := &bytes.Buffer{}

		// 继续处理请求
		err := c.Next()

		// 请求处理完成后记录审计日志
		go func() {
			// 确定操作类型和资源类型
			action, resource := determineActionAndResource(requestMethod, requestPath)
			if action == "" || resource == "" {
				return // 不需要记录的操作
			}

			// 构建审计日志详情
			details := map[string]interface{}{
				"method":       requestMethod,
				"path":         requestPath,
				"status_code":  c.Response().StatusCode(),
				"duration_ms":  time.Since(startTime).Milliseconds(),
				"request_size": len(requestBody),
			}

			// 如果有请求体，尝试解析并添加到详情中
			if len(requestBody) > 0 {
				var requestData interface{}
				if json.Unmarshal(requestBody, &requestData) == nil {
					details["request_data"] = requestData
				}
			}

			// 添加响应信息
			if responseBuffer.Len() > 0 {
				details["response_size"] = responseBuffer.Len()
				// 如果响应是JSON，尝试解析
				var responseData interface{}
				if json.Unmarshal(responseBuffer.Bytes(), &responseData) == nil {
					details["response_data"] = responseData
				}
			}

			// 从路径中提取资源ID
			resourceID := extractResourceID(requestPath)

			// 记录审计日志
			auditService.LogAction(action, resource, resourceID, details, requestIP, requestUserAgent)
		}()

		return err
	}
}

// LogManualAction 手动记录审计日志的辅助函数
func LogManualAction(c *fiber.Ctx, action, resource string, resourceID uint, details interface{}) {
	auditService := services.NewAuditService()
	ip := c.IP()
	userAgent := c.Get("User-Agent")
	
	go func() {
		auditService.LogAction(action, resource, resourceID, details, ip, userAgent)
	}()
}

// LogSiteAction 记录站点操作的辅助函数
func LogSiteAction(c *fiber.Ctx, action string, site *models.Site) {
	auditService := services.NewAuditService()
	ip := c.IP()
	userAgent := c.Get("User-Agent")
	
	go func() {
		auditService.LogSiteAction(action, site, ip, userAgent)
	}()
}

// LogCategoryAction 记录分类操作的辅助函数
func LogCategoryAction(c *fiber.Ctx, action string, category *models.Category) {
	auditService := services.NewAuditService()
	ip := c.IP()
	userAgent := c.Get("User-Agent")
	
	go func() {
		auditService.LogCategoryAction(action, category, ip, userAgent)
	}()
}

// LogAuthAction 记录认证操作的辅助函数
func LogAuthAction(c *fiber.Ctx, action, details string) {
	auditService := services.NewAuditService()
	ip := c.IP()
	userAgent := c.Get("User-Agent")
	
	go func() {
		auditService.LogAuthAction(action, details, ip, userAgent)
	}()
}