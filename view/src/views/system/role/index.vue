<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">角色管理</h1>
        <p class="kami-subtext">管理父子角色树、WMS 仓库数据权限以及前端菜单/按钮与后端 API 动态授权</p>
      </div>
      <div class="kami-page-actions">
        <a-button v-permission="'iam:role:create'" type="primary" @click="openCreateModal('0')">
          <template #icon><icon-plus /></template>
          新增角色
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <div class="kami-filter-bar">
        <div class="kami-filter-inputs">
          <a-input
            v-model="query.keyword"
            placeholder="搜索角色编码或名称"
            style="width: 220px"
            allow-clear
            @press-enter="fetchList"
          />
          <a-select
            v-model="query.status"
            placeholder="全部状态"
            style="width: 132px"
            allow-clear
            @change="fetchList"
          >
            <a-option :value="1">启用</a-option>
            <a-option :value="0">禁用</a-option>
          </a-select>
          <a-button type="primary" @click="fetchList">查询</a-button>
          <a-button type="secondary" @click="handleReset">重置</a-button>
        </div>
      </div>

      <a-table
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        default-expand-all-rows
        :scroll="{ x: 960 }"
      >
        <template #columns>
          <a-table-column title="角色名称" data-index="name" :width="200">
            <template #cell="{ record }">
              <span style="font-weight: 500">{{ record.name }}</span>
            </template>
          </a-table-column>

          <a-table-column title="角色编码" data-index="code" :width="170">
            <template #cell="{ record }">
              <span class="kami-code">{{ record.code }}</span>
            </template>
          </a-table-column>

          <a-table-column title="默认首页" data-index="defaultRouter" :width="150">
            <template #cell="{ record }">
              <span class="kami-meta">{{ record.defaultRouter || '/dashboard' }}</span>
            </template>
          </a-table-column>

          <a-table-column title="WMS 仓库数据权限" :width="200">
            <template #cell="{ record }">
              <span class="kami-tag" :class="scopeTagClass(record.dataScope)">
                {{ scopeLabel(record.dataScope) }}
              </span>
              <span
                v-if="record.dataScope === 'CUSTOM' && record.warehouseIds?.length"
                class="kami-meta kami-num"
                style="margin-left: 6px"
              >
                [仓库: {{ record.warehouseIds.join(', ') }}]
              </span>
            </template>
          </a-table-column>

          <a-table-column title="排序" :width="72">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.sort ?? 0 }}</span>
            </template>
          </a-table-column>

          <a-table-column title="状态" :width="84">
            <template #cell="{ record }">
              <span
                class="kami-tag"
                :class="toNum(record.status) === 1 ? 'kami-tag-success' : 'kami-tag-danger'"
              >
                {{ toNum(record.status) === 1 ? '启用' : '禁用' }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="260">
            <template #cell="{ record }">
              <a-space size="mini">
                <a-button
                  v-permission="['iam:role:assign-menus', 'iam:role:assign-apis']"
                  type="text"
                  size="mini"
                  @click="openPermDrawer(record)"
                >
                  配置权限
                </a-button>
                <a-button
                  v-permission="'iam:role:create'"
                  type="text"
                  size="mini"
                  @click="openCreateModal(record.id)"
                >
                  加子角色
                </a-button>
                <a-button
                  v-permission="'iam:role:update'"
                  type="text"
                  size="mini"
                  @click="openEditModal(record)"
                >
                  编辑
                </a-button>
                <a-popconfirm
                  v-permission="'iam:role:delete'"
                  content="确认删除该角色？（内置超管及存在子角色/绑定用户的角色将受后端保护禁止删除）"
                  @ok="handleDelete(record.id)"
                >
                  <a-button
                    type="text"
                    status="danger"
                    size="mini"
                    :disabled="record.code === 'super_admin'"
                  >
                    删除
                  </a-button>
                </a-popconfirm>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </div>

    <!-- 新增 / 编辑角色弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑角色' : '新增角色'"
      :ok-loading="submitting"
      width="560px"
      @before-ok="handleSubmitRole"
    >
      <a-form :model="roleForm" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item label="父角色">
              <a-select v-model="roleForm.parentId">
                <a-option value="0">顶级角色 (无父级)</a-option>
                <a-option
                  v-for="r in flatRoles"
                  :key="r.id"
                  :value="r.id"
                  :disabled="isEdit && r.id === editingId"
                >
                  {{ r.name }} ({{ r.code }})
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="排序值">
              <a-input-number v-model="roleForm.sort" :min="0" :max="9999" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item label="角色编码" required>
              <a-input
                v-model="roleForm.code"
                :disabled="isEdit"
                placeholder="如 warehouse_manager"
              />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="角色名称" required>
              <a-input v-model="roleForm.name" placeholder="如 仓库主管" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="14">
            <a-form-item label="默认首页路由">
              <a-input v-model="roleForm.defaultRouter" placeholder="/dashboard" />
            </a-form-item>
          </a-col>
          <a-col v-if="isEdit" :span="10">
            <a-form-item label="状态">
              <a-radio-group v-model="roleForm.status" :disabled="roleForm.code === 'super_admin'">
                <a-radio :value="1">启用</a-radio>
                <a-radio :value="0">禁用</a-radio>
              </a-radio-group>
            </a-form-item>
          </a-col>
        </a-row>

        <a-form-item label="WMS 仓库数据权限范围">
          <a-radio-group v-model="roleForm.dataScope">
            <a-radio value="ALL">ALL（全部仓库）</a-radio>
            <a-radio value="CUSTOM">CUSTOM（指定仓库）</a-radio>
            <a-radio value="SELF">SELF（仅本人单据）</a-radio>
          </a-radio-group>
        </a-form-item>

        <a-form-item
          v-if="roleForm.dataScope === 'CUSTOM'"
          label="授权仓库 ID（英文逗号分隔，如 1, 2, 101）"
        >
          <a-input v-model="warehouseIdsText" placeholder="例如：1, 2, 3" />
        </a-form-item>

        <a-form-item label="备注">
          <a-textarea v-model="roleForm.remark" :auto-size="{ minRows: 2, maxRows: 3 }" />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 对标 GVA 的角色权限配置抽屉（Tab 1: 菜单与按钮树 / Tab 2: 分组后端 API） -->
    <a-drawer
      v-model:visible="drawerVisible"
      :title="`权限配置 · ${activeRole?.name || ''} (${activeRole?.code || ''})`"
      width="640px"
      :footer="false"
    >
      <a-spin :loading="permLoading" style="width: 100%">
        <a-tabs v-model:active-key="permTab">
          <!-- Tab 1: 菜单与按钮权限 -->
          <a-tab-pane key="menus" title="菜单与按钮权限">
            <div class="drawer-toolbar">
              <a-space>
                <a-button size="small" type="secondary" @click="selectAllMenus">全选</a-button>
                <a-button size="small" type="secondary" @click="checkedMenuIds = []">清空</a-button>
                <span class="kami-meta kami-num">已选 {{ checkedMenuIds.length }} 项</span>
              </a-space>
              <a-button
                v-permission="'iam:role:assign-menus'"
                type="primary"
                size="small"
                :loading="savingPerms"
                @click="handleSaveRoleMenus"
              >
                保存菜单权限
              </a-button>
            </div>

            <div class="tree-box">
              <a-tree
                v-model:checked-keys="checkedMenuIds"
                :data="menuTreeData"
                checkable
                check-strictly
                default-expand-all
                block-node
                @check="handleMenuTreeCheck"
              >
                <template #extra="nodeData">
                  <span class="kami-tag kami-tag-neutral" style="margin-left: 8px">
                    {{ menuTypeLabel(nodeData.rawType) }}
                  </span>
                  <span v-if="nodeData.permsCode" class="kami-code" style="margin-left: 6px">
                    {{ nodeData.permsCode }}
                  </span>
                </template>
              </a-tree>
            </div>
          </a-tab-pane>

          <!-- Tab 2: 后端 API 权限（按模块分组） -->
          <a-tab-pane key="apis" title="后端 API 权限">
            <div class="drawer-toolbar">
              <a-input
                v-model="apiKeyword"
                placeholder="筛选分组 / 路径 / 描述"
                size="small"
                style="width: 230px"
                allow-clear
              />
              <a-space>
                <span class="kami-meta kami-num">已选 {{ checkedApiIds.length }} / {{ allApis.length }}</span>
                <a-button
                  v-permission="'iam:role:assign-apis'"
                  type="primary"
                  size="small"
                  :loading="savingPerms"
                  @click="handleSaveRoleApis"
                >
                  保存 API 权限
                </a-button>
              </a-space>
            </div>

            <div class="api-groups-list">
              <div v-for="group in groupedApis" :key="group.name" class="api-group-card">
                <div class="api-group-header">
                  <a-checkbox
                    :model-value="isGroupAllChecked(group.items)"
                    :indeterminate="isGroupIndeterminate(group.items)"
                    @change="(val) => toggleApiGroup(group.items, Boolean(val))"
                  >
                    <span class="kami-h3">{{ group.name }}</span>
                  </a-checkbox>
                  <span class="kami-meta kami-num">{{ group.items.length }} 个接口</span>
                </div>

                <div class="api-group-body">
                  <label v-for="api in group.items" :key="api.id" class="api-item-row">
                    <a-checkbox
                      :model-value="checkedApiIds.includes(api.id)"
                      @change="(val) => toggleSingleApi(api.id, Boolean(val))"
                    />
                    <span class="kami-tag" :class="methodTagClass(api.method)">
                      {{ api.method || 'POST' }}
                    </span>
                    <div class="api-item-info">
                      <div class="api-item-desc">{{ api.description || api.operation }}</div>
                      <div class="kami-meta">
                        <code class="kami-code">{{ api.path || api.operation }}</code>
                      </div>
                    </div>
                  </label>
                </div>
              </div>
            </div>
          </a-tab-pane>
        </a-tabs>
      </a-spin>
    </a-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import type { TreeNodeData } from '@arco-design/web-vue'
import {
  assignRoleApisApi,
  assignRoleMenusApi,
  createRoleApi,
  deleteRoleApi,
  getMenuTreeApi,
  getRoleApiIdsApi,
  getRoleMenuIdsApi,
  listApisApi,
  listRolesApi,
  updateRoleApi,
} from '@/api/system'
import type { ApiInfo, MenuInfo, RoleInfo } from '@/types/iam'
import { toNum } from '@/types/iam'

defineOptions({ name: 'SystemRole' })

interface MenuTreeNode extends TreeNodeData {
  key: string
  title: string
  rawType?: number
  permsCode?: string
  children?: MenuTreeNode[]
}

const loading = ref(false)
const submitting = ref(false)
const rows = ref<RoleInfo[]>([])
const flatRoles = ref<RoleInfo[]>([])

const query = reactive<{ keyword: string; status?: number }>({
  keyword: '',
  status: undefined,
})

const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref('')
const warehouseIdsText = ref('')
const roleForm = reactive({
  parentId: '0',
  code: '',
  name: '',
  defaultRouter: '/dashboard',
  dataScope: 'ALL',
  sort: 0,
  status: 1,
  remark: '',
})

// 权限配置抽屉状态
const drawerVisible = ref(false)
const permLoading = ref(false)
const savingPerms = ref(false)
const permTab = ref<'menus' | 'apis'>('menus')
const activeRole = ref<RoleInfo | null>(null)
const rawMenus = ref<MenuInfo[]>([])
const checkedMenuIds = ref<string[]>([])
const allApis = ref<ApiInfo[]>([])
const checkedApiIds = ref<string[]>([])
const apiKeyword = ref('')

// 记录每个菜单节点的父级链路，勾选子节点时自动补选父目录，确保前端路由树完整可见
const menuParentMap = new Map<string, string>()

function toTreeNodes(nodes: MenuInfo[]): MenuTreeNode[] {
  return nodes.map((m) => {
    if (m.parentId && m.parentId !== '0') {
      menuParentMap.set(m.id, String(m.parentId))
    }
    return {
      key: String(m.id),
      title: m.title,
      rawType: m.type,
      permsCode: m.permsCode,
      children: m.children?.length ? toTreeNodes(m.children) : undefined,
    }
  })
}

const menuTreeData = computed<MenuTreeNode[]>(() => {
  menuParentMap.clear()
  return toTreeNodes(rawMenus.value)
})

const groupedApis = computed(() => {
  const kw = apiKeyword.value.trim().toLowerCase()
  const map = new Map<string, ApiInfo[]>()
  for (const api of allApis.value) {
    if (kw) {
      const hay = `${api.group} ${api.path || ''} ${api.operation} ${api.description || ''}`.toLowerCase()
      if (!hay.includes(kw)) continue
    }
    const g = api.group || '其他'
    if (!map.has(g)) map.set(g, [])
    map.get(g)!.push(api)
  }
  return Array.from(map.entries()).map(([name, items]) => ({ name, items }))
})

function scopeLabel(scope?: string): string {
  if (scope === 'CUSTOM') return '指定仓库'
  if (scope === 'SELF') return '仅本人'
  return '全部仓库'
}

function scopeTagClass(scope?: string): string {
  if (scope === 'CUSTOM') return 'kami-tag-warning'
  if (scope === 'SELF') return 'kami-tag-neutral'
  return ''
}

function menuTypeLabel(t?: number): string {
  if (t === 1) return '目录'
  if (t === 3) return '按钮'
  return '页面'
}

function methodTagClass(method?: string): string {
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

function flattenRoles(nodes: RoleInfo[]): RoleInfo[] {
  const out: RoleInfo[] = []
  const walk = (list: RoleInfo[]) => {
    for (const r of list) {
      out.push(r)
      if (r.children?.length) walk(r.children)
    }
  }
  walk(nodes)
  return out
}

async function fetchList() {
  loading.value = true
  try {
    const res = await listRolesApi({
      keyword: query.keyword.trim() || undefined,
      status: query.status,
    })
    rows.value = res.items || []
    flatRoles.value = flattenRoles(rows.value)
  } finally {
    loading.value = false
  }
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  fetchList()
}

function openCreateModal(parentId: string) {
  isEdit.value = false
  editingId.value = ''
  warehouseIdsText.value = ''
  Object.assign(roleForm, {
    parentId: parentId || '0',
    code: '',
    name: '',
    defaultRouter: '/dashboard',
    dataScope: 'ALL',
    sort: 10,
    status: 1,
    remark: '',
  })
  formVisible.value = true
}

function openEditModal(r: RoleInfo) {
  isEdit.value = true
  editingId.value = r.id
  warehouseIdsText.value = (r.warehouseIds || []).join(', ')
  Object.assign(roleForm, {
    parentId: String(r.parentId || '0'),
    code: r.code,
    name: r.name,
    defaultRouter: r.defaultRouter || '/dashboard',
    dataScope: r.dataScope || 'ALL',
    sort: r.sort ?? 0,
    status: toNum(r.status, 1),
    remark: r.remark || '',
  })
  formVisible.value = true
}

function parseWarehouseIds(): string[] {
  if (roleForm.dataScope !== 'CUSTOM') return []
  return warehouseIdsText.value
    .split(/[,，\s]+/)
    .map((s) => s.trim())
    .filter((s) => /^\d+$/.test(s))
}

async function handleSubmitRole(): Promise<boolean> {
  if (!roleForm.name.trim() || (!isEdit.value && !roleForm.code.trim())) {
    Message.warning('请填写角色编码和名称')
    return false
  }
  submitting.value = true
  try {
    const warehouseIds = parseWarehouseIds()
    if (isEdit.value) {
      await updateRoleApi(editingId.value, {
        parentId: roleForm.parentId,
        name: roleForm.name.trim(),
        defaultRouter: roleForm.defaultRouter.trim() || '/dashboard',
        dataScope: roleForm.dataScope,
        warehouseIds,
        sort: roleForm.sort,
        status: roleForm.status,
        remark: roleForm.remark.trim(),
      })
      Message.success('角色已更新并清理相关用户缓存')
    } else {
      await createRoleApi({
        parentId: roleForm.parentId,
        code: roleForm.code.trim(),
        name: roleForm.name.trim(),
        defaultRouter: roleForm.defaultRouter.trim() || '/dashboard',
        dataScope: roleForm.dataScope,
        warehouseIds,
        sort: roleForm.sort,
        remark: roleForm.remark.trim(),
      })
      Message.success('角色已创建')
    }
    await fetchList()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: string) {
  await deleteRoleApi(id)
  Message.success('角色已删除')
  await fetchList()
}

async function openPermDrawer(role: RoleInfo) {
  activeRole.value = role
  permTab.value = 'menus'
  apiKeyword.value = ''
  drawerVisible.value = true
  permLoading.value = true
  try {
    const [menuTreeRes, roleMenusRes, apisRes, roleApisRes] = await Promise.all([
      getMenuTreeApi(),
      getRoleMenuIdsApi(role.id),
      listApisApi({ page: 1, page_size: 200 }),
      getRoleApiIdsApi(role.id),
    ])
    rawMenus.value = menuTreeRes.items || []
    checkedMenuIds.value = (roleMenusRes.ids || []).map(String)
    allApis.value = apisRes.items || []
    checkedApiIds.value = (roleApisRes.ids || []).map(String)
  } finally {
    permLoading.value = false
  }
}

function collectAllMenuIds(nodes: MenuInfo[]): string[] {
  const ids: string[] = []
  const walk = (list: MenuInfo[]) => {
    for (const m of list) {
      ids.push(String(m.id))
      if (m.children?.length) walk(m.children)
    }
  }
  walk(nodes)
  return ids
}

function selectAllMenus() {
  checkedMenuIds.value = collectAllMenuIds(rawMenus.value)
}

function handleMenuTreeCheck(
  checkedKeys: Array<string | number>,
  data: { checked?: boolean; node?: TreeNodeData },
) {
  const set = new Set(checkedKeys.map(String))
  // 勾选子节点时自动补选祖先目录，防止出现孤立子路由
  if (data.checked && data.node?.key) {
    let cur = menuParentMap.get(String(data.node.key))
    while (cur && cur !== '0') {
      set.add(cur)
      cur = menuParentMap.get(cur)
    }
  }
  checkedMenuIds.value = Array.from(set)
}

async function handleSaveRoleMenus() {
  if (!activeRole.value) return
  savingPerms.value = true
  try {
    await assignRoleMenusApi(activeRole.value.id, checkedMenuIds.value)
    Message.success('角色菜单与按钮权限已保存')
  } finally {
    savingPerms.value = false
  }
}

function isGroupAllChecked(items: ApiInfo[]): boolean {
  return items.length > 0 && items.every((a) => checkedApiIds.value.includes(a.id))
}

function isGroupIndeterminate(items: ApiInfo[]): boolean {
  const count = items.filter((a) => checkedApiIds.value.includes(a.id)).length
  return count > 0 && count < items.length
}

function toggleApiGroup(items: ApiInfo[], checked: boolean) {
  const set = new Set(checkedApiIds.value)
  for (const a of items) {
    if (checked) set.add(a.id)
    else set.delete(a.id)
  }
  checkedApiIds.value = Array.from(set)
}

function toggleSingleApi(id: string, checked: boolean) {
  const set = new Set(checkedApiIds.value)
  if (checked) set.add(id)
  else set.delete(id)
  checkedApiIds.value = Array.from(set)
}

async function handleSaveRoleApis() {
  if (!activeRole.value) return
  savingPerms.value = true
  try {
    await assignRoleApisApi(activeRole.value.id, checkedApiIds.value)
    Message.success('角色 API 权限已保存，Redis 鉴权缓存已立即刷新')
  } finally {
    savingPerms.value = false
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.drawer-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.tree-box {
  background-color: var(--kami-parchment);
  border: 1px solid var(--kami-border);
  border-radius: 6px;
  padding: 12px 14px;
  max-height: calc(100vh - 220px);
  overflow-y: auto;
}

.api-groups-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-height: calc(100vh - 220px);
  overflow-y: auto;
  padding-right: 4px;
}

.api-group-card {
  background-color: var(--kami-parchment);
  border: 1px solid var(--kami-border);
  border-radius: 6px;
  overflow: hidden;
}

.api-group-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid var(--kami-border);
  background-color: var(--kami-ivory);
}

.api-group-body {
  display: flex;
  flex-direction: column;
}

.api-item-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 9px 14px;
  border-bottom: 1px solid var(--kami-border-soft);
  cursor: pointer;
}

.api-item-row:last-child {
  border-bottom: none;
}

.api-item-row:hover {
  background-color: var(--kami-code-bg);
}

.api-item-info {
  flex: 1;
  min-width: 0;
}

.api-item-desc {
  font-size: 13px;
  color: var(--kami-ink);
  margin-bottom: 3px;
}
</style>
