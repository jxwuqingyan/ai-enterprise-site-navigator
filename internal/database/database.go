package database

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDatabase 初始化数据库连接
func InitDatabase() error {
	// 确保数据库目录存在
	dbPath := config.AppConfig.DatabasePath
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("创建数据库目录失败: %v", err)
	}

	// 配置GORM日志级别
	var logLevel logger.LogLevel
	if config.IsDevelopment() {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	// 打开数据库连接
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 设置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库实例失败: %v", err)
	}

	// SQLite特定配置
	sqlDB.SetMaxOpenConns(1) // SQLite只支持单个写连接
	sqlDB.SetMaxIdleConns(1)

	DB = db
	log.Println("数据库连接成功")

	// 执行数据库迁移
	if err := RunMigrationsWithVersioning(); err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	// 初始化默认数据
	if err := seedDefaultData(); err != nil {
		return fmt.Errorf("初始化默认数据失败: %v", err)
	}

	return nil
}

// runMigrations 执行数据库迁移
func runMigrations() error {
	log.Println("开始数据库迁移...")

	// 自动迁移模型
	err := DB.AutoMigrate(
		&models.Category{},
		&models.Site{},
		&models.AuditLog{},
		&models.SystemSetting{},
	)
	if err != nil {
		return err
	}

	log.Println("数据库迁移完成")
	return nil
}

