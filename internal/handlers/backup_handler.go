package handlers

import (
	"log"
	"os"
	"strings"
	"time"

	"enterprise-site-navigator/internal/services"

	"github.com/gofiber/fiber/v2"
)

// GetBackupConfig 获取备份配置
func GetBackupConfig(c *fiber.Ctx) error {
	backupService := services.GetBackupService()
	config := backupService.GetConfig()
	
	return c.JSON(fiber.Map{
		"success": true,
		"data":    config,
	})
}

// UpdateBackupConfig 更新备份配置
func UpdateBackupConfig(c *fiber.Ctx) error {
	var config services.BackupConfig
	
	if err := c.BodyParser(&config); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "INVALID_REQUEST",
				"message":   "请求参数无效",
				"details":   err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	backupService := services.GetBackupService()
	if err := backupService.UpdateConfig(&config); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "UPDATE_FAILED",
				"message":   err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 记录审计日志
	auditService := services.GetAuditService()
	auditService.LogAction(
		"update",
		"backup_config",
		0,
		map[string]interface{}{
			"enabled":        config.Enabled,
			"time":           config.Time,
			"retention_days": config.RetentionDays,
		},
		c.IP(),
		c.Get("User-Agent"),
	)
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "备份配置已更新",
			"config":  config,
		},
	})
}

// ExecuteBackupNow 立即执行备份
func ExecuteBackupNow(c *fiber.Ctx) error {
	backupService := services.GetBackupService()
	
	if err := backupService.ExecuteBackup(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "BACKUP_FAILED",
				"message":   "备份失败: " + err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 记录审计日志
	auditService := services.GetAuditService()
	auditService.LogAction(
		"execute",
		"backup",
		0,
		nil,
		c.IP(),
		c.Get("User-Agent"),
	)
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "备份执行成功",
		},
	})
}

// CleanOldBackups 清理旧备份
func CleanOldBackups(c *fiber.Ctx) error {
	backupService := services.GetBackupService()
	
	if err := backupService.CleanOldBackups(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "CLEANUP_FAILED",
				"message":   "清理失败: " + err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 记录审计日志
	auditService := services.GetAuditService()
	auditService.LogAction(
		"cleanup",
		"backup",
		0,
		nil,
		c.IP(),
		c.Get("User-Agent"),
	)
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "旧备份清理成功",
		},
	})
}

/* ------------------------- 备份任务与进度 ------------------------- */

// ExecuteBackupJob 异步执行备份，返回任务 ID 供前端轮询进度
func ExecuteBackupJob(c *fiber.Ctx) error {
	job, err := services.GetBackupService().StartBackupJob()
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "BACKUP_BUSY", "message": err.Error()},
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": job})
}

// GetBackupJob 查询备份任务进度
func GetBackupJob(c *fiber.Ctx) error {
	job, ok := services.GetBackupJobStore().Get(c.Params("id"))
	if !ok {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "JOB_NOT_FOUND", "message": "任务不存在或已过期"},
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": job})
}

/* --------------------------- 备份文件 --------------------------- */

// ListBackupFiles 列出可用的备份文件
func ListBackupFiles(c *fiber.Ctx) error {
	files, err := services.GetBackupService().ListBackupFiles()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "LIST_FAILED", "message": err.Error()},
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": files})
}

// DeleteBackupFile 删除指定备份文件
func DeleteBackupFile(c *fiber.Ctx) error {
	name := c.Query("name")
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_REQUEST", "message": "缺少备份文件名"},
		})
	}

	if err := services.GetBackupService().DeleteBackupFile(name); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "DELETE_FAILED", "message": err.Error()},
		})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"message": "备份已删除"}})
}

// RestoreBackup 用服务器上的备份文件恢复数据
func RestoreBackup(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_REQUEST", "message": "请指定要恢复的备份文件"},
		})
	}

	if err := services.GetBackupService().RestoreFromFile(req.Name); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "RESTORE_FAILED", "message": err.Error()},
		})
	}

	// 各业务服务在启动时缓存了 *gorm.DB，恢复后底层连接已被替换，
	// 只有重启进程才能让全部服务重新绑定，否则会持续报 database is closed。
	// 容器设置了 restart: unless-stopped，退出后会被自动拉起。
	go func() {
		time.Sleep(1200 * time.Millisecond)
		log.Println("数据已恢复，重启服务以加载新的数据库连接")
		os.Exit(0)
	}()

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "数据已恢复，服务将在约 1 秒后自动重启",
			"restarting": true,
		},
	})
}

