package database

import (
	"fmt"
	"log"
	"time"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/models"
	"gorm.io/gorm"
)

// Migration 数据库迁移结构体
type Migration struct {
	ID          uint      `gorm:"primaryKey"`
	Version     string    `gorm:"uniqueIndex;not null"`
	Description string    `gorm:"not null"`
	Applied     bool      `gorm:"default:false"`
	AppliedAt   *time.Time
	CreatedAt   time.Time
}

// MigrationFunc 迁移函数类型
type MigrationFunc func(*gorm.DB) error

// MigrationDefinition 迁移定义
type MigrationDefinition struct {
	Version     string
	Description string
	Up          MigrationFunc
	Down        MigrationFunc
}

// 所有迁移定义
var migrations = []MigrationDefinition{
	{
		Version:     "001_initial_schema",
		Description: "创建初始数据库结构",
		Up:          migration001Up,
		Down:        migration001Down,
	},
	{
		Version:     "002_add_indexes",
		Description: "添加性能优化索引",
		Up:          migration002Up,
		Down:        migration002Down,
	},
	{
		Version:     "003_performance_optimization",
		Description: "性能优化和内存管理增强",
		Up:          migration003Up,
		Down:        migration003Down,
	},
	{
		Version:     "004_site_settings",
		Description: "创建站点全局配置表，支撑 logo、页脚、备案号等品牌配置",
		Up:          migration004Up,
		Down:        migration004Down,
	},
	{
		Version:     "005_site_icon",
		Description: "站点表增加自定义图标字段，用于内网系统无 favicon 时的手动指定",
		Up:          migration005Up,
		Down:        migration005Down,
	},
	{
		Version:     "006_backup_config",
		Description: "备份配置持久化到 system_settings，避免重启后丢失定时备份设置",
		Up:          migration006Up,
		Down:        migration006Down,
	},
	{
		Version:     "007_backup_storage",
		Description: "备份支持上传到 S3 兼容对象存储，配置落库",
		Up:          migration007Up,
		Down:        migration007Down,
	},
}

// RunMigrationsWithVersioning 运行版本化迁移
func RunMigrationsWithVersioning() error {
	// 首先确保迁移表存在
	if err := DB.AutoMigrate(&Migration{}); err != nil {
		return fmt.Errorf("创建迁移表失败: %v", err)
	}

	log.Println("开始运行版本化数据库迁移...")

	for _, migration := range migrations {
		// 检查迁移是否已经应用
		var existingMigration Migration
		result := DB.Where("version = ?", migration.Version).First(&existingMigration)
		
		if result.Error == nil && existingMigration.Applied {
			log.Printf("迁移 %s 已经应用，跳过", migration.Version)
			continue
		}

		log.Printf("应用迁移: %s - %s", migration.Version, migration.Description)
		
		// 开始事务
		tx := DB.Begin()
		if tx.Error != nil {
			return fmt.Errorf("开始事务失败: %v", tx.Error)
		}

		// 执行迁移
		if err := migration.Up(tx); err != nil {
			tx.Rollback()
			return fmt.Errorf("执行迁移 %s 失败: %v", migration.Version, err)
		}

		// 记录迁移状态
		now := time.Now()
		migrationRecord := Migration{
			Version:     migration.Version,
			Description: migration.Description,
			Applied:     true,
			AppliedAt:   &now,
		}

		if result.Error == gorm.ErrRecordNotFound {
			// 创建新记录
			if err := tx.Create(&migrationRecord).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("记录迁移状态失败: %v", err)
			}
		} else {
			// 更新现有记录
			if err := tx.Model(&existingMigration).Updates(migrationRecord).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("更新迁移状态失败: %v", err)
			}
		}

		// 提交事务
		if err := tx.Commit().Error; err != nil {
			return fmt.Errorf("提交迁移事务失败: %v", err)
		}

		log.Printf("迁移 %s 应用成功", migration.Version)
	}

	log.Println("所有数据库迁移完成")
	return nil
}

// migration001Up 初始数据库结构迁移
func migration001Up(tx *gorm.DB) error {
	// 创建基础表结构
	if err := tx.AutoMigrate(
		&models.Category{},
		&models.Site{},
		&models.AuditLog{},
	); err != nil {
		return err
	}

	return nil
}

// migration001Down 回滚初始数据库结构
func migration001Down(tx *gorm.DB) error {
	// 删除表（按依赖关系逆序）
	tables := []string{"audit_logs", "sites", "categories"}
	for _, table := range tables {
		if err := tx.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", table)).Error; err != nil {
			return err
		}
	}
	return nil
}

