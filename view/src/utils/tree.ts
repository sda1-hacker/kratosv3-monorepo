import type { TreeNodeData } from '@arco-design/web-vue'
import type { DepartmentInfo } from '@/types/iam'

interface TreeNodeLike {
  id: number
  children?: this[]
}

/** 递归扁平化任意树形节点数组 */
export function flattenTree<T extends { children?: T[] }>(nodes: T[]): T[] {
  const out: T[] = []
  const walk = (list: T[]) => {
    for (const item of list) {
      out.push(item)
      if (item.children?.length) walk(item.children)
    }
  }
  walk(nodes)
  return out
}

/** 收集所有包含子节点的父节点 ID（用于「全部展开 / 全部收起」） */
export function collectExpandableIds<T extends TreeNodeLike>(nodes: T[]): number[] {
  const ids: number[] = []
  const walk = (list: T[]) => {
    for (const item of list) {
      if (item.children?.length) {
        ids.push(Number(item.id))
        walk(item.children)
      }
    }
  }
  walk(nodes)
  return ids
}

/** 收集 targetId 自身及其全部子孙节点 ID（用于编辑弹窗防环禁用自身与下级） */
export function collectSubtreeIds<T extends TreeNodeLike>(nodes: T[], targetId: number): Set<number> {
  const blocked = new Set<number>()
  if (targetId <= 0) return blocked
  const walk = (list: T[], mark: boolean) => {
    for (const item of list) {
      const hit = mark || item.id === targetId
      if (hit) blocked.add(item.id)
      if (item.children?.length) walk(item.children, hit)
    }
  }
  walk(nodes, false)
  return blocked
}

/** 将部门树转换为 Arco TreeSelect 数据结构 */
export function toDeptTreeSelect(
  nodes: DepartmentInfo[],
  options?: { withCode?: boolean; disabledIds?: Set<number> },
): TreeNodeData[] {
  return nodes.map((d) => ({
    key: d.id,
    title: options?.withCode && d.code ? `${d.name} (${d.code})` : d.name,
    disabled: options?.disabledIds?.has(d.id) || false,
    children: d.children?.length ? toDeptTreeSelect(d.children, options) : undefined,
  }))
}
