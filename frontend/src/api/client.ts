import type { ApiResponse } from './types'

const TOKEN_KEY = 'app:token'

export class ApiError extends Error {
  code: string
  status: number
  details?: unknown

  constructor(message: string, code = 'UNKNOWN', status = 0, details?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.details = details
  }
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

/** 未授权事件，交由路由层统一跳转登录页，避免在此处硬编码路由 */
type UnauthorizedHandler = () => void
let onUnauthorized: UnauthorizedHandler = () => {}
export function setUnauthorizedHandler(handler: UnauthorizedHandler) {
  onUnauthorized = handler
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  /** 直接提交 FormData 时使用 */
  formData?: FormData
  query?: Record<string, string | number | boolean | undefined>
  /** 公开接口无需携带令牌，也不触发登录跳转 */
  anonymous?: boolean
  signal?: AbortSignal
}

function buildURL(path: string, query?: RequestOptions['query']): string {
  const url = `/api/v1${path}`
  if (!query) return url

  const params = new URLSearchParams()
  Object.entries(query).forEach(([key, value]) => {
    if (value !== undefined && value !== '') params.append(key, String(value))
  })
  const qs = params.toString()
  return qs ? `${url}?${qs}` : url
}

interface RawResult<T> {
  data: T
  meta?: unknown
}

async function send<T>(path: string, options: RequestOptions = {}): Promise<RawResult<T>> {
  const { method = 'GET', body, formData, query, anonymous, signal } = options
  const headers: Record<string, string> = {}

  if (!anonymous) {
    const token = getToken()
    if (token) headers.Authorization = `Bearer ${token}`
  }

  let payload: BodyInit | undefined
  if (formData) {
    payload = formData
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }

  let response: Response
  try {
    response = await fetch(buildURL(path, query), {
      method,
      headers,
      body: payload,
      signal,
      credentials: 'same-origin',
    })
  } catch (err) {
    if ((err as Error)?.name === 'AbortError') throw err
    throw new ApiError('网络连接失败，请检查服务是否可用', 'NETWORK_ERROR', 0)
  }

  if (response.status === 401 && !anonymous) {
    clearToken()
    onUnauthorized()
    throw new ApiError('登录已过期，请重新登录', 'UNAUTHORIZED', 401)
  }

  const contentType = response.headers.get('content-type') || ''
  const isJSON = contentType.includes('application/json')
  const data: unknown = isJSON ? await response.json() : await response.text()

  if (!response.ok || (isJSON && (data as ApiResponse<T>).success === false)) {
    const errorPayload = isJSON ? (data as ApiResponse<T>).error : undefined
    const message =
      typeof errorPayload === 'string'
        ? errorPayload
        : errorPayload?.message || `请求失败（${response.status}）`
    const code = typeof errorPayload === 'string' ? 'REQUEST_FAILED' : errorPayload?.code || 'REQUEST_FAILED'
    const details = typeof errorPayload === 'string' ? undefined : errorPayload?.details
    throw new ApiError(message, code, response.status, details)
  }

  if (!isJSON) return { data: data as T }

  const responseBody = data as ApiResponse<T> & { meta?: unknown }
  return { data: responseBody.data as T, meta: responseBody.meta }
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const result = await send<T>(path, options)
  return result.data
}

/** 需要分页元数据（如审计日志的 total）时使用 */
export async function requestWithMeta<T>(
  path: string,
  options: RequestOptions = {},
): Promise<RawResult<T>> {
  return send<T>(path, options)
}

/**
 * 下载二进制响应（导出功能）。
 * 接口需要 Bearer 令牌，不能直接用 a[href] 触发，故走 fetch + Blob。
 */
export async function download(path: string, fallbackName: string): Promise<void> {
  const token = getToken()
  const response = await fetch(`/api/v1${path}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    credentials: 'same-origin',
  })

  if (!response.ok) {
    throw new ApiError('导出失败，请稍后重试', 'DOWNLOAD_FAILED', response.status)
  }

  const disposition = response.headers.get('content-disposition') || ''
  const matched = /filename="?([^";]+)"?/i.exec(disposition)
  const filename = matched?.[1] || fallbackName

  const blob = await response.blob()
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

export const http = {
  get: <T>(path: string, query?: RequestOptions['query'], anonymous = false) =>
    request<T>(path, { query, anonymous }),
  post: <T>(path: string, body?: unknown, anonymous = false) =>
    request<T>(path, { method: 'POST', body, anonymous }),
  put: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PUT', body }),
  delete: <T>(path: string, body?: unknown) => request<T>(path, { method: 'DELETE', body }),
  upload: <T>(path: string, formData: FormData) => request<T>(path, { method: 'POST', formData }),
  getWithMeta: <T>(path: string, query?: RequestOptions['query']) =>
    requestWithMeta<T>(path, { query }),
}
