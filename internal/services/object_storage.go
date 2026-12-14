package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// StorageConfig 对象存储配置（S3 协议，兼容 MinIO / 阿里云 OSS / AWS）
type StorageConfig struct {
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

// Validate 基础校验，避免把明显错误的配置存进去
func (c *StorageConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.Endpoint) == "" {
		return fmt.Errorf("对象存储 Endpoint 不能为空")
	}
	if strings.TrimSpace(c.Bucket) == "" {
		return fmt.Errorf("存储桶名称不能为空")
	}
	if strings.TrimSpace(c.AccessKey) == "" || strings.TrimSpace(c.SecretKey) == "" {
		return fmt.Errorf("AccessKey / SecretKey 不能为空")
	}
	return nil
}

// normalizeEndpoint 去掉协议头，minio 客户端只接受 host[:port] 形式
func normalizeEndpoint(raw string) (endpoint string, secure bool) {
	value := strings.TrimSpace(raw)
	secure = true

	if strings.HasPrefix(value, "https://") {
		value = strings.TrimPrefix(value, "https://")
	} else if strings.HasPrefix(value, "http://") {
		value = strings.TrimPrefix(value, "http://")
		secure = false
	}

	return strings.TrimRight(value, "/"), secure
}

func newStorageClient(cfg StorageConfig) (*minio.Client, error) {
	endpoint, secure := normalizeEndpoint(cfg.Endpoint)

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: secure,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化对象存储客户端失败: %v", err)
	}
	return client, nil
}

// TestStorageConnection 检查桶是否可访问
func TestStorageConnection(cfg StorageConfig) error {
	client, err := newStorageClient(cfg)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return fmt.Errorf("连接对象存储失败: %v", err)
	}
	if !exists {
		return fmt.Errorf("存储桶 %s 不存在或无权限访问", cfg.Bucket)
	}
	return nil
}

// progressReader 在读取时回调已传输字节数，用于上报上传进度
type progressReader struct {
	reader   io.Reader
	total    int64
	read     int64
	onChange func(read, total int64)
}

func (p *progressReader) Read(buf []byte) (int, error) {
	n, err := p.reader.Read(buf)
	p.read += int64(n)
	if p.onChange != nil {
		p.onChange(p.read, p.total)
	}
	return n, err
}

// UploadBackup 上传备份文件，返回对象路径（bucket/key）
func UploadBackup(cfg StorageConfig, filePath string, onProgress func(percent int)) (string, error) {
	if !cfg.Enabled {
		return "", nil
	}

	client, err := newStorageClient(cfg)
	if err != nil {
		return "", err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("读取备份文件失败: %v", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("获取备份文件信息失败: %v", err)
	}

	prefix := strings.Trim(cfg.Prefix, "/")
	if prefix != "" {
		prefix += "/"
	}
	objectName := path.Join(prefix, filepath.Base(filePath))

	reader := &progressReader{
		reader: file,
		total:  info.Size(),
		onChange: func(read, total int64) {
			if onProgress == nil || total <= 0 {
				return
			}
			onProgress(int(read * 100 / total))
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	_, err = client.PutObject(ctx, cfg.Bucket, objectName, reader, info.Size(), minio.PutObjectOptions{
		ContentType: "application/x-sqlite3",
	})
	if err != nil {
		return "", fmt.Errorf("上传到对象存储失败: %v", err)
	}

	return fmt.Sprintf("%s/%s", cfg.Bucket, objectName), nil
}
