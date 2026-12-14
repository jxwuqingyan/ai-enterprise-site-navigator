package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"
)

// BackupConfig 备份配置
type BackupConfig struct {
	Enabled       bool   `json:"enabled"`        // 是否启用定时备份
	Time          string `json:"time"`           // 备份时间 (HH:MM 格式)
	RetentionDays int    `json:"retention_days"` // 保留天数
	Path          string `json:"path"`           // 备份路径
}

// BackupService 备份服务
type BackupService struct {
	config        *BackupConfig
	storage       StorageConfig
	ticker        *time.Ticker
	stopChan      chan bool
	mu            sync.RWMutex
	isRunning     bool
	lastBackupMin int // 记录上次备份的分钟数,防止重复执行
}

var (
	backupServiceInstance *BackupService
	backupServiceOnce     sync.Once
)

// GetBackupService 获取备份服务单例
func GetBackupService() *BackupService {
	backupServiceOnce.Do(func() {
		backupServiceInstance = &BackupService{
			config: &BackupConfig{
				Enabled:       false,
				Time:          "02:00",
				RetentionDays: 7,
				Path:          "./backups",
			},
			stopChan:      make(chan bool, 1),
			lastBackupMin: -1, // 初始化为-1表示从未执行过
		}
	})
	return backupServiceInstance
}

// GetConfig 获取当前配置
func (s *BackupService) GetConfig() *BackupConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// 返回配置副本
	return &BackupConfig{
		Enabled:       s.config.Enabled,
		Time:          s.config.Time,
		RetentionDays: s.config.RetentionDays,
		Path:          s.config.Path,
	}
}

// UpdateConfig 更新配置
// UpdateConfig 更新配置
// 注意：不要在整个函数内持有写锁。persistConfig / stopScheduler 内部都需要加锁，
// RWMutex 不可重入，一旦重入会直接死锁并拖垮所有读取配置的请求。
func (s *BackupService) UpdateConfig(config *BackupConfig) error {
	// 验证配置
	if config.RetentionDays < 1 || config.RetentionDays > 365 {
		return fmt.Errorf("保留天数必须在1-365之间")
	}
	
	// 验证时间格式
	if _, err := time.Parse("15:04", config.Time); err != nil {
		return fmt.Errorf("时间格式无效，应为 HH:MM 格式")
	}
	
	// 确保备份目录存在
	if err := os.MkdirAll(config.Path, 0755); err != nil {
		return fmt.Errorf("创建备份目录失败: %v", err)
	}
	
	// 拷贝一份，避免与调用方共享指针
	snapshot := &BackupConfig{
		Enabled:       config.Enabled,
		Time:          config.Time,
		RetentionDays: config.RetentionDays,
		Path:          config.Path,
	}

	s.mu.Lock()
	s.config = snapshot
	s.mu.Unlock()

	// 先落库，保证重启后配置不丢
	if err := s.persistConfig(); err != nil {
		return fmt.Errorf("保存备份配置失败: %v", err)
	}

	// 重启定时任务（stop 会阻塞到旧协程收到信号，故放在锁外）
	s.stopScheduler()
	if snapshot.Enabled {
		// 留出一点时间让旧调度协程退出，避免两个调度同时触发备份
		go func() {
			time.Sleep(100 * time.Millisecond)
			s.Start()
		}()
	}

	log.Printf("备份配置已更新: enabled=%v, time=%s, retention=%d days",
		snapshot.Enabled, snapshot.Time, snapshot.RetentionDays)

	return nil
}

