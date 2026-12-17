<template>
  <div class="layout-shell">
    <!-- 桌面端左侧导航 -->
    <aside class="layout-sider" :class="{ 'is-collapsed': appStore.sidebarCollapsed }">
      <div class="brand-area" @click="router.push(userStore.getFirstAccessiblePath())">
        <div class="brand-seal">紙</div>
        <div v-if="!appStore.sidebarCollapsed" class="brand-copy">
          <div class="brand-title">{{ appTitle }}</div>
          <div class="brand-sub">Enterprise Workspace</div>
        </div>
      </div>

      <div class="sider-menu-wrap">
        <a-menu
          :collapsed="appStore.sidebarCollapsed"
          :selected-keys="[activeMenuKey]"
          auto-open-selected
          @menu-item-click="handleMenuClick"
        >
          <SidebarMenu :menus="userStore.menus" />
        </a-menu>
      </div>

      <div class="sider-footer">
        <span v-if="!appStore.sidebarCollapsed" class="kami-meta">v1.0.0</span>
        <a-button type="text" size="mini" @click="appStore.toggleSidebar()">
          <template #icon>
            <icon-menu-unfold v-if="appStore.sidebarCollapsed" />
            <icon-menu-fold v-else />
          </template>
        </a-button>
      </div>
    </aside>

    <!-- 移动端抽屉导航 -->
    <a-drawer
      v-model:visible="appStore.mobileDrawerOpen"
      placement="left"
      :width="240"
      :footer="false"
      title="中枢导航"
    >
      <a-menu
        :selected-keys="[activeMenuKey]"
        auto-open-selected
        @menu-item-click="handleMobileMenuClick"
      >
        <SidebarMenu :menus="userStore.menus" />
      </a-menu>
    </a-drawer>

    <!-- 右侧主内容区 -->
    <div class="layout-main">
      <header class="layout-header">
        <div class="header-left">
          <a-button
            class="mobile-menu-trigger"
            type="text"
            size="small"
            @click="appStore.mobileDrawerOpen = true"
          >
            <template #icon><icon-menu /></template>
          </a-button>

          <a-breadcrumb>
            <a-breadcrumb-item>控制台</a-breadcrumb-item>
            <a-breadcrumb-item v-for="crumb in breadcrumbs" :key="crumb">
              {{ crumb }}
            </a-breadcrumb-item>
          </a-breadcrumb>
        </div>

        <div class="header-right">
          <!-- 当前身份角色标签 -->
          <span v-if="primaryRoleLabel" class="kami-tag">{{ primaryRoleLabel }}</span>

          <a-tooltip content="刷新权限与菜单">
            <a-button type="text" size="small" :loading="refreshing" @click="handleRefreshSession">
              <template #icon><icon-refresh /></template>
            </a-button>
          </a-tooltip>

          <a-dropdown trigger="click" position="br">
            <button class="user-trigger" type="button">
              <a-avatar :size="28" class="user-avatar">
                {{ avatarInitial }}
              </a-avatar>
              <span class="user-name">{{ userStore.user?.nickname || userStore.user?.username || '用户' }}</span>
              <icon-down class="user-caret" />
            </button>

            <template #content>
              <a-doption @click="router.push('/profile')">
                <template #icon><icon-user /></template>
                个人中心与改密
              </a-doption>
              <a-divider style="margin: 4px 0" />
              <a-doption @click="handleLogout">
                <template #icon><icon-export /></template>
                退出登录
              </a-doption>
            </template>
          </a-dropdown>
        </div>
      </header>

      <!-- 多标签页导航（对标 GVA TagsView，支持 keep-alive 缓存） -->
      <div v-if="appStore.visitedTabs.length > 0" class="tabs-bar">
        <div class="tabs-scroll">
          <div
            v-for="tab in appStore.visitedTabs"
            :key="tab.path"
            class="tab-pill"
            :class="{ 'is-active': tab.path === route.path }"
            @click="router.push(tab.path)"
          >
            <span>{{ tab.title }}</span>
            <icon-close
              v-if="!tab.affix && appStore.visitedTabs.length > 1"
              class="tab-close"
              @click.stop="handleCloseTab(tab.path)"
            />
          </div>
        </div>
        <a-button
          v-if="appStore.visitedTabs.length > 1"
          type="text"
          size="mini"
          class="tabs-action"
          @click="appStore.closeOtherTabs(route.path)"
        >
          关闭其他
        </a-button>
      </div>

      <!-- 页面内容渲染区 -->
      <main class="layout-content">
        <router-view v-slot="{ Component, route: currentRoute }">
          <keep-alive :include="appStore.cachedViews">
            <component :is="Component" :key="currentRoute.fullPath" />
          </keep-alive>
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import SidebarMenu from '@/layout/SidebarMenu.vue'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { clearDynamicRoutes, syncDynamicRoutes } from '@/router/dynamic'
import type { MenuInfo } from '@/types/iam'

const appTitle = import.meta.env.VITE_APP_TITLE || '企业管理平台'
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()
const refreshing = ref(false)

const activeMenuKey = computed(() => route.path)

const avatarInitial = computed(() => {
  const name = userStore.user?.nickname || userStore.user?.username || 'A'
  return name.slice(0, 1).toUpperCase()
})

const primaryRoleLabel = computed(() => {
  const roles = userStore.user?.roles || []
  const roleNames = userStore.user?.roleNames || []
  const roleIds = userStore.user?.roleIds || []
  const defId = Number(userStore.user?.defaultRoleId || 0)
  if (defId > 0) {
    const idx = roleIds.findIndex((id) => Number(id) === defId)
    if (idx >= 0) {
      return roleNames[idx] || (roles[idx] === 'super_admin' ? '超级管理员' : roles[idx] || '')
    }
  }
  const saIdx = roles.indexOf('super_admin')
  if (saIdx >= 0) {
    return roleNames[saIdx] || '超级管理员'
  }
  return roleNames[0] || roles[0] || ''
})

