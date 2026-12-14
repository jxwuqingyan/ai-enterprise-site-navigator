package services

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/database"
)

// BackupJob 单次备份任务的进度快照
type BackupJob struct {
	ID         string    `json:"id"`
	Stage      string    `json:"stage"`   // copying / uploading / cleaning / done / failed
	Percent    int       `json:"percent"` // 0-100
	Message    string    `json:"message"`
	Done       bool      `json:"done"`
	Failed     bool      `json:"failed"`
	File       string    `json:"file"`
	RemotePath string    `json:"remote_path"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
}

// BackupFileInfo 备份文件元信息
type BackupFileInfo struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	ModTime  time.Time `json:"mod_time"`
	Imported bool      `json:"imported"`
	PreRestore bool    `json:"pre_restore"`
}

// BackupJobStore 保存最近的备份任务，供前端轮询进度
type BackupJobStore struct {
	mu   sync.RWMutex
	jobs map[string]*BackupJob
	busy bool
}

var (
	jobStoreOnce sync.Once
	jobStore     *BackupJobStore
)

// GetBackupJobStore 获取任务仓库单例
func GetBackupJobStore() *BackupJobStore {
	jobStoreOnce.Do(func() {
		jobStore = &BackupJobStore{jobs: make(map[string]*BackupJob)}
	})
	return jobStore
}

func (j *BackupJobStore) create() (*BackupJob, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	if j.busy {
		return nil, fmt.Errorf("已有备份任务正在执行，请稍后再试")
	}

	job := &BackupJob{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Stage:     "copying",
		Percent:   0,
		Message:   "正在复制数据库",
		StartedAt: time.Now(),
	}
	j.jobs[job.ID] = job
	j.busy = true

	// 只保留最近 20 条，避免内存无限增长
	if len(j.jobs) > 20 {
		oldest := ""
		var oldestTime time.Time
		for id, item := range j.jobs {
			if oldest == "" || item.StartedAt.Before(oldestTime) {
				oldest = id
				oldestTime = item.StartedAt
			}
		}
		if oldest != "" {
			delete(j.jobs, oldest)
		}
	}

	return job, nil
}

func (j *BackupJobStore) finish(job *BackupJob) {
	j.mu.Lock()
	defer j.mu.Unlock()
	job.Done = true
	job.FinishedAt = time.Now()
	j.busy = false
}

func (j *BackupJobStore) update(job *BackupJob, stage string, percent int, message string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if stage != "" {
		job.Stage = stage
	}
	if percent >= 0 {
		job.Percent = percent
	}
	if message != "" {
		job.Message = message
	}
}

// Get 查询任务进度
func (j *BackupJobStore) Get(id string) (*BackupJob, bool) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	job, ok := j.jobs[id]
	if !ok {
		return nil, false
	}
	copy := *job
	return &copy, true
}

// StartBackupJob 异步执行备份，返回任务用于轮询进度
func (s *BackupService) StartBackupJob() (*BackupJob, error) {
	store := GetBackupJobStore()
	job, err := store.create()
	if err != nil {
		return nil, err
	}

	go s.runBackupJob(job)
	return job, nil
}

func (s *BackupService) runBackupJob(job *BackupJob) {
	store := GetBackupJobStore()

	s.mu.RLock()
	backupPath := s.config.Path
	storageCfg := s.storageConfigLocked()
	s.mu.RUnlock()

	filename := fmt.Sprintf("auto_backup_%s.db", time.Now().Format("20060102_150405"))
	fullPath := filepath.Join(backupPath, filename)

	// 阶段一：复制数据库
	store.update(job, "copying", 15, "正在复制数据库")
	if err := database.BackupDatabase(fullPath); err != nil {
		job.Failed = true
		store.update(job, "failed", job.Percent, "备份失败: "+err.Error())
		store.finish(job)
		log.Printf("备份失败: %v", err)
		return
	}

	info, _ := os.Stat(fullPath)
	store.update(job, "copying", 35, fmt.Sprintf("数据库已复制 %.1f MB", float64(info.Size())/1024/1024))

	// 阶段二：上传对象存储（可选）
	if storageCfg.Enabled {
		store.update(job, "uploading", 40, "正在上传到对象存储")
		remote, err := UploadBackup(storageCfg, fullPath, func(percent int) {
			// 上传进度映射到 40-95
			store.update(job, "uploading", 40+percent*55/100, "")
		})
		if err != nil {
			// 上传失败不影响本地备份的有效性，仅记录
			job.Failed = true
			store.update(job, "failed", job.Percent, "本地备份成功，但上传失败: "+err.Error())
			job.File = filename
			store.finish(job)
			log.Printf("备份上传失败: %v", err)
			return
		}
		job.RemotePath = remote
		store.update(job, "uploading", 95, "已上传: "+remote)

		if !storageCfg.KeepLocal {
			if err := os.Remove(fullPath); err == nil {
				job.File = ""
				store.update(job, "cleaning", 97, "已上传并删除本地文件")
			}
		}
	}

	// 只有本地文件确实存在时才回填文件名，上传后删除的场景应为空
	if _, statErr := os.Stat(fullPath); statErr == nil {
		job.File = filename
	}

	// 阶段三：清理过期备份
	store.update(job, "cleaning", 98, "正在清理过期备份")
	if err := s.CleanOldBackups(); err != nil {
		log.Printf("清理旧备份失败: %v", err)
	}

	store.update(job, "done", 100, "备份完成")
	store.finish(job)
	log.Printf("备份成功: %s", fullPath)
}

// ListBackupFiles 列出备份目录中的 .db 文件
func (s *BackupService) ListBackupFiles() ([]BackupFileInfo, error) {
	s.mu.RLock()
	backupPath := s.config.Path
	s.mu.RUnlock()

	entries, err := os.ReadDir(backupPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []BackupFileInfo{}, nil
		}
		return nil, fmt.Errorf("读取备份目录失败: %v", err)
	}

	files := make([]BackupFileInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".db" {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		name := entry.Name()
		files = append(files, BackupFileInfo{
			Name:      name,
			Size:      info.Size(),
			ModTime:   info.ModTime(),
			Imported:  strings.HasPrefix(name, "imported_"),
			PreRestore: strings.HasPrefix(name, "pre_restore_"),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime.After(files[j].ModTime)
	})
	return files, nil
}

// DeleteBackupFile 删除指定备份文件
func (s *BackupService) DeleteBackupFile(name string) error {
	target, err := s.resolveBackupPath(name)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil {
		return fmt.Errorf("删除备份失败: %v", err)
	}
	return nil
}

// resolveBackupPath 仅允许操作备份目录下的 .db 文件，防止路径穿越
func (s *BackupService) resolveBackupPath(name string) (string, error) {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "" || base == "." || filepath.Ext(base) != ".db" {
		return "", fmt.Errorf("非法的备份文件名")
	}

	s.mu.RLock()
	backupPath := s.config.Path
	s.mu.RUnlock()

	return filepath.Join(backupPath, base), nil
}

// validateBackupFile 校验目标文件是完整可用的 SQLite 数据库
func validateBackupFile(path string) error {
	handle, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("无法读取备份文件: %v", err)
	}
	header := make([]byte, 16)
	if _, err := io.ReadFull(handle, header); err != nil {
		handle.Close()
		return fmt.Errorf("备份文件过小或已损坏")
	}
	handle.Close()

	if string(header) != "SQLite format 3\x00" {
		return fmt.Errorf("不是有效的 SQLite 数据库文件")
	}

	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro")
	if err != nil {
		return fmt.Errorf("打开备份文件失败: %v", err)
	}
	defer db.Close()

	var integrity string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		return fmt.Errorf("备份文件校验失败: %v", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("备份文件完整性检查未通过: %s", integrity)
	}

	// 关键表必须存在，避免恢复出空库
	var count int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('sites','categories','system_settings')").Scan(&count); err != nil {
		return fmt.Errorf("读取表结构失败: %v", err)
	}
	if count < 3 {
		return fmt.Errorf("备份文件缺少必要的数据表，可能不是本系统的备份")
	}

	return nil
}

// RestoreFromFile 用备份文件覆盖当前数据库
// 调用后会重新初始化数据库连接，服务无需重启
func (s *BackupService) RestoreFromFile(name string) error {
	source, err := s.resolveBackupPath(name)
	if err != nil {
		return err
	}

	if err := validateBackupFile(source); err != nil {
		return err
	}

	dbPath := config.AppConfig.DatabasePath

	// 恢复前先给当前库留一份，误操作时可回退
	s.mu.RLock()
	backupPath := s.config.Path
	s.mu.RUnlock()
	safety := filepath.Join(backupPath, fmt.Sprintf("pre_restore_%s.db", time.Now().Format("20060102_150405")))
	if err := database.BackupDatabase(safety); err != nil {
		log.Printf("恢复前备份当前数据库失败（继续恢复）: %v", err)
	}

	if err := database.CloseDatabase(); err != nil {
		return fmt.Errorf("关闭数据库连接失败: %v", err)
	}

	if err := copyFileContents(source, dbPath); err != nil {
		// 覆盖失败时尝试重新打开原库，避免服务处于无连接状态
		_ = database.InitDatabase()
		return fmt.Errorf("写入数据库文件失败: %v", err)
	}

	// 清理遗留的 WAL / SHM 文件，避免与新库不一致
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	if err := database.InitDatabase(); err != nil {
		return fmt.Errorf("重新加载数据库失败: %v", err)
	}

	// 备份配置本身也在库里，恢复后需要重新读取
	s.loadConfigFromDB()

	log.Printf("已从备份恢复数据库: %s", name)
	return nil
}

// ImportBackupFile 把上传的 .db 文件纳入备份目录，便于后续恢复
func (s *BackupService) ImportBackupFile(tempPath, originalName string) (string, error) {
	if err := validateBackupFile(tempPath); err != nil {
		return "", err
	}

	s.mu.RLock()
	backupPath := s.config.Path
	s.mu.RUnlock()

	if err := os.MkdirAll(backupPath, 0755); err != nil {
		return "", fmt.Errorf("创建备份目录失败: %v", err)
	}

	name := fmt.Sprintf("imported_%s_%s", time.Now().Format("20060102_150405"), filepath.Base(originalName))
	target := filepath.Join(backupPath, name)

	if err := copyFileContents(tempPath, target); err != nil {
		return "", fmt.Errorf("保存导入文件失败: %v", err)
	}

	return name, nil
}

// copyFileContents 逐块复制，避免大文件一次性读入内存
func copyFileContents(source, target string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}

	dst, err := os.Create(target)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return err
	}

	if err := dst.Sync(); err != nil {
		dst.Close()
		return err
	}

	return dst.Close()
}
