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
    const exists = visitedTabs.value.some((t) => t.path === tab.path)
    if (!exists) {
      visitedTabs.value.push({ ...tab })
    }
    if (tab.keepAlive && tab.name && !cachedViews.value.includes(tab.name)) {
      cachedViews.value.push(tab.name)
    }
  }

  function removeTab(path: string): string {
    const idx = visitedTabs.value.findIndex((t) => t.path === path)
    if (idx === -1) return ''
    const target = visitedTabs.value[idx]
    if (target?.affix) return ''

    visitedTabs.value.splice(idx, 1)
    if (target?.name) {
      cachedViews.value = cachedViews.value.filter((n) => n !== target.name)
    }
    const nextTab = visitedTabs.value[idx] || visitedTabs.value[idx - 1]
    return nextTab?.path || '/dashboard'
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
    removeTab,
    closeOtherTabs,
    resetTabs,
  }
})
