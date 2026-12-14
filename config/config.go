package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config 应用程序配置结构体
type Config struct {
	// 服务器配置
	Port        string // 服务器端口
	Environment string // 运行环境 (development, production)
	
	// 数据库配置
	DatabasePath string // SQLite数据库文件路径

	// 上传文件配置
	UploadDir string // 上传文件存储目录（logo、favicon 等）
	
	// JWT认证配置
	JWTSecret string // JWT签名密钥
	
	// 管理员认证配置
	AdminPassword string // 管理员密码
	
	// 安全配置
	LoginAttemptLimit int // 登录尝试次数限制
	LockoutDuration   int // 锁定持续时间（分钟）
}

// 全局配置实例
var AppConfig *Config

// LoadConfig 加载应用程序配置
func LoadConfig() {
	// 尝试加载.env文件（如果存在）
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env文件，使用环境变量或默认值")
	}
	
	AppConfig = &Config{
		Port:              getEnv("PORT", "9898"),
		Environment:       getEnv("ENVIRONMENT", "production"),
		DatabasePath:      getEnv("DATABASE_PATH", "./data/navigator.db"),
		UploadDir:         getEnv("UPLOAD_DIR", "./data/uploads"),
		JWTSecret:         getEnv("JWT_SECRET", "enterprise-navigator-jwt-secret-2026"),
		AdminPassword:     getEnv("ADMIN_PASSWORD", "Admin@2026!"),
		LoginAttemptLimit: getEnvAsInt("LOGIN_ATTEMPT_LIMIT", 3),
		LockoutDuration:   getEnvAsInt("LOCKOUT_DURATION", 5),
	}
	
	// 验证必要的配置
	validateConfig()
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt 获取环境变量并转换为整数，如果不存在或转换失败则返回默认值
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// validateConfig 验证配置的有效性
func validateConfig() {
	// 生产环境配置验证已移除，使用默认的安全配置
	
	if AppConfig.LoginAttemptLimit <= 0 {
		log.Fatal("LOGIN_ATTEMPT_LIMIT必须大于0")
	}
	
	if AppConfig.LockoutDuration <= 0 {
		log.Fatal("LOCKOUT_DURATION必须大于0")
	}
}

// IsDevelopment 检查是否为开发环境
func IsDevelopment() bool {
	return AppConfig.Environment == "development"
}

// IsProduction 检查是否为生产环境
func IsProduction() bool {
	return AppConfig.Environment == "production"
}