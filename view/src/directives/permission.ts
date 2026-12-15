import type { App, Directive } from 'vue'
import { useUserStore } from '@/stores/user'

/**
 * 按钮级权限指令（对标 gin-vue-admin v-auth / v-permission）：
 *   用法 1：v-permission="'iam:user:create'"
 *   用法 2：v-permission="['iam:user:update', 'iam:user:delete']"（满足其一即显示）
 * 无权限时自动从 DOM 移除节点。
 */
const permissionDirective: Directive<HTMLElement, string | string[] | undefined> = {
  mounted(el, binding) {
    const required = binding.value
    if (!required || (Array.isArray(required) && required.length === 0)) {
      return
    }
    const userStore = useUserStore()
    if (!userStore.hasPermission(required)) {
      el.parentNode?.removeChild(el)
    }
  },
}

export function registerDirectives(app: App) {
  app.directive('permission', permissionDirective)
}
