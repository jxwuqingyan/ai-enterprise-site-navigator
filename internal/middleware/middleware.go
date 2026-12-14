package middleware

import (
	"fmt"
	"log"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/logging"
	"enterprise-site-navigator/internal/metrics"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"
)

// SetupMiddleware 设置所有中间件
func SetupMiddleware(app *fiber.App) {
	// 恢复中间件 - 捕获panic并恢复
	app.Use(recover.New(recover.Config{
		EnableStackTrace: config.IsDevelopment(),
	}))

	// 请求ID中间件 - 为每个请求生成唯一ID
	app.Use(requestid.New())

	// 禁用响应缓存中间件
	// app.Use(NewResponseCacheMiddleware())

	// 禁用压缩中间件（避免内容解码错误）
	// app.Use(NewCompressionMiddleware())

	// 禁用缓存 - 强制不使用缓存
	app.Use(NoCacheMiddleware())

	// 禁用ETag中间件
	// app.Use(ETagMiddleware())

	// 访问日志：结构化输出到 stdout，便于采集与检索
	app.Use(AccessLog())

	// CORS中间件 - 处理跨域请求
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: false,
		MaxAge:           86400, // 24小时
	}))

	// 请求指标采集，供 Prometheus 抓取
	app.Use(MetricsCollector())

	// 安全头中间件
	app.Use(SecurityHeaders())

	// 速率限制中间件（仅在生产环境）
	if config.IsProduction() {
		app.Use(RateLimit())
	}
}

// SecurityHeaders 安全头中间件
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 设置安全相关的HTTP头
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// 在生产环境中启用HSTS
		if config.IsProduction() {
			c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		
		return c.Next()
	}
}

// RateLimit 速率限制中间件
func RateLimit() fiber.Handler {
	// 简单的内存存储，生产环境建议使用Redis
	requests := make(map[string][]time.Time)
	var mu sync.RWMutex // 读写锁保护并发访问
	
	// 配置参数
	const (
		maxRequests = 300        // 每分钟最多300次请求（提高限制）
		timeWindow  = time.Minute // 时间窗口
	)
	
	return func(c *fiber.Ctx) error {
		// 静态资源（含大量带 hash 的 chunk）不计入限流，
		// 否则移动端首次加载 50+ 资源就可能触发限制，把页面拦成 JSON
		if !strings.HasPrefix(c.Path(), "/api/") {
			return c.Next()
		}

		ip := c.IP()
		now := time.Now()
		
		// 使用写锁保护清理和更新操作
		mu.Lock()
		defer mu.Unlock()
		
		// 清理过期的请求记录
		if times, exists := requests[ip]; exists {
			var validTimes []time.Time
			for _, t := range times {
				if now.Sub(t) < timeWindow {
					validTimes = append(validTimes, t)
				}
			}
			requests[ip] = validTimes
		}
		
		// 检查请求频率
		if len(requests[ip]) >= maxRequests {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "请求过于频繁，请稍后再试",
				},
			})
		}
		
		// 记录当前请求
		requests[ip] = append(requests[ip], now)
		
		return c.Next()
	}
}

// ErrorHandler 全局错误处理中间件
func ErrorHandler(c *fiber.Ctx, err error) error {
	// 默认错误码
	code := fiber.StatusInternalServerError
	message := "服务器内部错误"
	
	// 根据错误类型设置响应码和消息
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}
	
	// 记录错误日志
	log.Printf("错误: %v | 路径: %s | 方法: %s | IP: %s", 
		err, c.Path(), c.Method(), c.IP())
	
	// 返回错误响应
	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":      getErrorCode(code),
			"message":   message,
			"timestamp": time.Now().Format(time.RFC3339),
		},
	})
}

// getErrorCode 根据HTTP状态码获取错误代码
func getErrorCode(statusCode int) string {
	switch statusCode {
	case fiber.StatusBadRequest:
		return "BAD_REQUEST"
	case fiber.StatusUnauthorized:
		return "UNAUTHORIZED"
	case fiber.StatusForbidden:
		return "FORBIDDEN"
	case fiber.StatusNotFound:
		return "NOT_FOUND"
	case fiber.StatusConflict:
		return "CONFLICT"
	case fiber.StatusUnprocessableEntity:
		return "VALIDATION_ERROR"
	case fiber.StatusTooManyRequests:
		return "RATE_LIMIT_EXCEEDED"
	case fiber.StatusInternalServerError:
		return "INTERNAL_SERVER_ERROR"
	case fiber.StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	default:
		return "UNKNOWN_ERROR"
	}
}

// LoginAttempt 登录尝试记录
type LoginAttempt struct {
	Count     int       // 尝试次数
	LastTry   time.Time // 最后尝试时间
	LockedUntil time.Time // 锁定到期时间
}

// LoginAttemptTracker 登录尝试跟踪器
type LoginAttemptTracker struct {
	attempts map[string]*LoginAttempt // IP地址到登录尝试的映射
	mutex    sync.RWMutex             // 读写锁保护并发访问
}

