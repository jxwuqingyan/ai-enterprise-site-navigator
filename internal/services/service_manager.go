package services

import (
	"sync"
)

// ServiceManager 服务管理器，提供所有服务的统一访问点
type ServiceManager struct {
	siteService         SiteService
	categoryService     CategoryService
	auditService        AuditService
	importExportService ImportExportService
	
	// 确保服务只初始化一次
	once sync.Once
}

// 全局服务管理器实例
var serviceManager *ServiceManager
var serviceManagerOnce sync.Once

// GetServiceManager 获取服务管理器单例实例
func GetServiceManager() *ServiceManager {
	serviceManagerOnce.Do(func() {
		serviceManager = &ServiceManager{}
		serviceManager.initServices()
	})
	return serviceManager
}

// initServices 初始化所有服务
func (sm *ServiceManager) initServices() {
	sm.once.Do(func() {
		sm.siteService = NewSiteService()
		sm.categoryService = NewCategoryService()
		sm.auditService = NewAuditService()
		sm.importExportService = NewImportExportService()
	})
}

// SiteService 获取站点服务
func (sm *ServiceManager) SiteService() SiteService {
	return sm.siteService
}

// CategoryService 获取分类服务
func (sm *ServiceManager) CategoryService() CategoryService {
	return sm.categoryService
}

// AuditService 获取审计日志服务
func (sm *ServiceManager) AuditService() AuditService {
	return sm.auditService
}

// ImportExportService 获取数据导入导出服务
func (sm *ServiceManager) ImportExportService() ImportExportService {
	return sm.importExportService
}

// 便捷方法，直接获取各个服务实例

// GetSiteService 获取站点服务实例
func GetSiteService() SiteService {
	return GetServiceManager().SiteService()
}

// GetCategoryService 获取分类服务实例
func GetCategoryService() CategoryService {
	return GetServiceManager().CategoryService()
}

// GetAuditService 获取审计日志服务实例
func GetAuditService() AuditService {
	return GetServiceManager().AuditService()
}

// GetImportExportService 获取数据导入导出服务实例
func GetImportExportService() ImportExportService {
	return GetServiceManager().ImportExportService()
}

// HealthCheck 检查所有服务的健康状态
func (sm *ServiceManager) HealthCheck() map[string]bool {
	status := make(map[string]bool)
	
	// 检查站点服务
	if _, err := sm.siteService.GetSiteCount(); err != nil {
		status["site_service"] = false
	} else {
		status["site_service"] = true
	}
	
	// 检查分类服务
	if _, err := sm.categoryService.GetCategoryCount(); err != nil {
		status["category_service"] = false
	} else {
		status["category_service"] = true
	}
	
	// 检查审计服务
	if _, err := sm.auditService.GetAuditLogCount(); err != nil {
		status["audit_service"] = false
	} else {
		status["audit_service"] = true
	}
	
	// 检查导入导出服务
	if _, err := sm.importExportService.GetImportStats(); err != nil {
		status["import_export_service"] = false
	} else {
		status["import_export_service"] = true
	}
	
	return status
}

// GetSystemStats 获取系统统计信息
func (sm *ServiceManager) GetSystemStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 站点统计
	siteCount, err := sm.siteService.GetSiteCount()
	if err != nil {
		return nil, err
	}
	stats["total_sites"] = siteCount
	
	activeSites, err := sm.siteService.GetActiveSites()
	if err != nil {
		return nil, err
	}
	stats["active_sites"] = len(activeSites)
	
	// 分类统计
	categoryCount, err := sm.categoryService.GetCategoryCount()
	if err != nil {
		return nil, err
	}
	stats["total_categories"] = categoryCount
	
	categoryStats, err := sm.categoryService.GetCategoryStats()
	if err != nil {
		return nil, err
	}
	stats["category_stats"] = categoryStats
	
	// 审计日志统计
	auditCount, err := sm.auditService.GetAuditLogCount()
	if err != nil {
		return nil, err
	}
	stats["total_audit_logs"] = auditCount
	
	// 服务健康状态
	stats["service_health"] = sm.HealthCheck()
	
	return stats, nil
}