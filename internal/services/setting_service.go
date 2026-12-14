package services

import (
	"errors"
	"strings"

	"enterprise-site-navigator/internal/database"
	"enterprise-site-navigator/internal/models"

	"gorm.io/gorm"
)

// SettingService 站点全局配置服务接口
type SettingService interface {
	// GetSetting 读取站点配置，不存在时返回默认值（不落库）
	GetSetting() (*models.SystemSetting, error)
	// EnsureDefault 确保配置记录存在，用于启动时初始化
	EnsureDefault() (*models.SystemSetting, error)
	// UpdateSetting 更新站点配置
	UpdateSetting(req *models.SystemSettingUpdateRequest) (*models.SystemSetting, error)
}

type settingServiceImpl struct {
	db *gorm.DB
}

// NewSettingService 创建站点配置服务
func NewSettingService() SettingService {
	return &settingServiceImpl{db: database.DB}
}

// settingColumns 允许从配置表读取的列，避免依赖具体 struct 全字段
func (s *settingServiceImpl) GetSetting() (*models.SystemSetting, error) {
	setting := models.DefaultSystemSetting()

	var stored models.SystemSetting
	err := s.db.Where("id = ?", 1).First(&stored).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return setting, nil
	}
	if err != nil {
		return nil, err
	}

	// 数据库中的空字符串视为未配置，保留默认值以保证前台不出现空白标题
	setting.ID = stored.ID
	if stored.SiteName != "" {
		setting.SiteName = stored.SiteName
	}
	if stored.SiteSubtitle != "" {
		setting.SiteSubtitle = stored.SiteSubtitle
	}
	if stored.PrimaryColor != "" {
		setting.PrimaryColor = stored.PrimaryColor
	}
	setting.LogoURL = stored.LogoURL
	setting.FaviconURL = stored.FaviconURL
	setting.FooterText = stored.FooterText
	setting.ICPNumber = stored.ICPNumber
	setting.PoliceNumber = stored.PoliceNumber
	setting.ShowClock = stored.ShowClock
	setting.UpdatedAt = stored.UpdatedAt

	return setting, nil
}

// EnsureDefault 确保数据库中始终存在 ID=1 的配置记录
func (s *settingServiceImpl) EnsureDefault() (*models.SystemSetting, error) {
	var stored models.SystemSetting
	err := s.db.Where("id = ?", 1).First(&stored).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		defaults := models.DefaultSystemSetting()
		if err := s.db.Create(defaults).Error; err != nil {
			return nil, err
		}
		return defaults, nil
	}
	if err != nil {
		return nil, err
	}
	return &stored, nil
}

// UpdateSetting 更新站点配置，部分字段允许留空（如 logo、备案号）
func (s *settingServiceImpl) UpdateSetting(req *models.SystemSettingUpdateRequest) (*models.SystemSetting, error) {
	if strings.TrimSpace(req.SiteName) == "" {
		return nil, errors.New("站点名称不能为空")
	}

	current, err := s.EnsureDefault()
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"site_name":     strings.TrimSpace(req.SiteName),
		"site_subtitle": strings.TrimSpace(req.SiteSubtitle),
		"logo_url":      strings.TrimSpace(req.LogoURL),
		"favicon_url":   strings.TrimSpace(req.FaviconURL),
		"primary_color": strings.ToUpper(strings.TrimSpace(req.PrimaryColor)),
		"footer_text":   strings.TrimSpace(req.FooterText),
		"icp_number":    strings.TrimSpace(req.ICPNumber),
		"police_number": strings.TrimSpace(req.PoliceNumber),
		"show_clock":    req.ShowClock,
	}

	if err := s.db.Model(&models.SystemSetting{}).Where("id = ?", current.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	return s.GetSetting()
}
