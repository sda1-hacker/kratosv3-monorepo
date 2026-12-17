import { Message } from '@arco-design/web-vue'

/** 规范化 Arco Select allow-clear 在清空时可能产生的空字符串 "" 为 undefined */
export function normalizeOptionalNumber(val: number | string | undefined | null): number | undefined {
  if (val === undefined || val === null || val === '') return undefined
  const n = Number(val)
  return Number.isNaN(n) ? undefined : n
}

/** HTTP 方法对应的 Kami 标签配色样式 */
export function methodTagClass(method?: string): string {
  switch ((method || '').toUpperCase()) {
    case 'GET':
      return 'kami-tag-success'
    case 'DELETE':
      return 'kami-tag-danger'
    case 'PUT':
    case 'PATCH':
      return 'kami-tag-warning'
    default:
      return ''
  }
}

/** 复制文本到剪贴板并弹出轻提示 */
export async function copyToClipboard(text: string, label = '内容') {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    Message.success(`已复制 ${label}`)
  } catch {
    Message.info(text)
  }
}

/** 选填 11 位中国大陆手机号校验器（Arco Form validator） */
export function validateOptionalPhone(val: string, cb: (msg?: string) => void) {
  const v = (val || '').trim()
  if (v && !/^1[3-9]\d{9}$/.test(v)) cb('请输入正确的 11 位手机号')
  else cb()
}

/** 选填邮箱校验器（Arco Form validator） */
export function validateOptionalEmail(val: string, cb: (msg?: string) => void) {
  const v = (val || '').trim()
  if (v && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v)) cb('请输入正确的邮箱地址')
  else cb()
}
