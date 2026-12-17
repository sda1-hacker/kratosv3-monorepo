import type { Router, RouteRecordRaw } from 'vue-router'
import type { MenuInfo } from '@/types/iam'

/**
 * 使用 Vite glob 扫描 src/views 下全部页面组件，
 * 按后端 menus.component 字段（如 "views/system/user/index.vue"）动态映射为懒加载路由。
 */
const viewModules = import.meta.glob('../views/**/*.vue')

function resolveViewComponent(componentPath?: string) {
  if (!componentPath || componentPath === 'Layout') return null
  const normalized = componentPath.replace(/^\/+/, '').replace(/^src\//, '')
  const exactKey = `../${normalized}`
  if (viewModules[exactKey]) {
    return viewModules[exactKey]
  }
  const withViewsKey = normalized.startsWith('views/') ? `../${normalized}` : `../views/${normalized}`
  return viewModules[withViewsKey] || null
}

export function normalizeRoutePath(path: string): string {
  return path.startsWith('/') ? path : `/${path}`
}

/** 校验菜单页面节点是否可映射到本地存在的前端视图组件 */
export function isResolvableMenuNode(node: MenuInfo): boolean {
  return Boolean(node.type === 2 && node.path && resolveViewComponent(node.component))
}

/** 将后端返回的树形菜单扁平提取为挂在 RootLayout 下的 Vue Router 子路由 */
function buildDynamicRoutes(menus: MenuInfo[]): RouteRecordRaw[] {
  const routes: RouteRecordRaw[] = []

  const walk = (nodes: MenuInfo[]) => {
    for (const node of nodes) {
      if (node.type === 2 && node.path && node.component) {
        const comp = resolveViewComponent(node.component)
        if (comp) {
          const cleanPath = normalizeRoutePath(node.path)
          const routeName = node.name || `Menu_${node.id}`
          routes.push({
            path: cleanPath,
            name: routeName,
            component: comp,
            meta: {
              title: node.title,
              icon: node.icon,
              keepAlive: Boolean(node.keepAlive),
              hidden: Boolean(node.hidden),
              affix: cleanPath === '/dashboard',
            },
          })
        }
      }
      if (node.children?.length) {
        walk(node.children)
      }
    }
  }

  walk(menus)
  return routes
}

/** 清理已注册的旧动态路由（退出登录或切换角色后重新挂载时调用） */
export function clearDynamicRoutes(router: Router, names: string[]) {
  for (const name of names) {
    if (router.hasRoute(name)) {
      router.removeRoute(name)
    }
  }
}

/** 向 RootLayout 动态挂载全部菜单页面路由，并返回已注册的路由名列表 */
export function mountDynamicRoutes(router: Router, menus: MenuInfo[]): string[] {
  const routes = buildDynamicRoutes(menus)
  const mountedNames: string[] = []
  for (const r of routes) {
    const name = String(r.name)
    if (router.hasRoute(name)) {
      router.removeRoute(name)
    }
    router.addRoute('RootLayout', r)
    mountedNames.push(name)
  }
  return mountedNames
}

/** 同步刷新动态路由（单次遍历）+ 清理失效 TagsView/KeepAlive；若当前所在页面已被撤销权限，自动跳回首个可访问页 */
export function syncDynamicRoutes(
  router: Router,
  oldNames: string[],
  menus: MenuInfo[],
  onSyncTabs: (
    validMeta: Map<string, { name: string; title: string; keepAlive?: boolean; affix?: boolean }>,
  ) => void,
  fallbackPath: string,
): string[] {
  clearDynamicRoutes(router, [...oldNames])
  const routes = buildDynamicRoutes(menus)
  const mounted: string[] = []
  const validMeta = new Map<string, { name: string; title: string; keepAlive?: boolean; affix?: boolean }>()
  for (const r of routes) {
    const name = String(r.name)
    if (router.hasRoute(name)) {
      router.removeRoute(name)
    }
    router.addRoute('RootLayout', r)
    mounted.push(name)
    validMeta.set(r.path, {
      name,
      title: String(r.meta?.title || name),
      keepAlive: Boolean(r.meta?.keepAlive),
      affix: Boolean(r.meta?.affix),
    })
  }
  onSyncTabs(validMeta)

  const cur = router.currentRoute.value
  if (
    cur.path &&
    cur.path !== '/' &&
    cur.path !== '/login' &&
    cur.path !== '/profile' &&
    cur.path !== '/403' &&
    cur.path !== '/404' &&
    !validMeta.has(cur.path)
  ) {
    void router.replace(fallbackPath || '/profile')
  }
  return mounted
}
