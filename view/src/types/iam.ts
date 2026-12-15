/**
 * IAM & BFF 前后端契约类型定义（100% 对齐 api/iam/v1/iam.proto 与 api/bff/v1/auth.proto）
 * 说明：Kratos v3 protojson 会将 int64 序列化为字符串（如 "1"），并可能省略零值字段，
 *       因此 ID 统一使用 EntityID（string | number），消费处通过 toId / toNum 规范化处理。
 */

export type EntityID = string | number

export type DataScope = 'ALL' | 'CUSTOM' | 'SELF'

/** 菜单节点类型：1-目录 2-菜单页面 3-按钮权限点 */
export type MenuNodeType = 1 | 2 | 3

/** JWT 双令牌 */
export interface TokenPair {
  accessToken: string
  refreshToken: string
}

/** 用户视图对象（对应 proto UserInfo） */
export interface UserInfo {
  id: string
  username: string
  nickname?: string
  avatar?: string
  phone?: string
  email?: string
  status?: number // 1-正常 0-禁用
  defaultRoleId?: string
  remark?: string
  roles?: string[]
  roleIds?: string[]
  createdAt?: string
}

/** 角色树节点对象（对应 proto RoleInfo） */
export interface RoleInfo {
  id: string
  parentId?: string
  code: string
  name: string
  defaultRouter?: string
  dataScope?: DataScope | string
  warehouseIds?: string[]
  sort?: number
  status?: number // 1-启用 0-禁用
  remark?: string
  children?: RoleInfo[]
}

/** 动态菜单与按钮树节点（对应 proto MenuInfo） */
export interface MenuInfo {
  id: string
  parentId?: string
  type?: MenuNodeType | number // 1-目录 2-菜单 3-按钮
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
  status?: number // 1-启用 0-禁用
  children?: MenuInfo[]
}

/** 后端 API 资源（对应 proto ApiInfo） */
export interface ApiInfo {
  id: string
  group: string
  operation: string
  method?: string
  path?: string
  description?: string
}

/** 操作审计日志（对应 proto OperationLogInfo） */
export interface OperationLogInfo {
  id: string
  operatorId?: string
  username?: string
  operation: string
  method?: string
  path?: string
  clientIp?: string
  statusCode?: number
  latencyMs?: string | number
  errorMessage?: string
  traceId?: string
  createdAt?: string
}

/** 认证与个人中心响应 */
export interface LoginReply {
  tokens: TokenPair
  user: UserInfo
}

export interface RefreshTokenReply {
  tokens: TokenPair
}

export interface GetProfileReply {
  user: UserInfo
  menus?: MenuInfo[]
  permsCodes?: string[]
  apiOperations?: string[]
}

export interface UserMenuTreeReply {
  menus?: MenuInfo[]
  permsCodes?: string[]
}

/** 列表与通用响应 */
export interface PagedReply<T> {
  items?: T[]
  total?: string | number
}

export interface ListReply<T> {
  items?: T[]
}

export interface IDListReply {
  ids?: string[]
}

/** Kratos 标准错误体 */
export interface KratosErrorResponse {
  code?: number
  reason?: string
  message?: string
  metadata?: Record<string, string>
}

/** 将 protojson 的 int64（string/number/undefined）统一转为字符串 ID */
export function toIdStr(v: EntityID | undefined | null): string {
  if (v === undefined || v === null || v === '') return '0'
  return String(v)
}

/** 将 protojson 的 int64/int32 统一转为数字 */
export function toNum(v: EntityID | undefined | null, fallback = 0): number {
  if (v === undefined || v === null || v === '') return fallback
  const n = Number(v)
  return Number.isNaN(n) ? fallback : n
}
