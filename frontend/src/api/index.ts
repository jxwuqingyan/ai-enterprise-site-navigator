import { http } from './client'
import type { Category, LoginResult, SystemSetting } from './types'

/** 站点全局配置（公开） */
export function fetchSiteSetting(): Promise<SystemSetting> {
  return http.get<SystemSetting>('/settings', undefined, true)
}

/** 分类及其下的激活站点，用于前台分组展示 */
export function fetchCategoriesWithSites(): Promise<Category[]> {
  return http.get<Category[]>('/categories/with-active-sites', undefined, true)
}

/** 管理员登录 */
export function login(password: string): Promise<LoginResult> {
  return http.post<LoginResult>('/auth/login', { password }, true)
}

/** 登出：清理服务端 cookie，本地令牌由调用方清除 */
export async function logout(): Promise<void> {
  try {
    await http.post('/auth/logout')
  } catch {
    // 登出失败不阻塞前端清理
  }
}

/** 校验当前令牌是否有效 */
export function checkAuth(): Promise<unknown> {
  return http.get('/auth/check')
}

/** 更新站点配置（管理端） */
export function updateSiteSetting(payload: Partial<SystemSetting>): Promise<SystemSetting> {
  return http.put<SystemSetting>('/admin/settings', payload)
}

/** 上传品牌资源，返回可访问的相对路径 */
export function uploadBranding(
  file: File,
  kind: 'logo' | 'favicon' | 'site-icon',
): Promise<{ url: string }> {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('kind', kind)
  return http.upload<{ url: string }>('/admin/upload', formData)
}

/** 删除废弃的品牌资源 */
export function deleteBranding(url: string): Promise<void> {
  return http.delete(`/admin/upload?url=${encodeURIComponent(url)}`)
}
