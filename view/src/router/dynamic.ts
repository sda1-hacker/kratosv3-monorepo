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

/** 将后端返回的树形菜单扁平提取为挂在 RootLayout 下的 Vue Router 子路由 */
export function buildDynamicRoutes(menus: MenuInfo[]): RouteRecordRaw[] {
  const routes: RouteRecordRaw[] = []

  const walk = (nodes: MenuInfo[]) => {
    for (const node of nodes) {
      if (node.type === 2 && node.path && node.component) {
        const comp = resolveViewComponent(node.component)
        if (comp) {
          const cleanPath = node.path.startsWith('/') ? node.path : `/${node.path}`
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
