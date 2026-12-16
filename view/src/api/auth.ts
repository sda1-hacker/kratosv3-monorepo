import { request } from '@/utils/request'
import type {
  GetProfileReply,
  LoginReply,
  RefreshTokenReply,
  UserInfo,
  UserMenuTreeReply,
} from '@/types/iam'

export interface LoginPayload {
  username: string
  password: string
}

export interface RegisterPayload {
  username: string
  password: string
  nickname?: string
}

export interface ChangePasswordPayload {
  oldPassword: string
  newPassword: string
}

export interface UpdateMyProfilePayload {
  nickname?: string
  avatar?: string
  phone?: string
  email?: string
}

export function loginApi(data: LoginPayload) {
  return request<LoginReply>({
    url: '/v1/auth/login',
    method: 'POST',
    data,
  })
}

export function registerApi(data: RegisterPayload) {
  return request<{ user: UserInfo }>({
    url: '/v1/auth/register',
    method: 'POST',
    data,
  })
}

export function refreshTokenApi(refreshToken: string) {
  return request<RefreshTokenReply>({
    url: '/v1/auth/refresh',
    method: 'POST',
    data: { refreshToken },
  })
}

export function logoutApi() {
  return request<Record<string, never>>({
    url: '/v1/auth/logout',
    method: 'POST',
    data: {},
    silentError: true,
  })
}

export function getMeApi() {
  return request<GetProfileReply>({
    url: '/v1/users/me',
    method: 'GET',
  })
}

export function updateMyProfileApi(data: UpdateMyProfilePayload) {
  return request<UserInfo>({
    url: '/v1/users/me/profile',
    method: 'PUT',
    data,
  })
}

export function getMyMenusApi() {
  return request<UserMenuTreeReply>({
    url: '/v1/menus/my',
    method: 'GET',
  })
}

export function changeMyPasswordApi(data: ChangePasswordPayload) {
  return request<Record<string, never>>({
    url: '/v1/users/me/password',
    method: 'PUT',
    data,
  })
}

export function switchMyRoleApi(roleId: number) {
  return request<UserInfo>({
    url: '/v1/users/me/role',
    method: 'PUT',
    data: { roleId },
  })
}