// 全局登录尝试跟踪器实例
var loginTracker = &LoginAttemptTracker{
	attempts: make(map[string]*LoginAttempt),
}

// JWTProtected JWT认证中间件 - 保护需要认证的路由
func JWTProtected() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:   []byte(config.AppConfig.JWTSecret),
		ErrorHandler: jwtErrorHandler,
		TokenLookup:  "header:Authorization,cookie:jwt", // 支持从Header或Cookie中获取令牌
		AuthScheme:   "Bearer",                          // 使用Bearer认证方案
		ContextKey:   "jwt",                             // 在上下文中存储JWT的键名
	})
}

// jwtErrorHandler JWT错误处理函数
func jwtErrorHandler(c *fiber.Ctx, err error) error {
	// 记录认证失败日志
	log.Printf("JWT认证失败: %v | 路径: %s | IP: %s", err, c.Path(), c.IP())
	
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":      "UNAUTHORIZED",
			"message":   "认证失败，请重新登录",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	})
}

// GenerateJWT 生成JWT令牌
func GenerateJWT() (string, int64, error) {
	// 设置令牌过期时间（24小时）
	expirationTime := time.Now().Add(24 * time.Hour)
	
	// 创建JWT声明
	claims := jwt.MapClaims{
		"authorized": true,                           // 授权标识
		"role":       "admin",                       // 用户角色
		"exp":        expirationTime.Unix(),         // 过期时间
		"iat":        time.Now().Unix(),             // 签发时间
		"iss":        "enterprise-site-navigator",   // 签发者
	}
	
	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	// 使用密钥签名令牌
	tokenString, err := token.SignedString([]byte(config.AppConfig.JWTSecret))
	if err != nil {
		return "", 0, err
	}
	
	return tokenString, expirationTime.Unix(), nil
}

// ValidateJWT 验证JWT令牌
func ValidateJWT(tokenString string) (*jwt.Token, error) {
	// 解析令牌
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "无效的签名方法")
		}
		return []byte(config.AppConfig.JWTSecret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	// 验证令牌有效性
	if !token.Valid {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "令牌无效")
	}
	
	// 验证声明
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		// 检查是否已过期
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "令牌已过期")
			}
		}
		
		// 检查授权标识
		if authorized, ok := claims["authorized"].(bool); !ok || !authorized {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "令牌未授权")
		}
	} else {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "无效的令牌声明")
	}
	
	return token, nil
}

// ValidatePassword 验证管理员密码
func ValidatePassword(password string) bool {
	return password == config.AppConfig.AdminPassword
}

// UpdatePassword 更新管理员密码
func UpdatePassword(newPassword string) error {
	// 验证新密码长度
	if len(newPassword) < 6 {
		return fmt.Errorf("密码长度至少需要6个字符")
	}
	
	// 更新配置中的密码
	config.AppConfig.AdminPassword = newPassword
	
	// 注意: 这里只是更新了内存中的密码
	// 如果需要持久化,应该写入配置文件或数据库
	// 但由于当前系统使用环境变量配置,重启后会恢复原密码
	// 建议在生产环境中将密码存储在数据库中
	
	return nil
}

// RecordLoginAttempt 记录登录尝试
func RecordLoginAttempt(ip string, success bool) {
	loginTracker.mutex.Lock()
	defer loginTracker.mutex.Unlock()
	
	now := time.Now()
	
	// 获取或创建登录尝试记录
	attempt, exists := loginTracker.attempts[ip]
	if !exists {
		attempt = &LoginAttempt{
			Count:   0,
			LastTry: now,
		}
		loginTracker.attempts[ip] = attempt
	}
	
	if success {
		// 登录成功，重置计数器
		attempt.Count = 0
		attempt.LockedUntil = time.Time{}
	} else {
		// 登录失败，增加计数器
		attempt.Count++
		attempt.LastTry = now
		
		// 如果达到最大尝试次数，设置锁定时间
		if attempt.Count >= config.AppConfig.LoginAttemptLimit {
			attempt.LockedUntil = now.Add(time.Duration(config.AppConfig.LockoutDuration) * time.Minute)
			log.Printf("IP %s 因连续登录失败被锁定到 %v", ip, attempt.LockedUntil)
		}
	}
}

// IsIPLocked 检查IP是否被锁定
func IsIPLocked(ip string) (bool, time.Time) {
	loginTracker.mutex.RLock()
	defer loginTracker.mutex.RUnlock()
	
	attempt, exists := loginTracker.attempts[ip]
	if !exists {
		return false, time.Time{}
	}
	
	now := time.Now()
	
	// 如果锁定时间已过，重置计数器
	if !attempt.LockedUntil.IsZero() && now.After(attempt.LockedUntil) {
		// 需要获取写锁来修改数据
		loginTracker.mutex.RUnlock()
		loginTracker.mutex.Lock()
		attempt.Count = 0
		attempt.LockedUntil = time.Time{}
		loginTracker.mutex.Unlock()
		loginTracker.mutex.RLock()
		return false, time.Time{}
	}
	
	// 检查是否仍在锁定期内
	if !attempt.LockedUntil.IsZero() && now.Before(attempt.LockedUntil) {
		return true, attempt.LockedUntil
	}
	
	return false, time.Time{}
}