// loadConfigFromDB 从 system_settings 读取备份配置
func (s *BackupService) loadConfigFromDB() {
	if database.DB == nil {
		return
	}

	var setting models.SystemSetting
	if err := database.DB.First(&setting, 1).Error; err != nil {
		log.Printf("读取备份配置失败，沿用默认值: %v", err)
		return
	}

	backupTime := setting.BackupTime
	if backupTime == "" {
		backupTime = "02:00"
	}
	retention := setting.BackupRetentionDays
	if retention < 1 || retention > 365 {
		retention = 7
	}
	backupPath := setting.BackupPath
	if backupPath == "" {
		backupPath = "./backups"
	}

	storagePrefix := setting.StoragePrefix
	if storagePrefix == "" {
		storagePrefix = "backups/"
	}

	s.mu.Lock()
	s.config = &BackupConfig{
		Enabled:       setting.BackupEnabled,
		Time:          backupTime,
		RetentionDays: retention,
		Path:          backupPath,
	}
	s.storage = StorageConfig{
		Enabled:   setting.StorageEnabled,
		Provider:  setting.StorageProvider,
		Endpoint:  setting.StorageEndpoint,
		Bucket:    setting.StorageBucket,
		Region:    setting.StorageRegion,
		AccessKey: setting.StorageAccessKey,
		SecretKey: setting.StorageSecretKey,
		Prefix:    storagePrefix,
		KeepLocal: setting.StorageKeepLocal,
	}
	s.mu.Unlock()
}

// persistConfig 将当前配置写入 system_settings
func (s *BackupService) persistConfig() error {
	if database.DB == nil {
		return nil
	}

	s.mu.RLock()
	config := *s.config
	storage := s.storage
	s.mu.RUnlock()

	return database.DB.Model(&models.SystemSetting{}).
		Where("id = ?", 1).
		Updates(map[string]interface{}{
			"backup_enabled":         config.Enabled,
			"backup_time":            config.Time,
			"backup_retention_days":  config.RetentionDays,
			"backup_path":            config.Path,
			"storage_enabled":        storage.Enabled,
			"storage_provider":       storage.Provider,
			"storage_endpoint":       storage.Endpoint,
			"storage_bucket":         storage.Bucket,
			"storage_region":         storage.Region,
			"storage_access_key":     storage.AccessKey,
			"storage_secret_key":     storage.SecretKey,
			"storage_prefix":         storage.Prefix,
			"storage_keep_local":     storage.KeepLocal,
		}).Error
}

// storageConfigLocked 返回对象存储配置副本（调用方需自行持有 s.mu）
func (s *BackupService) storageConfigLocked() StorageConfig {
	return s.storage
}

// GetStorageConfig 读取对象存储配置
func (s *BackupService) GetStorageConfig() StorageConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.storage
}

// UpdateStorageConfig 保存对象存储配置
func (s *BackupService) UpdateStorageConfig(cfg StorageConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	if strings.TrimSpace(cfg.Prefix) == "" {
		cfg.Prefix = "backups/"
	}
	if strings.TrimSpace(cfg.Provider) == "" {
		cfg.Provider = "s3"
	}

	s.mu.Lock()
	s.storage = cfg
	s.mu.Unlock()

	if err := s.persistConfig(); err != nil {
		return fmt.Errorf("保存对象存储配置失败: %v", err)
	}
	return nil
}

// startScheduler 启动定时任务
func (s *BackupService) runScheduler(stop chan bool) {
	log.Println("定时备份服务已启动")
	
	// 计算下次备份时间
	nextBackupTime := s.calculateNextBackupTime()
	log.Printf("下次备份时间: %s", nextBackupTime.Format("2006-01-02 15:04:05"))
	
	// 创建定时器
	ticker := time.NewTicker(1 * time.Minute) // 每分钟检查一次
	s.ticker = ticker
	
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			// 检查是否到达备份时间
			if s.shouldBackupNow(now) {
				log.Println("开始执行定时备份...")
				if err := s.ExecuteBackup(); err != nil {
					log.Printf("定时备份失败: %v", err)
				} else {
					log.Println("定时备份完成")
				}
				
				// 清理旧备份
				if err := s.CleanOldBackups(); err != nil {
					log.Printf("清理旧备份失败: %v", err)
				}
			}
		case <-stop:
			ticker.Stop()
			s.mu.Lock()
			s.isRunning = false
			s.mu.Unlock()
			log.Println("定时备份服务已停止")
			return
		}
	}
}

// stopScheduler 停止定时任务（非阻塞，避免与持有配置锁的协程互相等待）
func (s *BackupService) stopScheduler() {
	s.mu.Lock()
	ch := s.stopChan
	running := s.isRunning
	s.mu.Unlock()

	if !running || ch == nil {
		return
	}

	select {
	case ch <- true:
	default:
	}
}

