package models

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Site 站点模型 - 存储企业内部系统和工具的导航信息
type Site struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`                                                  // 主键ID，自动递增
	Name        string         `json:"name" gorm:"type:varchar(100);not null;index" validate:"required,min=1,max=100"`      // 站点名称，建立索引以优化搜索
	URL         string         `json:"url" gorm:"type:varchar(500);not null" validate:"required,url"`                       // 站点URL，支持长URL
	Description string         `json:"description" gorm:"type:text" validate:"max=500"`                                     // 站点描述，可选字段
	CategoryID  uint           `json:"category_id" gorm:"not null;index" validate:"required,min=1"`                         // 分类ID，外键，建立索引
	Category    Category       `json:"category" gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"` // 关联分类，级联更新，限制删除
	IconURL     string         `json:"icon_url" gorm:"type:varchar(500)"`                                                   // 自定义图标，留空则自动取站点 favicon 或字母标识
	Order       int            `json:"order" gorm:"default:0;index"`                                                        // 排序顺序，建立索引以优化排序查询
	IsActive    bool           `json:"is_active" gorm:"default:true;index"`                                                 // 是否激活，支持软禁用
	CreatedAt   time.Time      `json:"created_at" gorm:"index"`                                                             // 创建时间，建立索引
	UpdatedAt   time.Time      `json:"updated_at"`                                                                          // 更新时间
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`                                                                      // 软删除时间，不在JSON中显示
}

// Category 分类模型 - 用于组织和分类企业站点
type Category struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`                                                 // 主键ID，自动递增
	Name      string         `json:"name" gorm:"type:varchar(50);uniqueIndex;not null" validate:"required,min=1,max=50"` // 分类名称，唯一索引
	Color     string         `json:"color" gorm:"type:varchar(7);default:#3B82F6" validate:"required,hexcolor"`          // 分类颜色，十六进制格式
	Icon      string         `json:"icon" gorm:"type:varchar(50);default:folder" validate:"required,min=1,max=50"`       // 分类图标名称
	Order     int            `json:"order" gorm:"default:0;index"`                                                       // 排序顺序，建立索引
	IsDefault bool           `json:"is_default" gorm:"default:false"`                                                    // 是否为默认分类
	Sites     []Site         `json:"sites,omitempty" gorm:"foreignKey:CategoryID"`                                       // 关联站点列表
	CreatedAt time.Time      `json:"created_at" gorm:"index"`                                                            // 创建时间，建立索引
	UpdatedAt time.Time      `json:"updated_at"`                                                                         // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`                                                                     // 软删除时间，不在JSON中显示
}

