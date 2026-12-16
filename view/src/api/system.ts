import { request } from '@/utils/request'
import type {
  ApiInfo,
  DataScope,
  DepartmentInfo,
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
  deptId?: number
  page?: number
  pageSize?: number
}

export interface CreateUserPayload {
  username: string
  password: string
  nickname?: string
  phone?: string
  email?: string
  status?: number
  deptId?: number
  remark?: string
  roleIds?: number[]
}

export interface UpdateUserPayload {
  nickname?: string
  avatar?: string
  phone?: string
  email?: string
  deptId?: number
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

export function updateUserApi(id: number, data: UpdateUserPayload) {
  return request<UserInfo>({
    url: `/v1/system/users/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteUserApi(id: number) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${id}`,
    method: 'DELETE',
  })
}

export function setUserStatusApi(id: number, status: number) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${id}/status`,
    method: 'PATCH',
    data: { status },
  })
}

export function resetPasswordApi(id: number, newPassword: string) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${id}/reset-password`,
    method: 'POST',
    data: { newPassword },
  })
}

export function assignUserRolesApi(userId: number, roleIds: number[]) {
  return request<Record<string, never>>({
    url: `/v1/system/users/${userId}/roles`,
    method: 'POST',
    data: { roleIds },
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
  parentId?: number
  code: string
  name: string
  defaultRouter?: string
  dataScope?: DataScope | string
  scopeIds?: number[]
  sort?: number
  remark?: string
}

export interface UpdateRolePayload {
  parentId?: number
  name: string
  defaultRouter?: string
  dataScope?: DataScope | string
  scopeIds?: number[]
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

export function updateRoleApi(id: number, data: UpdateRolePayload) {
  return request<RoleInfo>({
    url: `/v1/system/roles/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteRoleApi(id: number) {
  return request<Record<string, never>>({
    url: `/v1/system/roles/${id}`,
    method: 'DELETE',
  })
}

export function getRoleMenuIdsApi(roleId: number) {
  return request<IDListReply>({
    url: `/v1/system/roles/${roleId}/menus`,
    method: 'GET',
  })
}

export function assignRoleMenusApi(roleId: number, menuIds: number[]) {
  return request<Record<string, never>>({
    url: `/v1/system/roles/${roleId}/menus`,
    method: 'POST',
    data: { menuIds },
  })
}

export function getRoleApiIdsApi(roleId: number) {
  return request<IDListReply>({
    url: `/v1/system/roles/${roleId}/apis`,
    method: 'GET',
  })
}

export function assignRoleApisApi(roleId: number, apiIds: number[]) {
  return request<Record<string, never>>({
    url: `/v1/system/roles/${roleId}/apis`,
    method: 'POST',
    data: { apiIds },
  })
}

// ============================================================================
// 3. 动态菜单与按钮管理
// ============================================================================

export interface MenuPayload {
  parentId?: number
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

export function updateMenuApi(id: number, data: MenuPayload) {
  return request<MenuInfo>({
    url: `/v1/system/menus/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteMenuApi(id: number) {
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
  pageSize?: number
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

const API_PAGE_SIZE = 200
const API_MAX_PAGES = 50 // 安全护栏：最多分批拉取 50 页（10,000 条），防止异常数据死循环
const API_FETCH_CONCURRENCY = 4 // 控制并发翻页数，兼顾速度与后端限流保护

/**
 * 按后端单页上限（200 条）自动分批分页拉取全部匹配 API：
 * - 总数 <= 200 时仅发 1 次请求，无额外开销；
 * - 总数 > 200 时按页分批拉全并按 id 去重，既保留后端 200 条防打挂护栏，又避免静默截断。
 */
export async function listAllApisApi(
  params?: Pick<ListApisQuery, 'group' | 'keyword'>,
  silentError = false,
): Promise<PagedReply<ApiInfo>> {
  const first = await listApisApi(
    {
      group: params?.group,
      keyword: params?.keyword,
      page: 1,
      pageSize: API_PAGE_SIZE,
    },
    silentError,
  )
  const items: ApiInfo[] = [...(first.items || [])]
  const total = Number(first.total || items.length)

  if (items.length >= total || items.length < API_PAGE_SIZE) {
    return { items, total }
  }

  const totalPages = Math.min(Math.ceil(total / API_PAGE_SIZE), API_MAX_PAGES)
  const restPages: number[] = []
  for (let p = 2; p <= totalPages; p++) {
    restPages.push(p)
  }

  for (let i = 0; i < restPages.length; i += API_FETCH_CONCURRENCY) {
    const batch = restPages.slice(i, i + API_FETCH_CONCURRENCY)
    const results = await Promise.all(
      batch.map((page) =>
        listApisApi(
          {
            group: params?.group,
            keyword: params?.keyword,
            page,
            pageSize: API_PAGE_SIZE,
          },
          silentError,
        ),
      ),
    )
    for (const res of results) {
      if (res.items?.length) {
        items.push(...res.items)
      }
    }
  }

  // 跨页去重，避免翻页期间发生增删导致同一条 API 重复渲染
  const deduped: ApiInfo[] = []
  const seen = new Set<number>()
  for (const item of items) {
    if (!seen.has(item.id)) {
      seen.add(item.id)
      deduped.push(item)
    }
  }

  return { items: deduped, total }
}

export function createApiApi(data: CreateApiPayload) {
  return request<ApiInfo>({
    url: '/v1/system/apis',
    method: 'POST',
    data,
  })
}

export function updateApiApi(id: number, data: UpdateApiPayload) {
  return request<ApiInfo>({
    url: `/v1/system/apis/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteApiApi(id: number) {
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
  traceId?: string
  statusCode?: number
  page?: number
  pageSize?: number
}

export function listOperationLogsApi(params: ListOperationLogsQuery, silentError = false) {
  return request<PagedReply<OperationLogInfo>>({
    url: '/v1/system/operation-logs',
    method: 'GET',
    params,
    silentError,
  })
}

// ============================================================================
// 6. 部门 / 组织管理
// ============================================================================

export interface ListDepartmentsQuery {
  keyword?: string
  status?: number
}

export interface DepartmentPayload {
  parentId?: number
  name: string
  code?: string
  leader?: string
  phone?: string
  email?: string
  sort?: number
  status?: number
  remark?: string
}

export function listDepartmentsApi(params?: ListDepartmentsQuery, silentError = false) {
  return request<ListReply<DepartmentInfo>>({
    url: '/v1/system/depts',
    method: 'GET',
    params,
    silentError,
  })
}

export function createDepartmentApi(data: DepartmentPayload) {
  return request<DepartmentInfo>({
    url: '/v1/system/depts',
    method: 'POST',
    data,
  })
}

export function updateDepartmentApi(id: number, data: DepartmentPayload) {
  return request<DepartmentInfo>({
    url: `/v1/system/depts/${id}`,
    method: 'PUT',
    data,
  })
}

export function deleteDepartmentApi(id: number) {
  return request<Record<string, never>>({
    url: `/v1/system/depts/${id}`,
    method: 'DELETE',
  })
}
