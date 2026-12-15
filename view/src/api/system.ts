import { request } from '@/utils/request'
import type {
  ApiInfo,
  DataScope,
  EntityID,
  IDListReply,
  ListReply,
  MenuInfo,
  MenuNodeType,
  OperationLogInfo,
  PagedReply,
  RoleInfo,
  UserInfo,
} from '@/types/iam'

// ============================================================================
// 1. 用户管理
// ============================================================================

export interface ListUsersQuery {
  keyword?: string
  status?: number
  page?: number
  page_size?: number
}

export interface CreateUserPayload {
  username: string
  password: string
  nickname?: string
  phone?: string
  email?: string
  status?: number
  remark?: string
  roleIds?: string[]
}

export interface UpdateUserPayload {
  nickname?: string
  avatar?: string
  phone?: string
  email?: string
  remark?: string
}

export function listUsersApi(params: ListUsersQuery, silentError = false) {
  return request<PagedReply<UserInfo>>({
    url: '/v1/system/users',
    method: 'GET',
    params,
    silentError,
  })
}

export function createUserApi(data: CreateUserPayload) {
  return request<UserInfo>({
    url: '/v1/system/users',
    method: 'POST',
    data,
  })
}

export function updateUserApi(id: EntityID, data: UpdateUserPayload) {
  return request<UserInfo>({
    url: `/v1/system/users/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteUserApi(id: EntityID) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${id}`,
    method: 'DELETE',
  })
}

export function setUserStatusApi(id: EntityID, status: number) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${id}/status`,
    method: 'PATCH',
    data: { status },
  })
}

export function resetPasswordApi(id: EntityID, newPassword: string) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${id}/reset-password`,
    method: 'POST',
    data: { newPassword },
  })
}

export function assignUserRolesApi(userId: EntityID, roleIds: EntityID[]) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${userId}/roles`,
    method: 'POST',
    data: { roleIds: roleIds.map((x) => String(x)) },
  })
}

// ============================================================================
// 2. 角色管理（对标 GVA Authority）
// ============================================================================

export interface ListRolesQuery {
  keyword?: string
  status?: number
}

export interface CreateRolePayload {
  parentId?: string
  code: string
  name: string
  defaultRouter?: string
  dataScope?: DataScope | string
  warehouseIds?: string[]
  sort?: number
  remark?: string
}

export interface UpdateRolePayload {
  parentId?: string
  name: string
  defaultRouter?: string
  dataScope?: DataScope | string
  warehouseIds?: string[]
  sort?: number
  status?: number
  remark?: string
}

export function listRolesApi(params?: ListRolesQuery, silentError = false) {
  return request<ListReply<RoleInfo>>({
    url: '/v1/system/roles',
    method: 'GET',
    params,
    silentError,
  })
}

export function createRoleApi(data: CreateRolePayload) {
  return request<RoleInfo>({
    url: '/v1/system/roles',
    method: 'POST',
    data,
  })
}

export function updateRoleApi(id: EntityID, data: UpdateRolePayload) {
  return request<RoleInfo>({
    url: `/v1/system/roles/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteRoleApi(id: EntityID) {
  return request<Record<string, never>>({
    url: `/v1/system/roles/${id}`,
    method: 'DELETE',
  })
}

export function getRoleMenuIdsApi(roleId: EntityID) {
  return request<IDListReply>({
    url: `/v1/system/roles/${roleId}/menus`,
    method: 'GET',
  })
}

export function assignRoleMenusApi(roleId: EntityID, menuIds: EntityID[]) {
  return request<Record<string, never>>({
    url: `/v1/system/roles/${roleId}/menus`,
    method: 'POST',
    data: { menuIds: menuIds.map((x) => String(x)) },
  })
}

export function getRoleApiIdsApi(roleId: EntityID) {
  return request<IDListReply>({
    url: `/v1/system/roles/${roleId}/apis`,
    method: 'GET',
  })
}

export function assignRoleApisApi(roleId: EntityID, apiIds: EntityID[]) {
  return request<Record<string, never>>({
    url: `/v1/system/roles/${roleId}/apis`,
    method: 'POST',
    data: { apiIds: apiIds.map((x) => String(x)) },
  })
}

// ============================================================================
// 3. 动态菜单与按钮管理
// ============================================================================

export interface MenuPayload {
  parentId?: string
  type: MenuNodeType | number
  name?: string
  path?: string
  component?: string
  redirect?: string
  title: string
  icon?: string
  permsCode?: string
  sort?: number
  hidden?: boolean
  keepAlive?: boolean
  status?: number
}

export function getMenuTreeApi() {
  return request<ListReply<MenuInfo>>({
    url: '/v1/system/menus/tree',
    method: 'GET',
  })
}

export function createMenuApi(data: MenuPayload) {
  return request<MenuInfo>({
    url: '/v1/system/menus',
    method: 'POST',
    data,
  })
}

export function updateMenuApi(id: EntityID, data: MenuPayload) {
  return request<MenuInfo>({
    url: `/v1/system/menus/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteMenuApi(id: EntityID) {
  return request<Record<string, never>>({
    url: `/v1/system/menus/${id}`,
    method: 'DELETE',
  })
}

// ============================================================================
// 4. 后端 API 资源管理
// ============================================================================

export interface ListApisQuery {
  group?: string
  keyword?: string
  page?: number
  page_size?: number
}

export interface CreateApiPayload {
  group: string
  operation: string
  method: string
  path: string
  description?: string
}

export interface UpdateApiPayload {
  group: string
  method: string
  path: string
  description?: string
}

export function listApisApi(params: ListApisQuery, silentError = false) {
  return request<PagedReply<ApiInfo>>({
    url: '/v1/system/apis',
    method: 'GET',
    params,
    silentError,
  })
}

export function createApiApi(data: CreateApiPayload) {
  return request<ApiInfo>({
    url: '/v1/system/apis',
    method: 'POST',
    data,
  })
}

export function updateApiApi(id: EntityID, data: UpdateApiPayload) {
  return request<ApiInfo>({
    url: `/v1/system/apis/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteApiApi(id: EntityID) {
  return request<Record<string, never>>({
    url: `/v1/system/apis/${id}`,
    method: 'DELETE',
  })
}

// ============================================================================
// 5. 操作审计日志
// ============================================================================

export interface ListOperationLogsQuery {
  username?: string
  operation?: string
  trace_id?: string
  status_code?: number
  page?: number
  page_size?: number
}

export function listOperationLogsApi(params: ListOperationLogsQuery, silentError = false) {
  return request<PagedReply<OperationLogInfo>>({
    url: '/v1/system/operation-logs',
    method: 'GET',
    params,
    silentError,
  })
}
