<template>
  <template v-for="item in visibleMenus" :key="item.id">
    <a-sub-menu v-if="item.type === 1 && hasVisibleChildren(item)" :key="item.path || item.id">
      <template #icon>
        <component :is="resolveMenuIcon(item.icon)" />
      </template>
      <template #title>{{ item.title }}</template>
      <SidebarMenu :menus="item.children || []" />
    </a-sub-menu>

    <a-menu-item v-else-if="item.type === 2 && item.path" :key="item.path">
      <template #icon>
        <component :is="resolveMenuIcon(item.icon)" />
      </template>
      {{ item.title }}
    </a-menu-item>
  </template>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { MenuInfo } from '@/types/iam'
import { resolveMenuIcon } from '@/utils/icon'

defineOptions({ name: 'SidebarMenu' })

const props = defineProps<{
  menus: MenuInfo[]
}>()

const visibleMenus = computed(() =>
  (props.menus || []).filter((m) => !m.hidden && (m.type === 1 || m.type === 2)),
)

function hasVisibleChildren(item: MenuInfo): boolean {
  return (item.children || []).some((c) => !c.hidden && (c.type === 1 || c.type === 2))
}
</script>
