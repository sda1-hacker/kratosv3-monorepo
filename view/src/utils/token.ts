const ACCESS_TOKEN_KEY = 'kratos_iam_access_token'
const REFRESH_TOKEN_KEY = 'kratos_iam_refresh_token'

export function getAccessToken(): string {
  const val = localStorage.getItem(ACCESS_TOKEN_KEY) || ''
  return val === 'undefined' || val === 'null' ? '' : val
}

export function getRefreshToken(): string {
  const val = localStorage.getItem(REFRESH_TOKEN_KEY) || ''
  return val === 'undefined' || val === 'null' ? '' : val
}

export function setTokens(accessToken: string, refreshToken: string): void {
  if (accessToken) {
    localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  }
  if (refreshToken) {
    localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
  }
}

export function clearTokens(): void {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}