// calculateNextBackupTime 计算下次备份时间
func (s *BackupService) calculateNextBackupTime() time.Time {
	now := time.Now()
	backupTime, _ := time.Parse("15:04", s.config.Time)
	
	// 构造今天的备份时间
	nextBackup := time.Date(
		now.Year(), now.Month(), now.Day(),
		backupTime.Hour(), backupTime.Minute(), 0, 0,
		now.Location(),
	)
	
	// 如果今天的备份时间已过，则设置为明天
	if nextBackup.Before(now) {
		nextBackup = nextBackup.Add(24 * time.Hour)
	}
	
	return nextBackup
}

// shouldBackupNow 判断是否应该执行备份
func (s *BackupService) shouldBackupNow(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.config.Enabled {
		return false
	}
	
	backupTime, _ := time.Parse("15:04", s.config.Time)
	
	// 检查当前时间是否匹配备份时间（精确到分钟）
	currentMin := now.Hour()*60 + now.Minute()
	targetMin := backupTime.Hour()*60 + backupTime.Minute()
	
	// 如果时间匹配且不是上次已执行的分钟
	if currentMin == targetMin && s.lastBackupMin != currentMin {
		s.lastBackupMin = currentMin
		return true
	}
	
	// 重置标记(当时间过了备份时间后)
	if currentMin != targetMin && s.lastBackupMin == targetMin {
		s.lastBackupMin = -1
	}
	
	return false
}

// ExecuteBackup 执行备份
func (s *BackupService) ExecuteBackup() error {
	s.mu.RLock()
	backupPath := s.config.Path
	s.mu.RUnlock()
	
	// 生成备份文件名
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("auto_backup_%s.db", timestamp)
	fullPath := filepath.Join(backupPath, filename)
	
	// 执行备份
	if err := database.BackupDatabase(fullPath); err != nil {
		return fmt.Errorf("备份失败: %v", err)
	}
	
	log.Printf("备份成功: %s", fullPath)
	return nil
}

// CleanOldBackups 清理旧备份
func (s *BackupService) CleanOldBackups() error {
	s.mu.RLock()
	backupPath := s.config.Path
	retentionDays := s.config.RetentionDays
	s.mu.RUnlock()
	
	// 计算截止时间
	cutoffTime := time.Now().AddDate(0, 0, -retentionDays)
	
	// 读取备份目录
	files, err := os.ReadDir(backupPath)
	if err != nil {
		return fmt.Errorf("读取备份目录失败: %v", err)
	}
	
	deletedCount := 0
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		
		// 只处理数据库备份文件
		if filepath.Ext(file.Name()) != ".db" {
			continue
		}
		
		// 获取文件信息
		info, err := file.Info()
		if err != nil {
			log.Printf("获取文件信息失败: %v", err)
			continue
		}
		
		// 检查文件修改时间
		if info.ModTime().Before(cutoffTime) {
			fullPath := filepath.Join(backupPath, file.Name())
			if err := os.Remove(fullPath); err != nil {
				log.Printf("删除旧备份失败 %s: %v", file.Name(), err)
			} else {
				log.Printf("已删除旧备份: %s", file.Name())
				deletedCount++
			}
		}
	}
	
	if deletedCount > 0 {
		log.Printf("清理完成，共删除 %d 个旧备份", deletedCount)
	}
	
	return nil
}

// Stop 停止备份服务
func (s *BackupService) Stop() {
	s.stopScheduler()
}

// Start 启动备份服务（如果已配置）
func (s *BackupService) Start() {
	// 首次启动时优先使用库里的配置
	s.loadConfigFromDB()

	s.mu.Lock()
	if !s.config.Enabled || s.isRunning {
		s.mu.Unlock()
		return
	}
	// 每次启动换新 channel，避免上一次停止信号残留
	s.stopChan = make(chan bool, 1)
	stop := s.stopChan
	s.isRunning = true
	s.mu.Unlock()

	go s.runScheduler(stop)
}
