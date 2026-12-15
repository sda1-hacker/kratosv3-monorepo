import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { getAccessToken } from '@/utils/token'
import { clearDynamicRoutes, mountDynamicRoutes } from '@/router/dynamic'

const APP_TITLE = import.meta.env.VITE_APP_TITLE || 'WMS 权限与管理中枢'

const staticRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true },
  },
  {
    path: '/',
    name: 'RootLayout',
    component: () => import('@/layout/MainLayout.vue'),
    children: [
      {
        path: 'profile',
        name: 'UserProfile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心', keepAlive: false },
      },
      {
        path: '403',
        name: 'Forbidden',
        component: () => import('@/views/error/Forbidden.vue'),
        meta: { title: '无权访问' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/NotFound.vue'),
    meta: { title: '页面不存在', public: true },
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: staticRoutes,
})

router.beforeEach(async (to) => {
  const token = getAccessToken()
  const userStore = useUserStore()

  // 1. 登录页处理：已登录则直接跳往首页
  if (to.path === '/login') {
    if (token) {
      return userStore.routesLoaded ? userStore.getFirstAccessiblePath() : '/'
    }
    return true
  }

  // 2. 未登录拦截
  if (!token) {
    return {
      path: '/login',
      query: to.fullPath && to.fullPath !== '/' ? { redirect: to.fullPath } : undefined,
    }
  }

  // 3. 首次进入或刷新页面：拉取个人资料 + 后端动态菜单并挂载动态路由
  if (!userStore.routesLoaded) {
    try {
      await userStore.fetchProfile()
      clearDynamicRoutes(router, userStore.registeredRouteNames)
      const names = mountDynamicRoutes(router, userStore.menus)
      userStore.registeredRouteNames = names
      userStore.routesLoaded = true

      const targetPath = to.path === '/' ? userStore.getFirstAccessiblePath() : to.fullPath
      return { path: targetPath, replace: true }
    } catch {
      userStore.resetSession()
      return { path: '/login', replace: true }
    }
  }

  // 4. 根路径自动跳转第一个有权限的菜单页面
  if (to.path === '/') {
    return { path: userStore.getFirstAccessiblePath(), replace: true }
  }

  return true
})

router.afterEach((to) => {
  const title = (to.meta?.title as string | undefined) || ''
  document.title = title ? `${title} · ${APP_TITLE}` : APP_TITLE

  const appStore = useAppStore()
  if (to.name && !to.meta?.public && to.path !== '/403' && to.path !== '/404') {
    appStore.addTab({
      path: to.path,
      name: String(to.name),
      title: title || String(to.name),
      affix: Boolean(to.meta?.affix),
      keepAlive: Boolean(to.meta?.keepAlive),
    })
  }
})

export default router