// ImportBackup 上传本地备份文件并纳入备份目录
func ImportBackup(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_REQUEST", "message": "请选择要导入的备份文件"},
		})
	}

	// 限制 512MB，避免一次性写入过大文件
	if fileHeader.Size > 512*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "FILE_TOO_LARGE", "message": "备份文件不能超过 512MB"},
		})
	}

	if !strings.HasSuffix(strings.ToLower(fileHeader.Filename), ".db") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_FILE", "message": "仅支持 .db 备份文件"},
		})
	}

	temp, err := os.CreateTemp("", "backup-import-*.db")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INTERNAL", "message": "创建临时文件失败"},
		})
	}
	tempPath := temp.Name()
	temp.Close()
	defer os.Remove(tempPath)

	if err := c.SaveFile(fileHeader, tempPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "SAVE_FAILED", "message": "保存上传文件失败"},
		})
	}

	name, err := services.GetBackupService().ImportBackupFile(tempPath, fileHeader.Filename)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "IMPORT_FAILED", "message": err.Error()},
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    fiber.Map{"name": name, "message": "备份文件已导入，可在列表中恢复"},
	})
}

/* -------------------------- 对象存储配置 -------------------------- */

// GetStorageConfig 读取对象存储配置（密钥不下发）
func GetStorageConfig(c *fiber.Ctx) error {
	cfg := services.GetBackupService().GetStorageConfig()

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"enabled":    cfg.Enabled,
			"provider":   cfg.Provider,
			"endpoint":   cfg.Endpoint,
			"bucket":     cfg.Bucket,
			"region":     cfg.Region,
			"access_key": cfg.AccessKey,
			"prefix":     cfg.Prefix,
			"keep_local": cfg.KeepLocal,
			// 只告知是否已配置，避免密钥回显
			"has_secret": cfg.SecretKey != "",
		},
	})
}

// UpdateStorageConfig 保存对象存储配置
func UpdateStorageConfig(c *fiber.Ctx) error {
	var req struct {
		Enabled   bool   `json:"enabled"`
		Provider  string `json:"provider"`
		Endpoint  string `json:"endpoint"`
		Bucket    string `json:"bucket"`
		Region    string `json:"region"`
		AccessKey string `json:"access_key"`
		SecretKey string `json:"secret_key"`
		Prefix    string `json:"prefix"`
		KeepLocal bool   `json:"keep_local"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_REQUEST", "message": "请求参数无效"},
		})
	}

	service := services.GetBackupService()
	current := service.GetStorageConfig()

	// 未填写密钥表示沿用已保存的，避免前端脱敏后回传空值覆盖。
	// 但 AccessKey 也为空时说明在清空整套配置，此时密钥一并清掉，
	// 否则会残留旧密钥，日后填了新 AK 却用着旧 SK。
	secret := req.SecretKey
	if secret == "" && strings.TrimSpace(req.AccessKey) != "" {
		secret = current.SecretKey
	}

	cfg := services.StorageConfig{
		Enabled:   req.Enabled,
		Provider:  req.Provider,
		Endpoint:  req.Endpoint,
		Bucket:    req.Bucket,
		Region:    req.Region,
		AccessKey: req.AccessKey,
		SecretKey: secret,
		Prefix:    req.Prefix,
		KeepLocal: req.KeepLocal,
	}

	if err := service.UpdateStorageConfig(cfg); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "UPDATE_FAILED", "message": err.Error()},
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"message": "对象存储配置已保存"}})
}

// TestStorageConnection 测试对象存储连通性
func TestStorageConnection(c *fiber.Ctx) error {
	var req struct {
		Endpoint  string `json:"endpoint"`
		Bucket    string `json:"bucket"`
		Region    string `json:"region"`
		AccessKey string `json:"access_key"`
		SecretKey string `json:"secret_key"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "INVALID_REQUEST", "message": "请求参数无效"},
		})
	}

	service := services.GetBackupService()
	current := service.GetStorageConfig()

	// 请求体未提供的字段沿用已保存配置，便于保存后直接点「测试连接」
	pick := func(value, fallback string) string {
		if strings.TrimSpace(value) == "" {
			return fallback
		}
		return value
	}

	cfg := services.StorageConfig{
		Enabled:   true,
		Endpoint:  pick(req.Endpoint, current.Endpoint),
		Bucket:    pick(req.Bucket, current.Bucket),
		Region:    pick(req.Region, current.Region),
		AccessKey: pick(req.AccessKey, current.AccessKey),
		SecretKey: pick(req.SecretKey, current.SecretKey),
	}

	if err := services.TestStorageConnection(cfg); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   fiber.Map{"code": "TEST_FAILED", "message": err.Error()},
		})
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"message": "连接成功，存储桶可访问"}})
}
