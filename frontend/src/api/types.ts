/** 后端数据结构定义（与 internal/models/models.go 对应） */

export interface ApiErrorPayload {
  code: string
  message: string
  details?: unknown
  timestamp?: string
}

export interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: ApiErrorPayload | string
}

export interface Site {
  id: number
  name: string
  url: string
  description: string
  category_id: number
  icon_url?: string
  category?: Category
  order: number
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Category {
  id: number
  name: string
  color: string
  icon: string
  order: number
  is_default: boolean
  sites?: Site[]
  created_at: string
  updated_at: string
}

export interface SystemSetting {
  id: number
  site_name: string
  site_subtitle: string
  logo_url: string
  favicon_url: string
  primary_color: string
  footer_text: string
  icp_number: string
  police_number: string
  show_clock: boolean
  updated_at: string
}

export interface LoginResult {
  token: string
  expires: number
}

export interface SiteStats {
  total_sites: number
  active_sites: number
  total_categories: number
  recent_logs: number
}

export interface AuditLog {
  id: number
  action: string
  resource: string
  resource_id: number
  details: string
  ip: string
  user_agent: string
  created_at: string
}

export interface PaginationMeta {
  total: number
  per_page: number
  current_page: number
  last_page: number
  from: number
  to: number
}

export interface SystemStats {
  sites: { total: number; active: number; inactive: number }
  categories: { total: number }
  audit: {
    total?: number
    by_action?: Record<string, number>
    by_resource?: Record<string, number>
  }
  database: {
    total_sites: number
    active_sites: number
    total_categories: number
  }
}

export interface BackupConfig {
  enabled: boolean
  time: string
  retention_days: number
  path: string
}

export interface SitePayload {
  name: string
  url: string
  description: string
  category_id: number
  icon_url?: string
  is_active?: boolean
}

export interface CategoryPayload {
  name: string
  color: string
  icon: string
}

export interface BackupJob {
  id: string
  stage: 'copying' | 'uploading' | 'cleaning' | 'done' | 'failed'
  percent: number
  message: string
  done: boolean
  failed: boolean
  file: string
  remote_path: string
}

export interface BackupFile {
  name: string
  size: number
  mod_time: string
  imported: boolean
  pre_restore: boolean
}

export interface StorageConfig {
  enabled: boolean
  provider: string
  endpoint: string
  bucket: string
  region: string
  access_key: string
  prefix: string
  keep_local: boolean
  has_secret?: boolean
  secret_key?: string
}