// migration002Up 添加性能优化索引
func migration002Up(tx *gorm.DB) error {
	// 添加复合索引以优化查询性能
	indexes := []string{
		// 站点表的复合索引
		"CREATE INDEX IF NOT EXISTS idx_sites_category_active ON sites(category_id, is_active) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_sites_active_order ON sites(is_active, `order`) WHERE deleted_at IS NULL",
		
		// 分类表的复合索引
		"CREATE INDEX IF NOT EXISTS idx_categories_default_order ON categories(is_default, `order`) WHERE deleted_at IS NULL",
		
		// 审计日志的复合索引
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_action ON audit_logs(resource, action, created_at)",
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_date_range ON audit_logs(created_at DESC)",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("创建索引失败: %v", err)
		}
	}

	log.Println("性能优化索引创建完成")
	return nil
}

// migration002Down 回滚性能优化索引
func migration002Down(tx *gorm.DB) error {
	// 删除创建的索引
	indexes := []string{
		"DROP INDEX IF EXISTS idx_sites_category_active",
		"DROP INDEX IF EXISTS idx_sites_active_order",
		"DROP INDEX IF EXISTS idx_categories_default_order",
		"DROP INDEX IF EXISTS idx_audit_logs_resource_action",
		"DROP INDEX IF EXISTS idx_audit_logs_date_range",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("删除索引失败: %v", err)
		}
	}

	log.Println("性能优化索引删除完成")
	return nil
}

// migration003Up 性能优化和内存管理增强
func migration003Up(tx *gorm.DB) error {
	// 添加更多性能优化索引
	indexes := []string{
		// 站点表的全文搜索优化索引
		"CREATE INDEX IF NOT EXISTS idx_sites_search_name ON sites(name COLLATE NOCASE) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_sites_search_desc ON sites(description COLLATE NOCASE) WHERE deleted_at IS NULL AND description != ''",
		"CREATE INDEX IF NOT EXISTS idx_sites_url_hash ON sites(url) WHERE deleted_at IS NULL",
		
		// 分类表的搜索优化
		"CREATE INDEX IF NOT EXISTS idx_categories_name_search ON categories(name COLLATE NOCASE) WHERE deleted_at IS NULL",
		
		// 审计日志的时间范围查询优化
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_ip_time ON audit_logs(ip, created_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_audit_logs_resource_id_time ON audit_logs(resource_id, created_at DESC) WHERE resource_id IS NOT NULL",
		
		// 复合索引优化常见查询
		"CREATE INDEX IF NOT EXISTS idx_sites_category_order_active ON sites(category_id, `order`, is_active) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_sites_active_created ON sites(is_active, created_at DESC) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_sites_updated_desc ON sites(updated_at DESC) WHERE deleted_at IS NULL",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("创建性能优化索引失败: %v", err)
		}
	}

	// 优化SQLite配置
	pragmas := []string{
		"PRAGMA journal_mode = WAL",           // 启用WAL模式提高并发性能
		"PRAGMA synchronous = NORMAL",         // 平衡性能和数据安全
		"PRAGMA cache_size = -64000",          // 设置64MB缓存
		"PRAGMA temp_store = MEMORY",          // 临时表存储在内存中
		"PRAGMA mmap_size = 268435456",        // 启用256MB内存映射
		"PRAGMA optimize",                     // 优化查询计划器统计信息
	}

	for _, pragma := range pragmas {
		if err := tx.Exec(pragma).Error; err != nil {
			log.Printf("警告：执行PRAGMA失败: %s, 错误: %v", pragma, err)
			// 不返回错误，因为某些PRAGMA可能在特定SQLite版本中不支持
		}
	}

	log.Println("性能优化和内存管理增强完成")
	return nil
}

// migration003Down 回滚性能优化和内存管理增强
func migration003Down(tx *gorm.DB) error {
	// 删除创建的索引
	indexes := []string{
		"DROP INDEX IF EXISTS idx_sites_search_name",
		"DROP INDEX IF EXISTS idx_sites_search_desc",
		"DROP INDEX IF EXISTS idx_sites_url_hash",
		"DROP INDEX IF EXISTS idx_categories_name_search",
		"DROP INDEX IF EXISTS idx_audit_logs_ip_time",
		"DROP INDEX IF EXISTS idx_audit_logs_resource_id_time",
		"DROP INDEX IF EXISTS idx_sites_category_order_active",
		"DROP INDEX IF EXISTS idx_sites_active_created",
		"DROP INDEX IF EXISTS idx_sites_updated_desc",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("删除性能优化索引失败: %v", err)
		}
	}

	log.Println("性能优化索引回滚完成")
	return nil
}

