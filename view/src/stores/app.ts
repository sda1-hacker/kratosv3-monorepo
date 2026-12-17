import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface TabItem {
  path: string
  name: string
  title: string
  affix?: boolean
  keepAlive?: boolean
}

export const useAppStore = defineStore('app', () => {
  const sidebarCollapsed = ref(false)
  const mobileDrawerOpen = ref(false)
  const visitedTabs = ref<TabItem[]>([])
  const cachedViews = ref<string[]>([])

  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function addTab(tab: TabItem) {
    if (!tab.path || tab.path === '/login' || tab.path === '/403' || tab.path === '/404') {
      return
    }
    const existing = visitedTabs.value.find((t) => t.path === tab.path)
    if (!existing) {
      visitedTabs.value.push({ ...tab })
    } else {
      existing.name = tab.name
      existing.title = tab.title
      existing.affix = tab.affix
      existing.keepAlive = tab.keepAlive
    }
    if (tab.keepAlive && tab.name) {
      if (!cachedViews.value.includes(tab.name)) {
        cachedViews.value.push(tab.name)
      }
    } else if (tab.name) {
      cachedViews.value = cachedViews.value.filter((n) => n !== tab.name)
    }
  }

  /** 动态路由刷新后，清理已失效的标签页与 KeepAlive 缓存，并同步更新标题/缓存配置 */
  function syncTabsWithRoutes(
    validMetaByPath: Map<string, { name: string; title: string; keepAlive?: boolean; affix?: boolean }>,
  ) {
    visitedTabs.value = visitedTabs.value
      .filter((t) => t.path === '/profile' || validMetaByPath.has(t.path))
      .map((t) => {
        const meta = validMetaByPath.get(t.path)
        if (!meta) return t
        return {
          ...t,
          name: meta.name,
          title: meta.title,
          keepAlive: meta.keepAlive,
          affix: meta.affix,
        }
      })
    const activeCacheNames = new Set(
      visitedTabs.value.filter((t) => t.keepAlive && t.name).map((t) => t.name),
    )
    cachedViews.value = cachedViews.value.filter((n) => activeCacheNames.has(n))
  }

  function removeTab(path: string, fallbackPath = '/profile'): string {
    const idx = visitedTabs.value.findIndex((t) => t.path === path)
    if (idx === -1) return ''
    const target = visitedTabs.value[idx]
    if (target?.affix) return ''

    visitedTabs.value.splice(idx, 1)
    if (target?.name) {
      cachedViews.value = cachedViews.value.filter((n) => n !== target.name)
    }
    const nextTab = visitedTabs.value[idx] || visitedTabs.value[idx - 1]
    return nextTab?.path || fallbackPath
  }

  function closeOtherTabs(keepPath: string) {
    visitedTabs.value = visitedTabs.value.filter((t) => t.affix || t.path === keepPath)
    const keepNames = new Set(visitedTabs.value.filter((t) => t.keepAlive).map((t) => t.name))
    cachedViews.value = cachedViews.value.filter((n) => keepNames.has(n))
  }

  function resetTabs() {
    visitedTabs.value = []
    cachedViews.value = []
  }

  return {
    sidebarCollapsed,
    mobileDrawerOpen,
    visitedTabs,
    cachedViews,
    toggleSidebar,
    addTab,
    syncTabsWithRoutes,
    removeTab,
    closeOtherTabs,
    resetTabs,
  }
})