// seedDefaultData 初始化默认数据
func seedDefaultData() error {
	log.Println("检查并初始化默认数据...")

	// 初始化站点全局配置（单行记录，ID 固定为 1）
	var settingCount int64
	if err := DB.Model(&models.SystemSetting{}).Where("id = ?", 1).Count(&settingCount).Error; err != nil {
		return err
	}
	if settingCount == 0 {
		if err := DB.Create(models.DefaultSystemSetting()).Error; err != nil {
			log.Printf("创建设置站点默认配置失败: %v", err)
		}
	}

	// 检查是否已有分类数据
	var categoryCount int64
	if err := DB.Model(&models.Category{}).Count(&categoryCount).Error; err != nil {
		return err
	}

	// 如果没有分类数据，创建默认分类
	if categoryCount == 0 {
		defaultCategories := []models.Category{
			{
				Name:      "Infra",
				Color:     "#3B82F6",
				Icon:      "server",
				Order:     1,
				IsDefault: false,
			},
			{
				Name:      "云原生",
				Color:     "#10B981",
				Icon:      "cloud",
				Order:     2,
				IsDefault: false,
			},
			{
				Name:      "AI",
				Color:     "#8B5CF6",
				Icon:      "brain",
				Order:     3,
				IsDefault: false,
			},
			{
				Name:      "工具",
				Color:     "#F59E0B",
				Icon:      "tools",
				Order:     4,
				IsDefault: false,
			},
			{
				Name:      "DevOps",
				Color:     "#EF4444",
				Icon:      "code-branch",
				Order:     5,
				IsDefault: false,
			},
			{
				Name:      "可观测",
				Color:     "#06B6D4",
				Icon:      "chart-line",
				Order:     6,
				IsDefault: false,
			},
			{
				Name:      "DB",
				Color:     "#EC4899",
				Icon:      "database",
				Order:     7,
				IsDefault: false,
			},
			{
				Name:      "其他",
				Color:     "#6B7280",
				Icon:      "folder",
				Order:     999,
				IsDefault: true, // 标记为默认分类
			},
		}

		for _, category := range defaultCategories {
			if err := DB.Create(&category).Error; err != nil {
				return fmt.Errorf("创建默认分类失败: %v", err)
			}
		}

		log.Printf("已创建 %d 个默认分类", len(defaultCategories))

		// 获取各个分类
		var infraCategory, cloudNativeCategory, aiCategory, toolCategory, devopsCategory, observabilityCategory, dbCategory models.Category
		DB.Where("name = ?", "Infra").First(&infraCategory)
		DB.Where("name = ?", "云原生").First(&cloudNativeCategory)
		DB.Where("name = ?", "AI").First(&aiCategory)
		DB.Where("name = ?", "工具").First(&toolCategory)
		DB.Where("name = ?", "DevOps").First(&devopsCategory)
		DB.Where("name = ?", "可观测").First(&observabilityCategory)
		DB.Where("name = ?", "DB").First(&dbCategory)

		// 创建示例站点
		defaultSites := []models.Site{
			// Infra 分类
			{
				Name:        "阿里云",
				URL:         "https://www.aliyun.com",
				Description: "阿里云计算平台",
				CategoryID:  infraCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "腾讯云",
				URL:         "https://cloud.tencent.com",
				Description: "腾讯云计算平台",
				CategoryID:  infraCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "华为云",
				URL:         "https://www.huaweicloud.com",
				Description: "华为云计算平台",
				CategoryID:  infraCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "AWS",
				URL:         "https://aws.amazon.com/cn",
				Description: "亚马逊云服务",
				CategoryID:  infraCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			
			// 云原生分类
			{
				Name:        "Kubernetes",
				URL:         "https://kubernetes.io",
				Description: "容器编排平台",
				CategoryID:  cloudNativeCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "Docker Hub",
				URL:         "https://hub.docker.com",
				Description: "Docker 镜像仓库",
				CategoryID:  cloudNativeCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "Helm",
				URL:         "https://helm.sh",
				Description: "Kubernetes 包管理器",
				CategoryID:  cloudNativeCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "Istio",
				URL:         "https://istio.io",
				Description: "服务网格平台",
				CategoryID:  cloudNativeCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			{
				Name:        "Rancher",
				URL:         "https://www.rancher.com",
				Description: "Kubernetes 管理平台",
				CategoryID:  cloudNativeCategory.ID,
				Order:       5,
				IsActive:    true,
			},
			
			// AI 分类
			{
				Name:        "OpenAI",
				URL:         "https://openai.com",
				Description: "人工智能研究实验室",
				CategoryID:  aiCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "Hugging Face",
				URL:         "https://huggingface.co",
				Description: "AI 模型社区",
				CategoryID:  aiCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "TensorFlow",
				URL:         "https://www.tensorflow.org",
				Description: "机器学习框架",
				CategoryID:  aiCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "PyTorch",
				URL:         "https://pytorch.org",
				Description: "深度学习框架",
				CategoryID:  aiCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			
			// 工具分类
			{
				Name:        "GitHub",
				URL:         "https://github.com",
				Description: "代码托管平台",
				CategoryID:  toolCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "GitLab",
				URL:         "https://gitlab.com",
				Description: "DevOps 平台",
				CategoryID:  toolCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "Stack Overflow",
				URL:         "https://stackoverflow.com",
				Description: "开发者问答社区",
				CategoryID:  toolCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "Postman",
				URL:         "https://www.postman.com",
				Description: "API 开发测试工具",
				CategoryID:  toolCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			
			// DevOps 分类
			{
				Name:        "Jenkins",
				URL:         "https://www.jenkins.io",
				Description: "持续集成工具",
				CategoryID:  devopsCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "GitLab CI",
				URL:         "https://docs.gitlab.com/ee/ci",
				Description: "GitLab 持续集成",
				CategoryID:  devopsCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "Ansible",
				URL:         "https://www.ansible.com",
				Description: "自动化运维工具",
				CategoryID:  devopsCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "Terraform",
				URL:         "https://www.terraform.io",
				Description: "基础设施即代码工具",
				CategoryID:  devopsCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			{
				Name:        "ArgoCD",
				URL:         "https://argo-cd.readthedocs.io",
				Description: "GitOps 持续交付工具",
				CategoryID:  devopsCategory.ID,
				Order:       5,
				IsActive:    true,
			},
			
			// 可观测分类
			{
				Name:        "Prometheus",
				URL:         "https://prometheus.io",
				Description: "监控和告警系统",
				CategoryID:  observabilityCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "Grafana",
				URL:         "https://grafana.com",
				Description: "数据可视化平台",
				CategoryID:  observabilityCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "ELK Stack",
				URL:         "https://www.elastic.co",
				Description: "日志分析平台",
				CategoryID:  observabilityCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "Jaeger",
				URL:         "https://www.jaegertracing.io",
				Description: "分布式追踪系统",
				CategoryID:  observabilityCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			
			// DB 分类
			{
				Name:        "MySQL",
				URL:         "https://www.mysql.com",
				Description: "关系型数据库",
				CategoryID:  dbCategory.ID,
				Order:       1,
				IsActive:    true,
			},
			{
				Name:        "PostgreSQL",
				URL:         "https://www.postgresql.org",
				Description: "开源关系型数据库",
				CategoryID:  dbCategory.ID,
				Order:       2,
				IsActive:    true,
			},
			{
				Name:        "Redis",
				URL:         "https://redis.io",
				Description: "内存数据库",
				CategoryID:  dbCategory.ID,
				Order:       3,
				IsActive:    true,
			},
			{
				Name:        "MongoDB",
				URL:         "https://www.mongodb.com",
				Description: "NoSQL 文档数据库",
				CategoryID:  dbCategory.ID,
				Order:       4,
				IsActive:    true,
			},
			{
				Name:        "ClickHouse",
				URL:         "https://clickhouse.com",
				Description: "列式数据库",
				CategoryID:  dbCategory.ID,
				Order:       5,
				IsActive:    true,
			},
		}

		for _, site := range defaultSites {
			if err := DB.Create(&site).Error; err != nil {
				return fmt.Errorf("创建示例站点失败: %v", err)
			}
		}

		log.Printf("已创建 %d 个示例站点", len(defaultSites))
	} else {
		// 如果已有数据，确保至少有一个默认分类
		var defaultCategoryCount int64
		if err := DB.Model(&models.Category{}).Where("is_default = true").Count(&defaultCategoryCount).Error; err != nil {
			return err
		}

		if defaultCategoryCount == 0 {
			// 查找名为"其他"的分类，如果存在则标记为默认
			var otherCategory models.Category
			if err := DB.Where("name = ?", "其他").First(&otherCategory).Error; err == nil {
				otherCategory.IsDefault = true
				if err := DB.Save(&otherCategory).Error; err != nil {
					return fmt.Errorf("标记默认分类失败: %v", err)
				}
				log.Println("已将'其他'分类标记为默认分类")
			} else {
				// 创建默认分类
				defaultCategory := models.Category{
					Name:      "其他",
					Color:     "#6B7280",
					Icon:      "folder",
					Order:     999,
					IsDefault: true,
				}
				if err := DB.Create(&defaultCategory).Error; err != nil {
					return fmt.Errorf("创建默认分类失败: %v", err)
				}
				log.Println("已创建默认分类'其他'")
			}
		}
	}

	return nil
}

// HealthCheck 数据库健康检查
func HealthCheck() error {
	if DB == nil {
		return fmt.Errorf("数据库连接未初始化")
	}
	
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("获取数据库实例失败: %v", err)
	}
	
	// 检查连接是否可用
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("数据库连接测试失败: %v", err)
	}
	
	// 检查表是否存在
	tables := []string{"categories", "sites", "audit_logs"}
	for _, table := range tables {
		var count int
		if err := DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count).Error; err != nil {
			return fmt.Errorf("检查表 %s 失败: %v", table, err)
		}
		if count == 0 {
			return fmt.Errorf("表 %s 不存在", table)
		}
	}
	
	// HEALTHCHECK 每 30 秒调用一次，用 debug 级别避免污染访问日志
	log.Printf("[debug] 数据库健康检查通过")
	return nil
}

// CloseDatabase 关闭数据库连接
func CloseDatabase() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// GetDatabaseStats 获取数据库统计信息
func GetDatabaseStats() (*models.StatsResponse, error) {
	if DB == nil {
		return nil, fmt.Errorf("数据库连接未初始化")
	}
	
	stats := &models.StatsResponse{}
	
	// 统计站点总数
	if err := DB.Model(&models.Site{}).Count(&stats.TotalSites).Error; err != nil {
		return nil, fmt.Errorf("统计站点总数失败: %v", err)
	}
	
	// 统计活跃站点数
	if err := DB.Model(&models.Site{}).Where("is_active = true").Count(&stats.ActiveSites).Error; err != nil {
		return nil, fmt.Errorf("统计活跃站点数失败: %v", err)
	}
	
	// 统计分类总数
	if err := DB.Model(&models.Category{}).Count(&stats.TotalCategories).Error; err != nil {
		return nil, fmt.Errorf("统计分类总数失败: %v", err)
	}
	
	// 统计最近24小时的审计日志数
	if err := DB.Model(&models.AuditLog{}).Where("created_at > ?", time.Now().Add(-24*time.Hour)).Count(&stats.RecentLogs).Error; err != nil {
		return nil, fmt.Errorf("统计审计日志数失败: %v", err)
	}
	
	return stats, nil
}

// ResetDatabase 重置数据库（仅用于开发和测试）
func ResetDatabase() error {
	if DB == nil {
		return fmt.Errorf("数据库连接未初始化")
	}
	
	// 只在开发环境允许重置
	if !config.IsDevelopment() {
		return fmt.Errorf("只能在开发环境重置数据库")
	}
	
	log.Println("警告：正在重置数据库...")
	
	// 删除所有表
	tables := []string{"audit_logs", "sites", "categories"}
	for _, table := range tables {
		if err := DB.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", table)).Error; err != nil {
			return fmt.Errorf("删除表 %s 失败: %v", table, err)
		}
	}
	
	// 重新运行迁移
	if err := runMigrations(); err != nil {
		return fmt.Errorf("重新运行迁移失败: %v", err)
	}
	
	// 重新初始化默认数据
	if err := seedDefaultData(); err != nil {
		return fmt.Errorf("重新初始化默认数据失败: %v", err)
	}
	
	log.Println("数据库重置完成")
	return nil
}

// BackupDatabase 备份数据库
func BackupDatabase(backupPath string) error {
	if DB == nil {
		return fmt.Errorf("数据库连接未初始化")
	}
	
	// 确保备份目录存在
	backupDir := filepath.Dir(backupPath)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("创建备份目录失败: %v", err)
	}
	
	// 获取当前数据库文件路径
	dbPath := config.AppConfig.DatabasePath
	
	// 复制数据库文件
	sourceFile, err := os.Open(dbPath)
	if err != nil {
		return fmt.Errorf("打开源数据库文件失败: %v", err)
	}
	defer sourceFile.Close()
	
	destFile, err := os.Create(backupPath)
	if err != nil {
		return fmt.Errorf("创建备份文件失败: %v", err)
	}
	defer destFile.Close()
	
	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return fmt.Errorf("复制数据库文件失败: %v", err)
	}
	
	log.Printf("数据库备份完成: %s", backupPath)
	return nil
}