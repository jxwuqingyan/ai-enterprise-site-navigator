/** 后台展示用的格式化与枚举映射 */

export const ACTION_LABELS: Record<string, string> = {
  CREATE: '创建',
  UPDATE: '更新',
  DELETE: '删除',
  LOGIN: '登录',
  LOGOUT: '登出',
  LOGIN_FAILED: '登录失败',
}

export const RESOURCE_LABELS: Record<string, string> = {
  site: '站点',
  category: '分类',
  auth: '认证',
  system: '系统',
}

/** 操作类型对应的 Element Plus 标签色 */
export const ACTION_TAGS: Record<string, 'success' | 'warning' | 'danger' | 'info'> = {
  CREATE: 'success',
  UPDATE: 'warning',
  DELETE: 'danger',
  LOGIN: 'info',
  OUT: 'info',
}

export function actionLabel(action: string): string {
  return ACTION_LABELS[action] || action
}

export function resourceLabel(resource: string): string {
  return RESOURCE_LABELS[resource] || resource
}

/** 2026-12-13T12:00:16Z → 2026-12-13 20:00:16 */
export function formatDateTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value

  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(
    date.getHours(),
  )}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

export function formatDate(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

/** 站点地址的域名，用于列表中的次要信息展示 */
export function hostOf(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '')
  } catch {
    return url
  }
}

/** 审计详情常为 JSON 字符串，抽出可读字段，去掉冗余时间戳 */
export function formatAuditDetails(raw: string): string {
  if (!raw) return '—'
  try {
    const parsed = JSON.parse(raw)
    if (typeof parsed !== 'object' || parsed === null) return String(parsed)

    const record = parsed as Record<string, unknown>
    const summary = record.action_details ?? record.details ?? record.message
    if (summary) return String(summary)

    return Object.entries(record)
      .filter(([key]) => key !== 'timestamp')
      .map(([key, value]) =>
        `${key}: ${typeof value === 'object' ? JSON.stringify(value) : value}`,
      )
      .join('，')
  } catch {
    return raw
  }
}
