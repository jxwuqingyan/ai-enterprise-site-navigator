import { download, http } from './client'
import type {
  AuditLog,
  BackupConfig,
  BackupFile,
  BackupJob,
  Category,
  CategoryPayload,
  PaginationMeta,
  Site,
  SitePayload,
  StorageConfig,
  SystemStats,
} from './types'

/* ------------------------------- 站点 ------------------------------- */

export function fetchAllSites(): Promise<Site[]> {
  return http.get<Site[]>('/admin/sites/')
}

export function createSite(payload: SitePayload): Promise<Site> {
  return http.post<Site>('/admin/sites/', payload)
}

export function updateSite(id: number, payload: SitePayload): Promise<Site> {
  return http.put<Site>(`/admin/sites/${id}`, payload)
}

export function deleteSite(id: number): Promise<void> {
  return http.delete(`/admin/sites/${id}`)
}

export function toggleSiteStatus(id: number): Promise<unknown> {
  return http.put(`/admin/sites/${id}/status`)
}

export function reorderSites(orders: { id: number; order: number }[]): Promise<unknown> {
  return http.post('/admin/sites/reorder', { orders })
}

export function batchDeleteSites(ids: number[]): Promise<unknown> {
  // 后端为 DELETE /admin/sites/batch，ID 列表放在请求体中
  return http.delete('/admin/sites/batch', { ids })
}

/* ------------------------------- 分类 ------------------------------- */

export function fetchAllCategories(): Promise<Category[]> {
  return http.get<Category[]>('/admin/categories/')
}

export function createCategory(payload: CategoryPayload): Promise<Category> {
  return http.post<Category>('/admin/categories/', payload)
}

export function updateCategory(id: number, payload: CategoryPayload): Promise<Category> {
  return http.put<Category>(`/admin/categories/${id}`, payload)
}

export function deleteCategory(id: number): Promise<void> {
  return http.delete(`/admin/categories/${id}`)
}

export function setDefaultCategory(id: number): Promise<unknown> {
  return http.put(`/admin/categories/${id}/default`)
}

export function reorderCategories(orders: { id: number; order: number }[]): Promise<unknown> {
  return http.post('/admin/categories/reorder', { orders })
}

export function fetchCategoriesWithSites(): Promise<Category[]> {
  return http.get<Category[]>('/admin/categories/with-sites')
}

/* ------------------------------- 审计 ------------------------------- */

export async function fetchAuditLogs(params: {
  limit?: number
  offset?: number
  query?: string
  action?: string
  resource?: string
}): Promise<{ items: AuditLog[]; meta?: PaginationMeta }> {
  const { limit = 20, offset = 0, query, action, resource } = params

  // 任一筛选条件存在时都走搜索端点，该端点同样返回分页元数据
  if (query || action || resource) {
    const result = await http.getWithMeta<AuditLog[]>('/admin/audit/logs/search', {
      query,
      action,
      resource,
      limit,
      offset,
    })
    return { items: result.data ?? [], meta: result.meta as PaginationMeta }
  }

  const result = await http.getWithMeta<AuditLog[]>('/admin/audit/logs', { limit, offset })
  return { items: result.data ?? [], meta: result.meta as PaginationMeta }
}

export function fetchRecentAuditLogs(limit = 8): Promise<AuditLog[]> {
  return http.get<AuditLog[]>('/admin/audit/logs/recent', { limit })
}

export function cleanupAuditLogs(days: number): Promise<unknown> {
  return http.delete(`/admin/audit/logs/cleanup?days=${days}`)
}

/* ------------------------------- 统计 ------------------------------- */

export function fetchSystemStats(): Promise<SystemStats> {
  return http.get<SystemStats>('/admin/stats')
}

/* ---------------------------- 导入导出 ---------------------------- */

export function exportJSON(): Promise<void> {
  return download('/admin/export/json', 'enterprise_sites_export.json')
}

export function exportCSV(): Promise<void> {
  return download('/admin/export/csv', 'enterprise_sites_export.csv')
}

export interface ImportResult {
  total_sites: number
  imported_sites: number
  skipped_sites: number
  created_categories: number
  errors?: string[]
}

export function importFile(file: File, overwrite = false): Promise<ImportResult> {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('overwrite_existing', String(overwrite))
  return http.upload<ImportResult>('/admin/import/file', formData)
}

/* ------------------------------- 备份 ------------------------------- */

export function fetchBackupConfig(): Promise<BackupConfig> {
  return http.get<BackupConfig>('/admin/backup/config')
}

export function updateBackupConfig(payload: BackupConfig): Promise<unknown> {
  return http.put('/admin/backup/config', payload)
}

export function startBackupJob(): Promise<BackupJob> {
  return http.post<BackupJob>('/admin/backup/execute')
}

export function fetchBackupJob(id: string): Promise<BackupJob> {
  return http.get<BackupJob>(`/admin/backup/jobs/${id}`)
}

export function fetchBackupFiles(): Promise<BackupFile[]> {
  return http.get<BackupFile[]>('/admin/backup/files')
}

export function deleteBackupFile(name: string): Promise<unknown> {
  return http.delete(`/admin/backup/files?name=${encodeURIComponent(name)}`)
}

export function restoreBackup(name: string): Promise<{ message: string }> {
  return http.post<{ message: string }>('/admin/backup/restore', { name })
}

export function importBackupFile(file: File): Promise<{ name: string; message: string }> {
  const formData = new FormData()
  formData.append('file', file)
  return http.upload<{ name: string; message: string }>('/admin/backup/import', formData)
}

export function fetchStorageConfig(): Promise<StorageConfig> {
  return http.get<StorageConfig>('/admin/backup/storage')
}

export function updateStorageConfig(payload: StorageConfig): Promise<unknown> {
  return http.put('/admin/backup/storage', payload)
}

export function testStorageConnection(payload: Partial<StorageConfig>): Promise<{ message: string }> {
  return http.post<{ message: string }>('/admin/backup/storage/test', payload)
}

export function cleanBackups(): Promise<unknown> {
  return http.post('/admin/backup/cleanup')
}

/* ------------------------------- 认证 ------------------------------- */

export function changePassword(currentPassword: string, newPassword: string): Promise<unknown> {
  return http.post('/auth/change-password', {
    current_password: currentPassword,
    new_password: newPassword,
  })
}