// GetMigrationStatus 获取迁移状态
func GetMigrationStatus() ([]Migration, error) {
	var migrations []Migration
	if err := DB.Order("created_at ASC").Find(&migrations).Error; err != nil {
		return nil, fmt.Errorf("获取迁移状态失败: %v", err)
	}
	return migrations, nil
}

// RollbackMigration 回滚指定迁移（仅开发环境）
func RollbackMigration(version string) error {
	if !config.IsDevelopment() {
		return fmt.Errorf("只能在开发环境回滚迁移")
	}

	// 查找迁移定义
	var migrationDef *MigrationDefinition
	for _, m := range migrations {
		if m.Version == version {
			migrationDef = &m
			break
		}
	}

	if migrationDef == nil {
		return fmt.Errorf("未找到迁移版本: %s", version)
	}

	// 检查迁移是否已应用
	var migration Migration
	if err := DB.Where("version = ? AND applied = true", version).First(&migration).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("迁移 %s 未应用或不存在", version)
		}
		return fmt.Errorf("查询迁移状态失败: %v", err)
	}

	log.Printf("回滚迁移: %s - %s", version, migrationDef.Description)

	// 开始事务
	tx := DB.Begin()
	if tx.Error != nil {
		return fmt.Errorf("开始事务失败: %v", tx.Error)
	}

	// 执行回滚
	if err := migrationDef.Down(tx); err != nil {
		tx.Rollback()
		return fmt.Errorf("回滚迁移 %s 失败: %v", version, err)
	}

	// 更新迁移状态
	if err := tx.Model(&migration).Update("applied", false).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("更新迁移状态失败: %v", err)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交回滚事务失败: %v", err)
	}

	log.Printf("迁移 %s 回滚成功", version)
	return nil
}
// migration004Up 创建站点全局配置表
func migration004Up(tx *gorm.DB) error {
	return tx.AutoMigrate(&models.SystemSetting{})
}

// migration004Down 回滚站点全局配置表
func migration004Down(tx *gorm.DB) error {
	return tx.Migrator().DropTable(&models.SystemSetting{})
}

// migration005Up 站点表增加 icon_url 字段
func migration005Up(tx *gorm.DB) error {
	if tx.Migrator().HasColumn(&models.Site{}, "icon_url") {
		return nil
	}
	return tx.Migrator().AddColumn(&models.Site{}, "IconURL")
}

// migration005Down 移除站点自定义图标字段
func migration005Down(tx *gorm.DB) error {
	return tx.Migrator().DropColumn(&models.Site{}, "IconURL")
}

// migration006Up 备份配置落库
func migration006Up(tx *gorm.DB) error {
	columns := []string{"BackupEnabled", "BackupTime", "BackupRetentionDays", "BackupPath"}
	for _, column := range columns {
		if tx.Migrator().HasColumn(&models.SystemSetting{}, column) {
			continue
		}
		if err := tx.Migrator().AddColumn(&models.SystemSetting{}, column); err != nil {
			return err
		}
	}
	return nil
}

// migration006Down 移除备份配置字段
func migration006Down(tx *gorm.DB) error {
	columns := []string{"BackupEnabled", "BackupTime", "BackupRetentionDays", "BackupPath"}
	for _, column := range columns {
		if err := tx.Migrator().DropColumn(&models.SystemSetting{}, column); err != nil {
			return err
		}
	}
	return nil
}

// migration007Up 对象存储配置落库
func migration007Up(tx *gorm.DB) error {
	columns := []string{
		"StorageEnabled", "StorageProvider", "StorageEndpoint", "StorageBucket",
		"StorageRegion", "StorageAccessKey", "StorageSecretKey", "StoragePrefix", "StorageKeepLocal",
	}
	for _, column := range columns {
		if tx.Migrator().HasColumn(&models.SystemSetting{}, column) {
			continue
		}
		if err := tx.Migrator().AddColumn(&models.SystemSetting{}, column); err != nil {
			return err
		}
	}
	return nil
}

// migration007Down 移除对象存储配置字段
func migration007Down(tx *gorm.DB) error {
	columns := []string{
		"StorageEnabled", "StorageProvider", "StorageEndpoint", "StorageBucket",
		"StorageRegion", "StorageAccessKey", "StorageSecretKey", "StoragePrefix", "StorageKeepLocal",
	}
	for _, column := range columns {
		if err := tx.Migrator().DropColumn(&models.SystemSetting{}, column); err != nil {
			return err
		}
	}
	return nil
}
