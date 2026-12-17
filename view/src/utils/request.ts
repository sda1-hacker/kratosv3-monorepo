import axios, {
  AxiosError,
  type AxiosInstance,
  type AxiosRequestConfig,
  type InternalAxiosRequestConfig,
} from 'axios'
import { Message } from '@arco-design/web-vue'
import type { KratosErrorResponse, RefreshTokenReply } from '@/types/iam'
import { clearTokens, getAccessToken, getRefreshToken, setTokens } from '@/utils/token'

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '/api'

/** 扩展请求配置，支持静默错误提示与重试标记 */
export interface RequestConfig extends AxiosRequestConfig {
  silentError?: boolean
  _retried?: boolean
}

function isPlainObject(val: unknown): val is Record<string, unknown> {
  return Object.prototype.toString.call(val) === '[object Object]'
}

function toCamelKey(key: string): string {
  return key.replace(/_([a-z0-9])/g, (_, ch: string) => ch.toUpperCase())
}

function toSnakeKey(key: string): string {
  return key.replace(/([A-Z])/g, '_$1').toLowerCase()
}

/** 递归将 Kratos v3 响应体的 snake_case 键转为前端 camelCase */
function keysToCamel<T = unknown>(input: unknown): T {
  if (Array.isArray(input)) {
    return input.map((item) => keysToCamel(item)) as T
  }
  if (isPlainObject(input)) {
    const out: Record<string, unknown> = {}
    for (const [k, v] of Object.entries(input)) {
      out[toCamelKey(k)] = keysToCamel(v)
    }
    return out as T
  }
  return input as T
}

/** 递归将前端请求体的 camelCase 键转为 Kratos v3 标准 snake_case */
function keysToSnake(input: unknown): unknown {
  if (Array.isArray(input)) {
    return input.map((item) => keysToSnake(item))
  }
  if (isPlainObject(input)) {
    const out: Record<string, unknown> = {}
    for (const [k, v] of Object.entries(input)) {
      if (v !== undefined) {
        out[toSnakeKey(k)] = keysToSnake(v)
      }
    }
    return out
  }
  return input
}

const service: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Single-flight 无感刷新令牌队列，防止并发请求同时触发多次 RefreshToken
let isRefreshing = false
let isRedirectingToLogin = false
let pendingQueue: Array<{
  resolve: (token: string) => void
  reject: (err: unknown) => void
}> = []

function flushPendingQueue(err: unknown, newToken = '') {
  pendingQueue.forEach((p) => {
    if (err) {
      p.reject(err)
    } else {
      p.resolve(newToken)
    }
  })
  pendingQueue = []
}

function redirectToLogin(notice?: string) {
  clearTokens()
  if (isRedirectingToLogin) return
  isRedirectingToLogin = true
  if (notice) {
    Message.error(notice)
  }
  const current = window.location.pathname + window.location.search
  if (!window.location.pathname.startsWith('/login')) {
    const query = current && current !== '/' ? `?redirect=${encodeURIComponent(current)}` : ''
    window.location.replace(`/login${query}`)
  } else {
    isRedirectingToLogin = false
  }
}

// 请求拦截器：自动注入 Bearer AccessToken + 转换请求体与查询参数为 snake_case
service.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getAccessToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    if (config.data && !(config.data instanceof FormData)) {
      config.data = keysToSnake(config.data)
    }
    if (config.params && isPlainObject(config.params)) {
      config.params = keysToSnake(config.params)
    }
    return config
  },
  (error) => Promise.reject(error),
)

// 响应拦截器：
// 1. 将响应数据统一转换为 camelCase 并解包
// 2. 遇到 401（非登录/刷新接口且非明确 TOKEN_REVOKED）自动走单飞无感 RefreshToken 并重试原请求
// 3. 捕获后端透出的 X-Trace-Id 响应头，在错误提示中展示便于 1 秒定位 Jaeger 链路
service.interceptors.response.use(
  (response) => keysToCamel(response.data),
  async (error: AxiosError<KratosErrorResponse>) => {
    const origConfig = (error.config || {}) as RequestConfig
    const status = error.response?.status
    const errData = error.response?.data
    const reason = errData?.reason || ''
    const traceId = (error.response?.headers?.['x-trace-id'] as string | undefined) || ''
    const url = origConfig.url || ''

    const isAuthEndpoint =
      url.includes('/v1/auth/captcha') ||
      url.includes('/v1/auth/login') ||
      url.includes('/v1/auth/register') ||
      url.includes('/v1/auth/refresh') ||
      url.includes('/v1/auth/logout')

    // 401 自动无感续期（被秒踢 TOKEN_REVOKED 或业务原密码校验失败 INVALID_PASSWORD 时不刷新/不踢出）
    if (
      status === 401 &&
      !isAuthEndpoint &&
      !origConfig._retried &&
      reason !== 'TOKEN_REVOKED' &&
      reason !== 'INVALID_PASSWORD'
    ) {
      const refreshToken = getRefreshToken()
      if (refreshToken) {
        if (isRefreshing) {
          return new Promise((resolve, reject) => {
            pendingQueue.push({
              resolve: (newToken: string) => {
                origConfig._retried = true
                origConfig.headers = {
                  ...(origConfig.headers || {}),
                  Authorization: `Bearer ${newToken}`,
                }
                resolve(service.request(origConfig))
              },
              reject,
            })
          })
        }

        isRefreshing = true
        try {
          const refreshRes = await axios.post(
            `${BASE_URL}/v1/auth/refresh`,
            { refresh_token: refreshToken },
            { timeout: 10000 },
          )
          const parsed = keysToCamel<RefreshTokenReply>(refreshRes.data)
          const { accessToken, refreshToken: nextRefresh } = parsed.tokens
          setTokens(accessToken, nextRefresh)
          flushPendingQueue(null, accessToken)

          origConfig._retried = true
          origConfig.headers = {
            ...(origConfig.headers || {}),
            Authorization: `Bearer ${accessToken}`,
          }
          return service.request(origConfig)
        } catch (refreshErr) {
          flushPendingQueue(refreshErr)
          redirectToLogin(origConfig.silentError ? undefined : '登录会话已过期，请重新登录')
          return Promise.reject(refreshErr)
        } finally {
          isRefreshing = false
        }
      }
    }

    if (status === 401 && !isAuthEndpoint && reason !== 'INVALID_PASSWORD') {
      redirectToLogin(origConfig.silentError ? undefined : errData?.message || '登录已失效，请重新登录')
      return Promise.reject(error)
    }

    if (!origConfig.silentError) {
      const baseMsg =
        errData?.message ||
        (status === 429
          ? '请求过于频繁，请稍后再试'
          : status === 503
            ? '系统维护中，请稍后再试'
            : error.message || '网络请求失败')
      const suffix =
        traceId && (status === undefined || status >= 400)
          ? `（TraceID: ${traceId.slice(0, 12)}）`
          : ''
      Message.error({
        content: `${baseMsg}${suffix}`,
        duration: status && status >= 500 ? 5000 : 3200,
      })
    }

    return Promise.reject(error)
  },
)

export function request<T = unknown>(config: RequestConfig): Promise<T> {
  return service.request(config) as Promise<T>
}
