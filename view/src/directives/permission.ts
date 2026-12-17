import { watchEffect, type App, type Directive, type WatchStopHandle } from 'vue'
import { useUserStore } from '@/stores/user'

const stopHandles = new WeakMap<HTMLElement, WatchStopHandle>()
const originalDisplay = new WeakMap<HTMLElement, string>()

function bindPermissionWatcher(el: HTMLElement, required: string | string[] | undefined) {
  stopHandles.get(el)?.()
  if (!originalDisplay.has(el)) {
    originalDisplay.set(el, el.style.display || '')
  }

  if (!required || (Array.isArray(required) && required.length === 0)) {
    el.style.display = originalDisplay.get(el) || ''
    return
  }

  const userStore = useUserStore()
  // 使用响应式 watchEffect 显隐控制而非永久 removeChild，
  // 确保 KeepAlive 缓存页面在“刷新权限与菜单”后按钮即时同步生效
  const stop = watchEffect(() => {
    const allowed = userStore.hasPermission(required)
    el.style.display = allowed ? (originalDisplay.get(el) || '') : 'none'
  })
  stopHandles.set(el, stop)
}

/**
 * 按钮级权限指令（响应式支持运行期权限热刷新）：
 *   用法 1：v-permission="'iam:user:create'"
 *   用法 2：v-permission="['iam:user:update', 'iam:user:delete']"（满足其一即显示）
 */
function isSamePermissionBinding(
  a: string | string[] | null | undefined,
  b: string | string[] | null | undefined,
): boolean {
  if (a === b) return true
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((v, idx) => v === b[idx])
  }
  return false
}

const permissionDirective: Directive<HTMLElement, string | string[] | undefined> = {
  mounted(el, binding) {
    bindPermissionWatcher(el, binding.value)
  },
  updated(el, binding) {
    if (!isSamePermissionBinding(binding.value, binding.oldValue)) {
      bindPermissionWatcher(el, binding.value)
    }
  },
  unmounted(el) {
    stopHandles.get(el)?.()
    stopHandles.delete(el)
    originalDisplay.delete(el)
  },
}

export function registerDirectives(app: App) {
  app.directive('permission', permissionDirective)
}
