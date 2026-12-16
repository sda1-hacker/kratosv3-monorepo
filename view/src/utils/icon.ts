import type { Component } from 'vue'
import {
  IconApps,
  IconBranch,
  IconCheckCircle,
  IconCode,
  IconCommand,
  IconDashboard,
  IconFile,
  IconFolder,
  IconLink,
  IconLock,
  IconMenu,
  IconSafe,
  IconSettings,
  IconStorage,
  IconUser,
  IconUserGroup,
} from '@arco-design/web-vue/es/icon'

/**
 * 将后端 menus.icon 字段（兼容 Element/GVA 命名与 Arco 命名）映射为 Arco 图标组件
 */
const ICON_MAP: Record<string, Component> = {
  Odometer: IconDashboard,
  Dashboard: IconDashboard,
  Setting: IconSettings,
  Settings: IconSettings,
  User: IconUser,
  UserFilled: IconUserGroup,
  UserGroup: IconUserGroup,
  Menu: IconMenu,
  Connection: IconLink,
  Link: IconLink,
  Document: IconFile,
  File: IconFile,
  Folder: IconFolder,
  Branch: IconBranch,
  Apps: IconApps,
  Storage: IconStorage,
  Lock: IconLock,
  Safe: IconSafe,
  Code: IconCode,
  Command: IconCommand,
  CheckCircle: IconCheckCircle,
}

export const AVAILABLE_ICONS = Object.keys(ICON_MAP)

export function resolveMenuIcon(name?: string): Component {
  if (!name) return IconApps
  return ICON_MAP[name] || IconApps
}
