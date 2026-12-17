/**
 * IAM & BFF 前后端契约类型定义（100% 对齐 Kratos v3 encoding/json 序列化协议）
 * 说明：
 *   1. Kratos v3 默认使用 Go 标准库 encoding/json：底层传输为 snake_case 键名 + 原生 JSON number；
 *   2. src/utils/request.ts 在网络边界自动完成 snake_case <-> camelCase 键名转换，
 *      因此前端业务代码全程使用自然流畅的 camelCase 与 number ID。
 */

export type DataScope = 'ALL' | 'DEPT_AND_CHILD' | 'DEPT' | 'CUSTOM' | 'SELF'

/** 菜单节点类型：1-目录 2-菜单页面 3-按钮权限点 */
export type MenuNodeType = 1 | 2 | 3

/** JWT 双令牌 */
export interface TokenPair {
  accessToken: string
  refreshToken: string
}

/** 用户视图对象（对应 proto UserInfo） */
export interface UserInfo {
  id: number
  username: string
  nickname?: string
  avatar?: string
  phone?: string
  email?: string
  status?: number // 1-正常 0-禁用
  defaultRoleId?: number
  deptId?: number
  deptName?: string
  remark?: string
  roles?: string[]
  roleIds?: number[]
  roleNames?: string[]
  createdAt?: string
}

/** 组织 / 部门树节点（对应 proto DepartmentInfo） */
export interface DepartmentInfo {
  id: number
  parentId?: number
  name: string
  code?: string
  leader?: string
  phone?: string
  email?: string
  sort?: number
  status?: number // 1-启用 0-禁用
  remark?: string
  children?: DepartmentInfo[]
}

/** 角色树节点对象（对应 proto RoleInfo） */
export interface RoleInfo {
  id: number
  parentId?: number
  code: string
  name: string
  defaultRouter?: string
  dataScope?: DataScope | string
  scopeIds?: number[]
  sort?: number
  status?: number // 1-启用 0-禁用
  remark?: string
  children?: RoleInfo[]
}

/** 动态菜单与按钮树节点（对应 proto MenuInfo） */
export interface MenuInfo {
  id: number
  parentId?: number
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
  id: number
  group: string
  operation: string
  method?: string
  path?: string
  description?: string
}

/** 操作审计日志（对应 proto OperationLogInfo） */
export interface OperationLogInfo {
  id: number
  operatorId?: number
  username?: string
  operation: string
  method?: string
  path?: string
  clientIp?: string
  statusCode?: number
  latencyMs?: number
  errorMessage?: string
  traceId?: string
  createdAt?: string
}

/** 图形验证码响应 */
export interface CaptchaReply {
  enabled?: boolean
  captchaId?: string
  picBase64?: string
  captchaLength?: number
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
  defaultRouter?: string
}

/** 列表与通用响应 */
export interface PagedReply<T> {
  items?: T[]
  total?: number
}

export interface ListReply<T> {
  items?: T[]
}

export interface IDListReply {
  ids?: number[]
}

/** Kratos 标准错误体 */
export interface KratosErrorResponse {
  code?: number
  reason?: string
  message?: string
  metadata?: Record<string, string>
}

/** 安全转为数字（兼容缺省/零值省略） */
export function toNum(v: string | number | undefined | null, fallback = 0): number {
  if (v === undefined || v === null || v === '') return fallback
  const n = Number(v)
  return Number.isNaN(n) ? fallback : n
}