// GetRemainingAttempts 获取剩余登录尝试次数
func GetRemainingAttempts(ip string) int {
	loginTracker.mutex.RLock()
	defer loginTracker.mutex.RUnlock()
	
	attempt, exists := loginTracker.attempts[ip]
	if !exists {
		return config.AppConfig.LoginAttemptLimit
	}
	
	remaining := config.AppConfig.LoginAttemptLimit - attempt.Count
	if remaining < 0 {
		return 0
	}
	return remaining
}

// CleanupExpiredAttempts 清理过期的登录尝试记录（定期调用）
func CleanupExpiredAttempts() {
	loginTracker.mutex.Lock()
	defer loginTracker.mutex.Unlock()
	
	now := time.Now()
	cutoff := now.Add(-24 * time.Hour) // 清理24小时前的记录
	
	for ip, attempt := range loginTracker.attempts {
		// 如果记录太旧且未被锁定，则删除
		if attempt.LastTry.Before(cutoff) && (attempt.LockedUntil.IsZero() || now.After(attempt.LockedUntil)) {
			delete(loginTracker.attempts, ip)
		}
	}
}

// StartCleanupRoutine 启动清理例程
func StartCleanupRoutine() {
	go func() {
		ticker := time.NewTicker(1 * time.Hour) // 每小时清理一次
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				CleanupExpiredAttempts()
			}
		}
	}()
}

// ResetLoginTracker 重置登录尝试跟踪器（仅用于测试）
func ResetLoginTracker() {
	loginTracker.mutex.Lock()
	defer loginTracker.mutex.Unlock()
	
	loginTracker.attempts = make(map[string]*LoginAttempt)
}
// AccessLog 输出结构化访问日志。
// 健康检查与指标抓取这类高频探针降到 debug，避免污染访问日志；
// 5xx 记为 error，4xx 记为 warn，便于按级别筛选与告警。
func AccessLog() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		method := strings.Clone(c.Method())
		path := strings.Clone(c.Path())
		ip := c.IP()
		requestID := c.Get("X-Request-ID")

		err := c.Next()

		status := c.Response().StatusCode()
		latency := time.Since(start)
		route := c.Route().Path
		ua := c.Get("User-Agent")

		attrs := []any{
			slog.String("http_method", method),
			slog.String("http_path", path),
			slog.String("route", route),
			slog.Int("status", status),
			slog.Float64("latency_ms", float64(latency.Microseconds())/1000),
			slog.Int("bytes", len(c.Response().Body())),
			slog.String("client_ip", ip),
		}
		if requestID != "" {
			attrs = append(attrs, slog.String("request_id", requestID))
		}
		if ua != "" {
			attrs = append(attrs, slog.String("user_agent", ua))
		}

		// 只在 debug 级别记录的高频流量：
		//   1) 探针：健康检查、指标抓取、blackbox 探测
		//   2) 静态资源与上传文件：一次页面加载就会产生几十条，属于噪音
		// LOG_LEVEL 默认 info，这些日志平时完全不输出，排查问题时才打开。
		isProbe := path == "/health" || path == "/metrics" ||
			strings.Contains(ua, "Blackbox") || strings.Contains(ua, "Prometheus")
		isStaticAsset := isStaticPath(path)
		msg := method + " " + path

		switch {
		case isProbe || isStaticAsset:
			logging.L().Debug(msg, attrs...)
		case status >= 500:
			if err != nil {
				attrs = append(attrs, slog.String("error", err.Error()))
			}
			logging.L().Error(msg, attrs...)
		case status >= 400:
			logging.L().Warn(msg, attrs...)
		default:
			logging.L().Info(msg, attrs...)
		}

		return err
	}
}

// MetricsCollector 记录请求数与耗时，供 /metrics 端点输出。
// 在 c.Next() 之后读取路由模板，保证 series 基数固定（不因路径参数爆炸）。
func MetricsCollector() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		// c.Method() 指向 fasthttp 的请求缓冲区，Next() 之后可能已被复用，
		// 必须先复制成独立字符串，否则标签会出现 "GETD" 这类脏值
		method := strings.Clone(c.Method())

		registry := metrics.Default()
		registry.IncInFlight()

		err := c.Next()

		registry.DecInFlight()

		route := c.Route().Path
		if route == "" {
			route = "unmatched"
		}
		registry.Observe(method, route, c.Response().StatusCode(), time.Since(start))

		return err
	}
}

// isStaticPath 判断是否为静态资源或上传文件。
// 这类请求量随页面复杂度线性增长，不适合记录在 INFO 访问日志里。
func isStaticPath(path string) bool {
	if strings.HasPrefix(path, "/assets/") || strings.HasPrefix(path, "/uploads/") {
		return true
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".js", ".mjs", ".css", ".map",
		".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".ico",
		".woff", ".woff2", ".ttf", ".eot":
		return true
	}
	return false
}
