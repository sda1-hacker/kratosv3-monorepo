import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  getMeApi,
  loginApi,
  logoutApi,
  switchMyRoleApi,
  type LoginPayload,
} from '@/api/auth'
import type { EntityID, MenuInfo, UserInfo } from '@/types/iam'
import { clearTokens, getAccessToken, setTokens } from '@/utils/token'

export const useUserStore = defineStore('user', () => {
  const user = ref<UserInfo | null>(null)
  const menus = ref<MenuInfo[]>([])
  const permsCodes = ref<string[]>([])
  const apiOperations = ref<string[]>([])
  const routesLoaded = ref(false)
  const registeredRouteNames = ref<string[]>([])

  const isLoggedIn = computed(() => Boolean(getAccessToken()))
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

  /** 查找第一个可跳转的叶子页面路径（用于登录后的默认首页） */
  function getFirstAccessiblePath(): string {
    const walk = (nodes: MenuInfo[]): string => {
      for (const node of nodes) {
        if (node.hidden) continue
        if (node.type === 2 && node.path) {
          return node.path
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
    apiOperations.value = res.apiOperations || []
    return res
  }

  async function switchRole(roleId: EntityID) {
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
    } finally {
      resetSession()
    }
  }

  function resetSession() {
    clearTokens()
    user.value = null
    menus.value = []
    permsCodes.value = []
    apiOperations.value = []
    routesLoaded.value = false
    registeredRouteNames.value = []
  }

  return {
    user,
    menus,
    permsCodes,
    apiOperations,
    routesLoaded,
    registeredRouteNames,
    isLoggedIn,
    isSuperAdmin,
    hasPermission,
    getFirstAccessiblePath,
    login,
    fetchProfile,
    switchRole,
    logout,
    resetSession,
  }
})
