import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  getMeApi,
  loginApi,
  logoutApi,
  switchMyRoleApi,
  type LoginPayload,
} from '@/api/auth'
import type { MenuInfo, UserInfo } from '@/types/iam'
import { isResolvableMenuNode, normalizeRoutePath } from '@/router/dynamic'
import { clearTokens, getAccessToken, setTokens } from '@/utils/token'

export const useUserStore = defineStore('user', () => {
  const user = ref<UserInfo | null>(null)
  const menus = ref<MenuInfo[]>([])
  const permsCodes = ref<string[]>([])
  const defaultRouter = ref<string>('')
  const routesLoaded = ref(false)
  const registeredRouteNames = ref<string[]>([])

  const isSuperAdmin = computed(() => (user.value?.roles || []).includes('super_admin'))

  /** 校验当前用户是否拥有某个按钮权限码（super_admin 自动拥有全部权限） */
  function hasPermission(code: string | string[]): boolean {
    if (isSuperAdmin.value) return true
    const owned = new Set(permsCodes.value)
    if (Array.isArray(code)) {
      return code.some((c) => owned.has(c))
    }
    return owned.has(code)
  }

  function hasAccessiblePath(nodes: MenuInfo[], targetPath: string): boolean {
    const cleanTarget = normalizeRoutePath(targetPath)
    for (const node of nodes) {
      if (isResolvableMenuNode(node) && normalizeRoutePath(node.path!) === cleanTarget) {
        return true
      }
      if (node.children?.length && hasAccessiblePath(node.children, cleanTarget)) {
        return true
      }
    }
    return false
  }

  /** 优先跳转当前默认角色配置的 defaultRouter（若在已授权且组件可解析的菜单中），否则回退到首个可访问页面 */
  function getFirstAccessiblePath(): string {
    if (defaultRouter.value && hasAccessiblePath(menus.value, defaultRouter.value)) {
      return normalizeRoutePath(defaultRouter.value)
    }
    const walk = (nodes: MenuInfo[]): string => {
      for (const node of nodes) {
        if (node.hidden) continue
        if (isResolvableMenuNode(node)) {
          return normalizeRoutePath(node.path!)
        }
        if (node.children?.length) {
          const found = walk(node.children)
          if (found) return found
        }
      }
      return ''
    }
    return walk(menus.value) || '/profile'
  }

  async function login(payload: LoginPayload) {
    const res = await loginApi(payload)
    setTokens(res.tokens.accessToken, res.tokens.refreshToken)
    user.value = res.user
    routesLoaded.value = false
    return res
  }

  async function fetchProfile() {
    const res = await getMeApi()
    user.value = res.user
    menus.value = res.menus || []
    permsCodes.value = res.permsCodes || []
    defaultRouter.value = res.defaultRouter || ''
    return res
  }

  async function switchRole(roleId: number) {
    const updated = await switchMyRoleApi(roleId)
    user.value = updated
    await fetchProfile()
    return updated
  }

  async function logout() {
    try {
      if (getAccessToken()) {
        await logoutApi()
      }
    } catch {
      // 后端注销为 best-effort（如 Token 已过期或网关暂不可达时仍确保本地安全退出）
    } finally {
      resetSession()
    }
  }

  function resetSession() {
    clearTokens()
    user.value = null
    menus.value = []
    permsCodes.value = []
    defaultRouter.value = ''
    routesLoaded.value = false
    registeredRouteNames.value = []
  }

  function hasRoutePath(targetPath: string): boolean {
    return hasAccessiblePath(menus.value, targetPath)
  }

  return {
    user,
    menus,
    permsCodes,
    defaultRouter,
    routesLoaded,
    registeredRouteNames,
    isSuperAdmin,
    hasPermission,
    hasRoutePath,
    getFirstAccessiblePath,
    login,
    fetchProfile,
    switchRole,
    logout,
    resetSession,
  }
})
