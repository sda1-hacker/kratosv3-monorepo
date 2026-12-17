import { request } from '@/utils/request'
import type {
  CaptchaReply,
  GetProfileReply,
  LoginReply,
  UserInfo,
} from '@/types/iam'

export interface LoginPayload {
  username: string
  password: string
  captchaId?: string
  captchaCode?: string
}

export interface RegisterPayload {
  username: string
  password: string
  nickname: string
  captchaId?: string
  captchaCode?: string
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

export function getCaptchaApi() {
  return request<CaptchaReply>({
    url: '/v1/auth/captcha',
    method: 'GET',
  })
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