/** 根据后端菜单树解析当前页面面包屑路径 */
const breadcrumbs = computed<string[]>(() => {
  const path = route.path
  const findTrail = (nodes: MenuInfo[], acc: string[]): string[] | null => {
    for (const n of nodes) {
      const next = [...acc, n.title]
      if (n.path === path) return next
      if (n.children?.length) {
        const res = findTrail(n.children, next)
        if (res) return res
      }
    }
    return null
  }
  const found = findTrail(userStore.menus, [])
  if (found) return found
  const metaTitle = route.meta?.title as string | undefined
  return metaTitle ? [metaTitle] : []
})

function handleMenuClick(key: string) {
  if (key && key !== route.path) {
    router.push(key)
  }
}

function handleMobileMenuClick(key: string) {
  appStore.mobileDrawerOpen = false
  handleMenuClick(key)
}

function handleCloseTab(path: string) {
  const nextPath = appStore.removeTab(path, userStore.getFirstAccessiblePath())
  if (path === route.path && nextPath) {
    router.push(nextPath)
  }
}

async function handleRefreshSession() {
  refreshing.value = true
  try {
    await userStore.fetchProfile()
    userStore.registeredRouteNames = syncDynamicRoutes(
      router,
      userStore.registeredRouteNames,
      userStore.menus,
      (validMeta) => appStore.syncTabsWithRoutes(validMeta),
      userStore.getFirstAccessiblePath(),
    )
    Message.success('菜单与权限已同步刷新')
  } finally {
    refreshing.value = false
  }
}

async function handleLogout() {
  const oldNames = [...userStore.registeredRouteNames]
  clearDynamicRoutes(router, oldNames)
  await userStore.logout()
  appStore.resetTabs()
  Message.success('已安全退出登录')
  router.replace('/login')
}
</script>

<style scoped>
.layout-shell {
  display: flex;
  min-height: 100vh;
  background-color: var(--kami-parchment);
}

.layout-sider {
  width: 232px;
  flex-shrink: 0;
  background-color: var(--kami-ivory);
  border-right: 1px solid var(--kami-border);
  display: flex;
  flex-direction: column;
  position: sticky;
  top: 0;
  height: 100vh;
  transition: width 0.2s ease;
}

.layout-sider.is-collapsed {
  width: 68px;
}

.brand-area {
  height: 60px;
  padding: 0 18px;
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  border-bottom: 1px solid var(--kami-border);
}

.brand-seal {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  background-color: var(--kami-brand);
  color: var(--kami-ivory);
  font-family: var(--kami-serif);
  font-size: 16px;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.brand-copy {
  overflow: hidden;
  white-space: nowrap;
}

.brand-title {
  font-family: var(--kami-serif);
  font-size: 15px;
  font-weight: 500;
  color: var(--kami-ink);
  line-height: 1.25;
}

.brand-sub {
  font-size: 11px;
  color: var(--kami-stone);
  letter-spacing: 0.03em;
}

.sider-menu-wrap {
  flex: 1;
  overflow-y: auto;
  padding: 12px 10px;
}

.sider-footer {
  height: 44px;
  padding: 0 16px;
  border-top: 1px solid var(--kami-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.layout-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.layout-header {
  height: 60px;
  padding: 0 28px;
  background-color: var(--kami-ivory);
  border-bottom: 1px solid var(--kami-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  position: sticky;
  top: 0;
  z-index: 20;
}

.header-left,
.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.mobile-menu-trigger {
  display: none;
}

.user-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 8px;
  border: none;
  background: transparent;
  border-radius: 6px;
  cursor: pointer;
  color: var(--kami-ink);
}

.user-trigger:hover {
  background-color: var(--kami-code-bg);
}

.user-avatar {
  background-color: var(--kami-brand);
  color: var(--kami-ivory);
  font-family: var(--kami-serif);
  font-size: 13px;
}

.user-name {
  font-size: 13.5px;
  color: var(--kami-ink);
}

.user-caret {
  font-size: 12px;
  color: var(--kami-stone);
}

.tabs-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 28px;
  background-color: var(--kami-parchment);
  border-bottom: 1px solid var(--kami-border);
}

.tabs-scroll {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
}

.tab-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  border-radius: 5px;
  font-size: 12.5px;
  color: var(--kami-olive);
  background-color: transparent;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.tab-pill:hover {
  background-color: var(--kami-code-bg);
  color: var(--kami-ink);
}

.tab-pill.is-active {
  background-color: var(--kami-ivory);
  color: var(--kami-brand);
  font-weight: 500;
  border: 1px solid var(--kami-border);
}

.tab-close {
  font-size: 11px;
  color: var(--kami-stone);
  border-radius: 50%;
  padding: 1px;
}

.tab-close:hover {
  background-color: var(--kami-sand);
  color: var(--kami-ink);
}

.tabs-action {
  color: var(--kami-stone);
  flex-shrink: 0;
}

.layout-content {
  flex: 1;
  padding: 24px 28px 36px;
  max-width: 1480px;
  width: 100%;
  margin: 0 auto;
}

@media (max-width: 960px) {
  .layout-sider {
    display: none;
  }
  .mobile-menu-trigger {
    display: inline-flex;
  }
  .layout-header,
  .tabs-bar,
  .layout-content {
    padding-left: 16px;
    padding-right: 16px;
  }
}
</style>
