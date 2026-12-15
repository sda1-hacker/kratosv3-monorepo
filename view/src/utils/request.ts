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

const service: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Single-flight 无感刷新令牌队列，防止并发请求同时触发多次 RefreshToken
let isRefreshing = false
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

function redirectToLogin() {
  clearTokens()
  const current = window.location.pathname + window.location.search
  if (!window.location.pathname.startsWith('/login')) {
    const query = current && current !== '/' ? `?redirect=${encodeURIComponent(current)}` : ''
    window.location.replace(`/login${query}`)
  }
}

// 请求拦截器：自动注入 Bearer AccessToken
service.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getAccessToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error),
)

// 响应拦截器：
// 1. 直接解包 response.data
// 2. 遇到 401（非登录/刷新接口且非明确 TOKEN_REVOKED）自动走单飞无感 RefreshToken 并重试原请求
// 3. 捕获后端透出的 X-Trace-Id 响应头，在错误提示中展示便于 1 秒定位 Jaeger 链路
service.interceptors.response.use(
  (response) => response.data,
  async (error: AxiosError<KratosErrorResponse>) => {
    const origConfig = (error.config || {}) as RequestConfig
    const status = error.response?.status
    const errData = error.response?.data
    const reason = errData?.reason || ''
    const traceId = (error.response?.headers?.['x-trace-id'] as string | undefined) || ''
    const url = origConfig.url || ''

    const isAuthEndpoint =
      url.includes('/v1/auth/login') ||
      url.includes('/v1/auth/register') ||
      url.includes('/v1/auth/refresh')

    // 401 自动无感续期（被秒踢 TOKEN_REVOKED 时不重试，直接跳转登录）
    if (status === 401 && !isAuthEndpoint && !origConfig._retried && reason !== 'TOKEN_REVOKED') {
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
          const refreshRes = await axios.post<RefreshTokenReply>(
            `${BASE_URL}/v1/auth/refresh`,
            { refreshToken },
            { timeout: 10000 },
          )
          const { accessToken, refreshToken: nextRefresh } = refreshRes.data.tokens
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
          Message.error('登录会话已过期，请重新登录')
          redirectToLogin()
          return Promise.reject(refreshErr)
        } finally {
          isRefreshing = false
        }
      }
    }

    if (status === 401 && !isAuthEndpoint) {
      if (!origConfig.silentError) {
        Message.error(errData?.message || '登录已失效，请重新登录')
      }
      redirectToLogin()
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
      const suffix = traceId && (status === undefined || status >= 400) ? `（TraceID: ${traceId.slice(0, 12)}）` : ''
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

export default service
