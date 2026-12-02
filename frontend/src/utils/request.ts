import { useAuthStore } from '@/stores/authStore'

const getBaseUrl = () => import.meta.env.VITE_API_BASE_URL || ''

/** 与后端 response.ErrCodeAuthFailed 一致：JWT 无效 / 过期等 */
const AUTH_FAILED_CODE = 1002

export interface ApiResponse<T = unknown> {
  code: number
  data?: T
  total?: number
  message?: string
}

export interface RequestOptions extends RequestInit {
  /** 公共页面（如分享页）使用：不携带 token，鉴权失败也不跳登录 */
  skipAuth?: boolean
}

function redirectToLoginIfStaleSession() {
  useAuthStore.getState().clearAuth()
  if (typeof window === 'undefined') return
  const path = `${window.location.pathname}${window.location.search}`
  if (path.startsWith('/auth')) return
  window.location.replace('/auth')
}

async function request<T>(url: string, options: RequestOptions = {}): Promise<ApiResponse<T>> {
  const { skipAuth = false, ...init } = options
  const base = getBaseUrl()
  const token = skipAuth ? null : localStorage.getItem('token')
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...(init.headers as Record<string, string>),
  }
  if (token) {
    (headers as Record<string, string>)['Authorization'] = `Bearer ${token}`
  }
  const res = await fetch(`${base}${url}`, { ...init, headers })
  const newToken = res.headers.get('X-New-Token')
  if (newToken) {
    useAuthStore.getState().renewToken(newToken)
  }
  const json: ApiResponse<T> = await res.json().catch(() => ({ code: -1, message: '网络错误' }))
  if (json.code === AUTH_FAILED_CODE && !skipAuth) {
    redirectToLoginIfStaleSession()
  }
  if (json.code !== 0 && json.code !== undefined) {
    throw new Error(json.message || '请求失败')
  }
  return json
}

export function get<T>(url: string, options: RequestOptions = {}) {
  return request<T>(url, { ...options, method: 'GET' })
}

export function post<T>(url: string, body?: unknown, options: RequestOptions = {}) {
  return request<T>(url, { ...options, method: 'POST', body: body ? JSON.stringify(body) : undefined })
}

export function put<T>(url: string, body?: unknown, options: RequestOptions = {}) {
  return request<T>(url, { ...options, method: 'PUT', body: body ? JSON.stringify(body) : undefined })
}

export function del<T>(url: string, options: RequestOptions = {}) {
  return request<T>(url, { ...options, method: 'DELETE' })
}

/** multipart/form-data 上传：不设置 Content-Type，交给浏览器补 boundary */
export async function postForm<T>(url: string, form: FormData, options: RequestOptions = {}): Promise<ApiResponse<T>> {
  const { skipAuth = false, ...init } = options
  const base = getBaseUrl()
  const token = skipAuth ? null : localStorage.getItem('token')
  const headers: HeadersInit = { ...(init.headers as Record<string, string>) }
  if (token) {
    (headers as Record<string, string>)['Authorization'] = `Bearer ${token}`
  }
  const res = await fetch(`${base}${url}`, { ...init, method: 'POST', body: form, headers })
  const newToken = res.headers.get('X-New-Token')
  if (newToken) {
    useAuthStore.getState().renewToken(newToken)
  }
  const json: ApiResponse<T> = await res.json().catch(() => ({ code: -1, message: '网络错误' }))
  if (json.code === AUTH_FAILED_CODE && !skipAuth) {
    redirectToLoginIfStaleSession()
  }
  if (json.code !== 0 && json.code !== undefined) {
    throw new Error(json.message || '请求失败')
  }
  return json
}

/** 带鉴权拉取二进制（音频等） */
export async function getBlob(url: string): Promise<Blob> {
  const base = getBaseUrl()
  const token = localStorage.getItem('token')
  const headers: Record<string, string> = {}
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }
  const res = await fetch(`${base}${url}`, { headers })
  if (!res.ok) {
    throw new Error('文件加载失败')
  }
  return res.blob()
}