// AuditLog 审计日志模型 - 记录所有管理操作的详细信息
type AuditLog struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`                                  // 主键ID，自动递增
	Action     string    `json:"action" gorm:"type:varchar(20);not null;index" validate:"required"`   // 操作类型 (CREATE, UPDATE, DELETE)
	Resource   string    `json:"resource" gorm:"type:varchar(20);not null;index" validate:"required"` // 资源类型 (site, category)
	ResourceID uint      `json:"resource_id" gorm:"index"`                                            // 资源ID，建立索引
	Details    string    `json:"details" gorm:"type:text"`                                            // 操作详情，JSON格式存储
	IP         string    `json:"ip" gorm:"type:varchar(45)"`                                          // 操作者IP地址，支持IPv6
	UserAgent  string    `json:"user_agent" gorm:"type:text"`                                         // 用户代理字符串
	CreatedAt  time.Time `json:"created_at" gorm:"index"`                                             // 操作时间，建立索引
}

// ValidateURL 验证URL格式的辅助方法
func (s *Site) ValidateURL() error {
	if s.URL == "" {
		return fmt.Errorf("URL不能为空")
	}

	// 解析URL
	parsedURL, err := url.Parse(s.URL)
	if err != nil {
		return fmt.Errorf("URL格式无效: %v", err)
	}

	// 检查协议
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL必须使用http或https协议")
	}

	// 检查主机名
	if parsedURL.Host == "" {
		return fmt.Errorf("URL必须包含有效的主机名")
	}

	return nil
}

// ValidateColor 验证颜色格式的辅助方法
func (c *Category) ValidateColor() error {
	if c.Color == "" {
		return fmt.Errorf("颜色不能为空")
	}

	// 验证十六进制颜色格式
	hexColorRegex := regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	if !hexColorRegex.MatchString(c.Color) {
		return fmt.Errorf("颜色必须是有效的十六进制格式 (例如: #3B82F6)")
	}

	return nil
}

// BeforeCreate 站点创建前的钩子函数
func (s *Site) BeforeCreate(tx *gorm.DB) error {
	// 验证URL格式
	if err := s.ValidateURL(); err != nil {
		return err
	}

	// 验证分类是否存在
	var category Category
	if err := tx.Where("id = ? AND deleted_at IS NULL", s.CategoryID).First(&category).Error; err != nil {
		return fmt.Errorf("分类不存在或已被删除")
	}

	// 如果没有设置排序，则设置为该分类下的最大排序值+1
	if s.Order == 0 {
		var maxOrder int
		tx.Model(&Site{}).Where("category_id = ?", s.CategoryID).Select("COALESCE(MAX(`order`), 0)").Scan(&maxOrder)
		s.Order = maxOrder + 1
	}

	return nil
}

// BeforeUpdate 站点更新前的钩子函数
func (s *Site) BeforeUpdate(tx *gorm.DB) error {
	// 验证URL格式
	if err := s.ValidateURL(); err != nil {
		return err
	}

	// 验证分类是否存在
	var category Category
	if err := tx.Where("id = ? AND deleted_at IS NULL", s.CategoryID).First(&category).Error; err != nil {
		return fmt.Errorf("分类不存在或已被删除")
	}

	return nil
}

// BeforeCreate 分类创建前的钩子函数
func (c *Category) BeforeCreate(tx *gorm.DB) error {
	// 验证分类名称唯一性（忽略软删除的记录）
	var count int64
	if err := tx.Model(&Category{}).Where("name = ? AND deleted_at IS NULL", c.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("分类名称 '%s' 已存在", c.Name)
	}

	// 验证颜色格式
	if err := c.ValidateColor(); err != nil {
		return err
	}

	// 如果没有设置排序，则设置为最大排序值+1
	if c.Order == 0 {
		var maxOrder int
		tx.Model(&Category{}).Select("COALESCE(MAX(`order`), 0)").Scan(&maxOrder)
		c.Order = maxOrder + 1
	}

	return nil
}

// BeforeUpdate 分类更新前的钩子函数
func (c *Category) BeforeUpdate(tx *gorm.DB) error {
	// 验证分类名称唯一性（排除自己）
	var count int64
	if err := tx.Model(&Category{}).Where("name = ? AND id != ? AND deleted_at IS NULL", c.Name, c.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("分类名称 '%s' 已存在", c.Name)
	}

	// 验证颜色格式
	if err := c.ValidateColor(); err != nil {
		return err
	}

	return nil
}

// BeforeDelete 分类删除前的钩子函数
func (c *Category) BeforeDelete(tx *gorm.DB) error {
	// 不允许删除默认分类
	if c.IsDefault {
		return fmt.Errorf("不能删除默认分类")
	}

	// 查找默认分类
	var defaultCategory Category
	if err := tx.Where("is_default = true AND deleted_at IS NULL").First(&defaultCategory).Error; err != nil {
		// 如果没有默认分类，创建一个
		defaultCategory = Category{
			Name:      "其他",
			Color:     "#6B7280",
			Icon:      "folder",
			IsDefault: true,
			Order:     0,
		}
		if err := tx.Create(&defaultCategory).Error; err != nil {
			return fmt.Errorf("创建默认分类失败: %v", err)
		}
	}

	// 将该分类下的所有站点移动到默认分类
	if err := tx.Exec("UPDATE sites SET category_id = ? WHERE category_id = ? AND deleted_at IS NULL", defaultCategory.ID, c.ID).Error; err != nil {
		return fmt.Errorf("移动站点到默认分类失败: %v", err)
	}

	return nil
}

// TableName 指定Site表名
func (Site) TableName() string {
	return "sites"
}

// TableName 指定Category表名
func (Category) TableName() string {
	return "categories"
}

// TableName 指定AuditLog表名
func (AuditLog) TableName() string {
	return "audit_logs"
}

// SiteCreateRequest 创建站点请求结构体
type SiteCreateRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	URL         string `json:"url" validate:"required,url"`
	Description string `json:"description" validate:"max=500"`
	CategoryID  uint   `json:"category_id" validate:"required,min=1"`
	IconURL     string `json:"icon_url" validate:"max=500"`
}

// ToSite 将创建请求转换为Site模型
func (req *SiteCreateRequest) ToSite() *Site {
	return &Site{
		Name:        strings.TrimSpace(req.Name),
		URL:         strings.TrimSpace(req.URL),
		Description: strings.TrimSpace(req.Description),
		CategoryID:  req.CategoryID,
		IconURL:     strings.TrimSpace(req.IconURL),
		IsActive:    true,
	}
}

// CategoryCreateRequest 创建分类请求结构体
type CategoryCreateRequest struct {
	Name  string `json:"name" validate:"required,min=1,max=50"`
	Color string `json:"color" validate:"required,hexcolor"`
	Icon  string `json:"icon" validate:"required,min=1,max=50"`
}

// ToCategory 将创建请求转换为Category模型
func (req *CategoryCreateRequest) ToCategory() *Category {
	return &Category{
		Name:      strings.TrimSpace(req.Name),
		Color:     strings.ToUpper(req.Color),
		Icon:      strings.TrimSpace(req.Icon),
		IsDefault: false,
	}
}

// APIResponse 通用API响应结构体
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError API错误结构体
type APIError struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewAPIError 创建新的API错误
func NewAPIError(code, message string, details interface{}) *APIError {
	return &APIError{
		Code:      code,
		Message:   message,
		Details:   details,
		Timestamp: time.Now(),
	}
}

// SearchQuery 搜索查询结构体
type SearchQuery struct {
	Query      string `json:"query" validate:"max=100"`
	CategoryID uint   `json:"category_id,omitempty" validate:"min=0"`
	Limit      int    `json:"limit,omitempty" validate:"min=1,max=100"`
	Offset     int    `json:"offset,omitempty" validate:"min=0"`
	OnlyActive bool   `json:"only_active,omitempty"`
}

// GetLimit 获取限制数量，如果未设置则返回默认值
func (q *SearchQuery) GetLimit() int {
	if q.Limit <= 0 {
		return 20 // 默认限制
	}
	if q.Limit > 100 {
		return 100 // 最大限制
	}
	return q.Limit
}

// GetOffset 获取偏移量
func (q *SearchQuery) GetOffset() int {
	if q.Offset < 0 {
		return 0
	}
	return q.Offset
}

// SearchFilters 高级搜索过滤器结构体
type SearchFilters struct {
	Query         string     `json:"query" validate:"max=100"`                                             // 搜索关键词
	CategoryIDs   []uint     `json:"category_ids,omitempty"`                                               // 分类ID列表
	IsActive      *bool      `json:"is_active,omitempty"`                                                  // 是否激活
	CreatedAfter  *time.Time `json:"created_after,omitempty"`                                              // 创建时间之后
	CreatedBefore *time.Time `json:"created_before,omitempty"`                                             // 创建时间之前
	UpdatedAfter  *time.Time `json:"updated_after,omitempty"`                                              // 更新时间之后
	UpdatedBefore *time.Time `json:"updated_before,omitempty"`                                             // 更新时间之前
	OrderBy       string     `json:"order_by,omitempty" validate:"oneof=name created_at updated_at order"` // 排序字段
	OrderDir      string     `json:"order_dir,omitempty" validate:"oneof=asc desc"`                        // 排序方向
	Limit         int        `json:"limit,omitempty" validate:"min=1,max=100"`                             // 限制数量
	Offset        int        `json:"offset,omitempty" validate:"min=0"`                                    // 偏移量
}

// GetLimit 获取限制数量，如果未设置则返回默认值
func (f *SearchFilters) GetLimit() int {
	if f.Limit <= 0 {
		return 20 // 默认限制
	}
	if f.Limit > 100 {
		return 100 // 最大限制
	}
	return f.Limit
}

// GetOffset 获取偏移量
func (f *SearchFilters) GetOffset() int {
	if f.Offset < 0 {
		return 0
	}
	return f.Offset
}

// GetOrderBy 获取排序字段，如果未设置则返回默认值
func (f *SearchFilters) GetOrderBy() string {
	if f.OrderBy == "" {
		return "order" // 默认按排序字段排序
	}
	return f.OrderBy
}

// GetOrderDir 获取排序方向，如果未设置则返回默认值
func (f *SearchFilters) GetOrderDir() string {
	if f.OrderDir == "" {
		return "asc" // 默认升序
	}
	return strings.ToLower(f.OrderDir)
}

// PaginationMeta 分页元数据
type PaginationMeta struct {
	Total       int64 `json:"total"`
	PerPage     int   `json:"per_page"`
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	From        int   `json:"from"`
	To          int   `json:"to"`
}

// SiteOrder 站点排序结构体
type SiteOrder struct {
	ID    uint `json:"id" validate:"required,min=1"`
	Order int  `json:"order" validate:"min=0"`
}

// CategoryOrder 分类排序结构体
type CategoryOrder struct {
	ID    uint `json:"id" validate:"required,min=1"`
	Order int  `json:"order" validate:"min=0"`
}

// ImportSiteData 导入站点数据结构体
type ImportSiteData struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	URL         string `json:"url" validate:"required,url"`
	Description string `json:"description" validate:"max=500"`
	Category    string `json:"category" validate:"required,min=1,max=50"`
}

// ExportData 导出数据结构体
type ExportData struct {
	Categories []Category `json:"categories"`
	Sites      []Site     `json:"sites"`
	ExportedAt time.Time  `json:"exported_at"`
	Version    string     `json:"version"`
}

// ImportResult 导入结果结构体
type ImportResult struct {
	TotalSites        int      `json:"total_sites"`
	ImportedSites     int      `json:"imported_sites"`
	SkippedSites      int      `json:"skipped_sites"`
	CreatedCategories int      `json:"created_categories"`
	Errors            []string `json:"errors,omitempty"`
}

// ImportValidationResult 导入验证结果结构体
type ImportValidationResult struct {
	IsValid           bool                   `json:"is_valid"`
	ValidationErrors  []string               `json:"validation_errors,omitempty"`
	Warnings          []string               `json:"warnings,omitempty"`
	DuplicateEntries  []ImportDuplicateEntry `json:"duplicate_entries,omitempty"`
	MissingCategories []string               `json:"missing_categories,omitempty"`
	InvalidURLs       []ImportInvalidURL     `json:"invalid_urls,omitempty"`
}

// ImportDuplicateEntry 重复条目信息
type ImportDuplicateEntry struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Category string `json:"category"`
	LineNum  int    `json:"line_num"`
}

// ImportInvalidURL 无效URL信息
type ImportInvalidURL struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	LineNum int    `json:"line_num"`
	Error   string `json:"error"`
}

// ImportConflictReport 导入冲突报告
type ImportConflictReport struct {
	HasConflicts      bool                     `json:"has_conflicts"`
	NameConflicts     []ImportNameConflict     `json:"name_conflicts,omitempty"`
	URLConflicts      []ImportURLConflict      `json:"url_conflicts,omitempty"`
	CategoryConflicts []ImportCategoryConflict `json:"category_conflicts,omitempty"`
}

// ImportNameConflict 名称冲突
type ImportNameConflict struct {
	ImportName     string `json:"import_name"`
	ImportCategory string `json:"import_category"`
	ExistingID     uint   `json:"existing_id"`
	ExistingURL    string `json:"existing_url"`
	LineNum        int    `json:"line_num"`
}

// ImportURLConflict URL冲突
type ImportURLConflict struct {
	ImportName   string `json:"import_name"`
	ImportURL    string `json:"import_url"`
	ExistingID   uint   `json:"existing_id"`
	ExistingName string `json:"existing_name"`
	LineNum      int    `json:"line_num"`
}

// ImportCategoryConflict 分类冲突
type ImportCategoryConflict struct {
	CategoryName  string `json:"category_name"`
	WillBeCreated bool   `json:"will_be_created"`
	ExistingID    uint   `json:"existing_id,omitempty"`
	SiteCount     int    `json:"site_count"`
}

// 常量定义

// 审计日志操作类型
const (
	AuditActionCreate = "CREATE"
	AuditActionUpdate = "UPDATE"
	AuditActionDelete = "DELETE"
	AuditActionLogin  = "LOGIN"
	AuditActionLogout = "LOGOUT"
)

// 审计日志资源类型
const (
	AuditResourceSite     = "site"
	AuditResourceCategory = "category"
	AuditResourceAuth     = "auth"
	AuditResourceSystem   = "system"
)

// API错误代码
const (
	ErrorCodeValidation     = "VALIDATION_ERROR"
	ErrorCodeNotFound       = "NOT_FOUND"
	ErrorCodeUnauthorized   = "UNAUTHORIZED"
	ErrorCodeForbidden      = "FORBIDDEN"
	ErrorCodeConflict       = "CONFLICT"
	ErrorCodeInternalError  = "INTERNAL_ERROR"
	ErrorCodeDatabaseError  = "DATABASE_ERROR"
	ErrorCodeInvalidRequest = "INVALID_REQUEST"
)

// HealthCheckResponse 健康检查响应
type HealthCheckResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Database  string    `json:"database"`
	Version   string    `json:"version"`
}

// StatsResponse 统计信息响应
type StatsResponse struct {
	TotalSites      int64 `json:"total_sites"`
	ActiveSites     int64 `json:"active_sites"`
	TotalCategories int64 `json:"total_categories"`
	RecentLogs      int64 `json:"recent_logs"`
}

// LoginRequest 登录请求结构体
type LoginRequest struct {
	Password string `json:"password" validate:"required,min=6"`
}

// LoginResponse 登录响应结构体
type LoginResponse struct {
	Token   string `json:"token"`
	Expires int64  `json:"expires"`
}

// ReorderCategoriesRequest 重新排序分类请求结构体
type ReorderCategoriesRequest struct {
	Orders []CategoryOrder `json:"orders" validate:"required,dive"`
}

// ReorderSitesRequest 重新排序站点请求结构体
type ReorderSitesRequest struct {
	Orders []SiteOrder `json:"orders" validate:"required,dive"`
}

// BatchDeleteRequest 批量删除请求结构体
type BatchDeleteRequest struct {
	IDs []uint `json:"ids" validate:"required,min=1,dive,min=1"`
}

// BatchToggleStatusRequest 批量切换状态请求结构体
type BatchToggleStatusRequest struct {
	IDs      []uint `json:"ids" validate:"required,min=1,dive,min=1"`
	IsActive bool   `json:"is_active"`
}

// BatchOperationResult 批量操作结果结构体
type BatchOperationResult struct {
	TotalItems   int      `json:"total_items"`
	SuccessItems int      `json:"success_items"`
	FailedItems  int      `json:"failed_items"`
	Errors       []string `json:"errors,omitempty"`
}

// SystemSetting 站点全局配置模型 - 单行记录，ID 固定为 1
// 用于支撑前台的品牌展示（logo、站点名）与页脚信息（备案号等）
type SystemSetting struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	SiteName     string    `json:"site_name" gorm:"type:varchar(100);not null;default:企业站点导航"`
	SiteSubtitle string    `json:"site_subtitle" gorm:"type:varchar(200);default:快速访问企业内部资源"`
	LogoURL      string    `json:"logo_url" gorm:"type:varchar(500)"`               // 后台可上传替换，留空则使用内置图形标识
	FaviconURL   string    `json:"favicon_url" gorm:"type:varchar(500)"`            // 留空则使用默认 favicon
	PrimaryColor string    `json:"primary_color" gorm:"type:varchar(7);default:#2563EB"`
	FooterText   string    `json:"footer_text" gorm:"type:varchar(500)"`             // 自定义页脚文案，支持多行
	ICPNumber    string    `json:"icp_number" gorm:"type:varchar(100)"`              // 例如 京ICP备00000000号
	PoliceNumber string    `json:"police_number" gorm:"type:varchar(150)"`           // 公安备案文案，例如 京公网安备 11000000000000号
	ShowClock    bool      `json:"show_clock" gorm:"default:true"`                   // 是否在前台顶栏显示当前日期时间
	UpdatedAt    time.Time `json:"updated_at"`

	// 定时备份配置。仅管理端使用，不通过公开接口下发
	BackupEnabled       bool   `json:"-" gorm:"default:false"`
	BackupTime          string `json:"-" gorm:"type:varchar(10);default:02:00"`
	BackupRetentionDays int    `json:"-" gorm:"default:7"`
	BackupPath          string `json:"-" gorm:"type:varchar(255);default:./backups"`

	// 备份对象存储配置，仅管理端可见
	StorageEnabled   bool   `json:"-" gorm:"default:false"`
	StorageProvider  string `json:"-" gorm:"type:varchar(20);default:s3"`     // s3 / oss / minio，仅用于界面提示
	StorageEndpoint  string `json:"-" gorm:"type:varchar(255)"`              // 例如 s3.oss-cn-hangzhou.aliyuncs.com
	StorageBucket    string `json:"-" gorm:"type:varchar(120)"`
	StorageRegion    string `json:"-" gorm:"type:varchar(60)"`
	StorageAccessKey string `json:"-" gorm:"type:varchar(200)"`
	StorageSecretKey string `json:"-" gorm:"type:varchar(200)"`
	StoragePrefix    string `json:"-" gorm:"type:varchar(120);default:backups/"` // 对象前缀
	StorageKeepLocal bool   `json:"-" gorm:"default:true"`                   // 上传成功后是否保留本地文件
}

// TableName 指定SystemSetting表名
func (SystemSetting) TableName() string {
	return "system_settings"
}

// SystemSettingUpdateRequest 站点配置更新请求
type SystemSettingUpdateRequest struct {
	SiteName     string `json:"site_name" validate:"required,min=1,max=100"`
	SiteSubtitle string `json:"site_subtitle" validate:"max=200"`
	LogoURL      string `json:"logo_url" validate:"max=500"`
	FaviconURL   string `json:"favicon_url" validate:"max=500"`
	PrimaryColor string `json:"primary_color" validate:"required,hexcolor"`
	FooterText   string `json:"footer_text" validate:"max=500"`
	ICPNumber    string `json:"icp_number" validate:"max=100"`
	PoliceNumber string `json:"police_number" validate:"max=150"`
	ShowClock    bool   `json:"show_clock"`
}

// DefaultSystemSetting 返回默认站点配置
func DefaultSystemSetting() *SystemSetting {
	return &SystemSetting{
		ID:           1,
		SiteName:     "企业站点导航",
		SiteSubtitle: "快速访问企业内部资源",
		PrimaryColor: "#2563EB",
		FooterText:   "© 2026 Power By AIOpsTeam",
		ShowClock:    true,
	}
}
