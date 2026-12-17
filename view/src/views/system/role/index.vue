<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">角色管理</h1>
      </div>
      <div class="kami-page-actions">
        <a-button type="secondary" @click="toggleExpandAllRoles">
          {{ allRolesExpanded ? '全部收起' : '全部展开' }}
        </a-button>
        <a-button v-permission="'iam:role:create'" type="primary" @click="openCreateModal(0)">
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
        v-model:expanded-keys="expandedRoleKeys"
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        :scroll="{ x: 1040 }"
      >
        <template #columns>
          <a-table-column title="角色名称" data-index="name" :width="176">
            <template #cell="{ record }">
              <span style="font-weight: 500">{{ record.name }}</span>
            </template>
          </a-table-column>

          <a-table-column title="角色编码" data-index="code" :width="148">
            <template #cell="{ record }">
              <span class="kami-code">{{ record.code }}</span>
            </template>
          </a-table-column>

          <a-table-column title="默认首页" data-index="defaultRouter" :width="132">
            <template #cell="{ record }">
              <span class="kami-meta">{{ record.defaultRouter || '/dashboard' }}</span>
            </template>
          </a-table-column>

          <a-table-column title="数据权限范围" :width="196">
            <template #cell="{ record }">
              <span class="kami-tag" :class="scopeTagClass(record.dataScope)">
                {{ scopeLabel(record.dataScope) }}
              </span>
              <span
                v-if="record.dataScope === 'CUSTOM' && record.scopeIds?.length"
                class="kami-meta"
                style="margin-left: 6px"
              >
                {{ formatDeptNames(record.scopeIds) }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="排序" :width="64">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.sort ?? 0 }}</span>
            </template>
          </a-table-column>

          <a-table-column title="状态" :width="80">
            <template #cell="{ record }">
              <span
                class="kami-tag"
                :class="toNum(record.status) === 1 ? 'kami-tag-success' : 'kami-tag-danger'"
              >
                {{ toNum(record.status) === 1 ? '启用' : '禁用' }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="256">
            <template #cell="{ record }">
              <a-space :size="2">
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
                  v-if="userStore.hasPermission('iam:role:delete')"
                  content="确认删除该角色？"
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
      <a-form ref="roleFormRef" :model="roleForm" :rules="roleFormRules" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item field="parentId" label="父角色">
              <a-select v-model="roleForm.parentId">
                <a-option :value="0">顶级角色 (无父级)</a-option>
                <a-option
                  v-for="r in flatRoles"
                  :key="r.id"
                  :value="r.id"
                  :disabled="isEdit && disabledParentRoleIds.has(r.id)"
                >
                  {{ r.name }} ({{ r.code }})
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="sort" label="排序值" extra="数值越小越靠前（0 - 9999）">
              <a-input-number v-model="roleForm.sort" :min="0" :max="9999" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item
              field="code"
              label="角色编码"
              :extra="isEdit ? '角色编码创建后不可修改' : '2-50 位字母、数字、下划线或短横线'"
            >
              <a-input
                v-model="roleForm.code"
                :disabled="isEdit"
                :max-length="50"
                placeholder="如 dept_manager / operator"
              />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="name" label="角色名称" extra="最多 50 个字符">
              <a-input v-model="roleForm.name" :max-length="50" placeholder="如 部门主管" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="14">
            <a-form-item field="defaultRouter" label="默认首页路由" extra="须以 / 开头，默认 /dashboard">
              <a-input v-model="roleForm.defaultRouter" :max-length="128" placeholder="/dashboard" />
            </a-form-item>
          </a-col>
          <a-col v-if="isEdit" :span="10">
            <a-form-item field="status" label="状态">
              <a-radio-group v-model="roleForm.status" :disabled="roleForm.code === 'super_admin'">
                <a-radio :value="1">启用</a-radio>
                <a-radio :value="0">禁用</a-radio>
              </a-radio-group>
            </a-form-item>
          </a-col>
        </a-row>

        <a-form-item
          field="dataScope"
          label="数据权限"
          :extra="roleForm.code === 'super_admin' ? '内置超级管理员固定为全部数据' : ''"
        >
          <a-radio-group v-model="roleForm.dataScope" :disabled="roleForm.code === 'super_admin'">
            <a-radio value="ALL">全部数据</a-radio>
            <a-radio value="DEPT_AND_CHILD">本部门及以下</a-radio>
            <a-radio value="DEPT">仅本部门</a-radio>
            <a-radio value="CUSTOM">自定义部门</a-radio>
            <a-radio value="SELF">仅本人</a-radio>
          </a-radio-group>
        </a-form-item>

        <a-form-item
          v-if="roleForm.dataScope === 'CUSTOM'"
          field="scopeIds"
          label="授权部门"
          extra="勾选允许该角色访问的部门（可多选）"
        >
          <a-tree-select
            v-model="roleForm.scopeIds"
            :data="deptSelectTree"
            multiple
            tree-checkable
            tree-check-strictly
            allow-clear
            allow-search
            placeholder="请选择授权部门"
          />
        </a-form-item>

        <a-form-item field="remark" label="备注">
          <a-textarea
            v-model="roleForm.remark"
            :max-length="255"
            show-word-limit
            :auto-size="{ minRows: 2, maxRows: 3 }"
            placeholder="选填，最多 255 字"
          />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 角色权限配置抽屉（Tab 1: 菜单与按钮树 / Tab 2: 分组后端 API） -->
    <a-drawer
      v-model:visible="drawerVisible"
      :title="`权限配置 · ${activeRole?.name || ''} (${activeRole?.code || ''})`"
      width="680px"
      :footer="false"
    >
      <a-spin :loading="permLoading" style="width: 100%">
        <div v-if="isSuperAdminRole" class="super-admin-banner">
          内置超级管理员默认拥有全站所有菜单、按钮与 API 权限，此处仅作只读展示，不可裁剪。
        </div>
        <a-tabs v-model:active-key="permTab">
          <!-- Tab 1: 菜单与按钮权限 -->
          <a-tab-pane key="menus" title="菜单与按钮权限">
            <div class="drawer-toolbar">
              <a-space size="mini" wrap>
                <a-button
                  v-if="!isSuperAdminRole"
                  size="small"
                  type="secondary"
                  @click="selectAllMenus"
                >
                  全选
                </a-button>
                <a-button
                  v-if="!isSuperAdminRole"
                  size="small"
                  type="secondary"
                  @click="checkedMenuIds = []"
                >
                  清空
                </a-button>
                <a-button size="small" type="secondary" @click="toggleExpandAllMenus">
                  {{ allMenusExpanded ? '全部收起' : '全部展开' }}
                </a-button>
                <span class="kami-meta kami-num">已选 {{ checkedMenuIds.length }} 项</span>
              </a-space>
              <a-button
                v-if="!isSuperAdminRole"
                v-permission="'iam:role:assign-menus'"
                type="primary"
                size="small"
                :loading="savingPerms"
                :disabled="menuPermLoadFailed"
                @click="handleSaveRoleMenus"
              >
                保存菜单权限
              </a-button>
            </div>

            <div class="tree-box">
              <a-tree
                v-model:checked-keys="checkedMenuIds"
                v-model:expanded-keys="expandedMenuKeys"
                :data="menuTreeData"
                checkable
                check-strictly
                block-node
                @check="handleMenuTreeCheck"
              >
                <template #extra="nodeData">
                  <div class="tree-node-extra">
                    <span class="kami-tag kami-tag-neutral">
                      {{ menuTypeLabel(nodeData.rawType) }}
                    </span>
                    <span v-if="nodeData.permsCode" class="kami-code tree-perms-code">
                      {{ nodeData.permsCode }}
                    </span>
                  </div>
                </template>
              </a-tree>
            </div>
          </a-tab-pane>

          <!-- Tab 2: 后端 API 权限（按模块分组） -->
          <a-tab-pane key="apis" title="后端 API 权限">
            <div class="drawer-toolbar">
              <a-space size="mini" wrap>
                <a-input
                  v-model="apiKeyword"
                  placeholder="筛选分组 / 路径 / 描述"
                  size="small"
                  style="width: 210px"
                  allow-clear
                />
                <a-button
                  v-if="!isSuperAdminRole"
                  size="small"
                  type="secondary"
                  @click="selectAllApis"
                >
                  全选
                </a-button>
                <a-button
                  v-if="!isSuperAdminRole"
                  size="small"
                  type="secondary"
                  @click="checkedApiIds = []"
                >
                  清空
                </a-button>
                <a-button size="small" type="secondary" @click="toggleExpandAllApiGroups">
                  {{ allApiGroupsExpanded ? '全部收起' : '全部展开' }}
                </a-button>
              </a-space>
              <a-space size="small">
                <span class="kami-meta kami-num">已选 {{ checkedApiIds.length }} / {{ allApis.length }}</span>
                <a-button
                  v-if="!isSuperAdminRole"
                  v-permission="'iam:role:assign-apis'"
                  type="primary"
                  size="small"
                  :loading="savingPerms"
                  :disabled="apiPermLoadFailed"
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
                    :disabled="isSuperAdminRole"
                    :model-value="isGroupAllChecked(group.items)"
                    :indeterminate="isGroupIndeterminate(group.items)"
                    @change="(val) => toggleApiGroup(group.items, Boolean(val))"
                  >
                    <span class="kami-h3">{{ group.name }}</span>
                  </a-checkbox>
                  <button
                    type="button"
                    class="group-toggle-btn"
                    @click="toggleGroupCollapsed(group.name)"
                  >
                    <span class="kami-meta kami-num">
                      {{ countGroupChecked(group.items) }} / {{ group.items.length }}
                    </span>
                    <icon-down
                      class="group-chevron"
                      :class="{ 'is-collapsed': collapsedApiGroups.has(group.name) }"
                    />
                  </button>
                </div>

                <div
                  v-show="Boolean(apiKeyword.trim()) || !collapsedApiGroups.has(group.name)"
                  class="api-group-body"
                >
                  <label v-for="api in group.items" :key="api.id" class="api-item-row">
                    <a-checkbox
                      class="api-item-check"
                      :disabled="isSuperAdminRole"
                      :model-value="checkedApiIds.includes(api.id)"
                      @change="(val) => toggleSingleApi(api.id, Boolean(val))"
                    />
                    <span class="kami-tag api-method-tag" :class="methodTagClass(api.method)">
                      {{ api.method || 'POST' }}
                    </span>
                    <div class="api-item-info">
                      <div class="api-item-desc">{{ api.description || api.operation }}</div>
                      <div class="api-item-path">
                        <code class="kami-code">{{ api.path || api.operation }}</code>
                      </div>
                    </div>
                  </label>
                </div>
              </div>
              <div v-if="groupedApis.length === 0" class="empty-api-tip">
                未找到匹配的 API 资源
              </div>
            </div>
          </a-tab-pane>
        </a-tabs>
      </a-spin>
    </a-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onActivated, onDeactivated, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import type { FieldRule, FormInstance, TreeNodeData } from '@arco-design/web-vue'
import {
  assignRoleApisApi,
  assignRoleMenusApi,
  createRoleApi,
  deleteRoleApi,
  getMenuTreeApi,
  getRoleApiIdsApi,
  getRoleMenuIdsApi,
  listAllApisApi,
  listDepartmentsApi,
  listRolesApi,
  updateRoleApi,
} from '@/api/system'
import { syncDynamicRoutes } from '@/router/dynamic'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import type { ApiInfo, DepartmentInfo, MenuInfo, RoleInfo } from '@/types/iam'
import { toNum } from '@/types/iam'
import { methodTagClass, normalizeOptionalNumber } from '@/utils/common'
import { collectExpandableIds, collectSubtreeIds, flattenTree, toDeptTreeSelect } from '@/utils/tree'

defineOptions({ name: 'SystemRole' })

const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()

interface MenuTreeNode extends TreeNodeData {
  key: number
  title: string
  rawType?: number
  permsCode?: string
  children?: MenuTreeNode[]
}

const loading = ref(false)
const submitting = ref(false)
const rows = ref<RoleInfo[]>([])
const fullRoleTree = ref<RoleInfo[]>([])
const flatRoles = ref<RoleInfo[]>([])
const deptTree = ref<DepartmentInfo[]>([])
const expandedRoleKeys = ref<number[]>([])

const deptNameMap = computed(() => {
  const map = new Map<number, string>()
  const walk = (list: DepartmentInfo[]) => {
    for (const d of list) {
      map.set(d.id, d.name)
      if (d.children?.length) walk(d.children)
    }
  }
  walk(deptTree.value)
  return map
})

const deptSelectTree = computed<TreeNodeData[]>(() => toDeptTreeSelect(deptTree.value, { withCode: true }))

function formatDeptNames(ids?: number[]): string {
  if (!ids?.length) return ''
  return ids.map((id) => deptNameMap.value.get(id) || `#${id}`).join('、')
}

const allRolesExpanded = computed(() => expandedRoleKeys.value.length > 0)

function toggleExpandAllRoles() {
  expandedRoleKeys.value = allRolesExpanded.value ? [] : collectExpandableIds(rows.value)
}

const query = reactive<{ keyword: string; status?: number }>({
  keyword: '',
  status: undefined,
})

const roleFormRef = ref<FormInstance>()
const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(0)
const roleForm = reactive({
  parentId: 0,
  code: '',
  name: '',
  defaultRouter: '/dashboard',
  dataScope: 'ALL',
  scopeIds: [] as number[],
  sort: 0,
  status: 1,
  remark: '',
})

const roleFormRules = computed<Record<string, FieldRule[]>>(() => ({
  code: isEdit.value
    ? []
    : [
        { required: true, message: '请输入角色编码' },
        {
          match: /^[a-zA-Z0-9_-]{2,50}$/,
          message: '需为 2-50 位字母、数字、下划线或短横线',
        },
      ],
  name: [
    { required: true, message: '请输入角色名称' },
    { maxLength: 50, message: '角色名称不能超过 50 个字符' },
  ],
  defaultRouter: [
    {
      validator: (val: string, cb: (msg?: string) => void) => {
        const v = (val || '').trim()
        if (v && !v.startsWith('/')) cb('默认首页路由必须以 / 开头')
        else cb()
      },
    },
  ],
  scopeIds:
    roleForm.dataScope === 'CUSTOM'
      ? [
          {
            validator: (val: number[], cb: (msg?: string) => void) => {
              if (!Array.isArray(val) || val.length === 0) {
                cb('请至少选择一个授权部门')
              } else {
                cb()
              }
            },
          },
        ]
      : [],
}))

// 权限配置抽屉状态
const drawerVisible = ref(false)
const permLoading = ref(false)
const menuPermLoadFailed = ref(false)
const apiPermLoadFailed = ref(false)
const savingPerms = ref(false)
const permTab = ref<'menus' | 'apis'>('menus')
const activeRole = ref<RoleInfo | null>(null)
const isSuperAdminRole = computed(() => activeRole.value?.code === 'super_admin')
const rawMenus = ref<MenuInfo[]>([])
const checkedMenuIds = ref<number[]>([])
const expandedMenuKeys = ref<number[]>([])
const allApis = ref<ApiInfo[]>([])
const checkedApiIds = ref<number[]>([])
const collapsedApiGroups = ref<Set<string>>(new Set())
const apiKeyword = ref('')

// 记录每个菜单节点的父级链路，勾选子节点时自动补选父目录，确保前端路由树完整可见
const menuParentMap = new Map<number, number>()

function toTreeNodes(nodes: MenuInfo[], readonly: boolean): MenuTreeNode[] {
  return nodes.map((m) => {
    if (m.parentId && m.parentId > 0) {
      menuParentMap.set(m.id, Number(m.parentId))
    }
    return {
      key: Number(m.id),
      title: m.title,
      disableCheckbox: readonly,
      rawType: m.type,
      permsCode: m.permsCode,
      children: m.children?.length ? toTreeNodes(m.children, readonly) : undefined,
    }
  })
}

const menuTreeData = computed<MenuTreeNode[]>(() => {
  menuParentMap.clear()
  return toTreeNodes(rawMenus.value, isSuperAdminRole.value)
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
  switch (scope) {
    case 'DEPT_AND_CHILD':
      return '本部门及以下'
    case 'DEPT':
      return '仅本部门'
    case 'CUSTOM':
      return '自定义部门'
    case 'SELF':
      return '仅本人'
    default:
      return '全部数据'
  }
}

function scopeTagClass(scope?: string): string {
  if (scope === 'CUSTOM') return 'kami-tag-warning'
  if (scope === 'DEPT' || scope === 'DEPT_AND_CHILD') return 'kami-tag-success'
  if (scope === 'SELF') return 'kami-tag-neutral'
  return ''
}

function menuTypeLabel(t?: number): string {
  if (t === 1) return '目录'
  if (t === 3) return '按钮'
  return '页面'
}

async function fetchFullRoleTree() {
  try {
    const res = await listRolesApi(undefined, true)
    fullRoleTree.value = res.items || []
    flatRoles.value = flattenTree(fullRoleTree.value)
  } catch {
    // 忽略后台全量树刷新异常
  }
}

async function fetchList() {
  loading.value = true
  try {
    const statusParam = normalizeOptionalNumber(query.status)
    const res = await listRolesApi({
      keyword: query.keyword.trim() || undefined,
      status: statusParam,
    })
    rows.value = res.items || []
    if (!query.keyword.trim() && statusParam === undefined) {
      fullRoleTree.value = rows.value
      flatRoles.value = flattenTree(rows.value)
    }
  } finally {
    loading.value = false
  }
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  fetchList()
}

function openCreateModal(parentId: number) {
  isEdit.value = false
  editingId.value = 0
  Object.assign(roleForm, {
    parentId: parentId || 0,
    code: '',
    name: '',
    defaultRouter: '/dashboard',
    dataScope: 'ALL',
    scopeIds: [],
    sort: 10,
    status: 1,
    remark: '',
  })
  roleFormRef.value?.clearValidate()
  formVisible.value = true
}

function openEditModal(r: RoleInfo) {
  isEdit.value = true
  editingId.value = r.id
  Object.assign(roleForm, {
    parentId: Number(r.parentId || 0),
    code: r.code,
    name: r.name,
    defaultRouter: r.defaultRouter || '/dashboard',
    dataScope: r.dataScope || 'ALL',
    scopeIds: (r.scopeIds || []).map(Number),
    sort: r.sort ?? 0,
    status: toNum(r.status, 0),
    remark: r.remark || '',
  })
  roleFormRef.value?.clearValidate()
  formVisible.value = true
}

async function handleSubmitRole(): Promise<boolean> {
  const errors = await roleFormRef.value?.validate()
  if (errors) return false
  submitting.value = true
  try {
    const scopeIds = roleForm.dataScope === 'CUSTOM' ? roleForm.scopeIds.map(Number) : []
    if (isEdit.value) {
      await updateRoleApi(editingId.value, {
        parentId: roleForm.parentId,
        name: roleForm.name.trim(),
        defaultRouter: roleForm.defaultRouter.trim() || '/dashboard',
        dataScope: roleForm.dataScope,
        scopeIds,
        sort: roleForm.sort,
        status: roleForm.status,
        remark: roleForm.remark.trim(),
      })
      Message.success('角色已更新')
    } else {
      await createRoleApi({
        parentId: roleForm.parentId,
        code: roleForm.code.trim(),
        name: roleForm.name.trim(),
        defaultRouter: roleForm.defaultRouter.trim() || '/dashboard',
        dataScope: roleForm.dataScope,
        scopeIds,
        sort: roleForm.sort,
        remark: roleForm.remark.trim(),
      })
      Message.success('角色已创建')
    }
    await fetchList()
    if (query.keyword.trim() || (query.status !== undefined && (query.status as unknown) !== '')) {
      await fetchFullRoleTree()
    }
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await deleteRoleApi(id)
    Message.success('角色已删除')
    await fetchList()
    if (query.keyword.trim() || (query.status !== undefined && (query.status as unknown) !== '')) {
      await fetchFullRoleTree()
    }
  } catch {
    // 错误已由全局请求拦截器提示
  }
}

let permDrawerSeq = 0

async function openPermDrawer(role: RoleInfo) {
  const seq = ++permDrawerSeq
  activeRole.value = role
  const canMenus = userStore.hasPermission('iam:role:assign-menus')
  const canApis = userStore.hasPermission('iam:role:assign-apis')
  permTab.value = canMenus ? 'menus' : 'apis'
  apiKeyword.value = ''
  // 切换角色前立即清空旧数据，避免请求失败或并发乱序时误把上一角色的权限保存到当前角色
  rawMenus.value = []
  allApis.value = []
  checkedMenuIds.value = []
  checkedApiIds.value = []
  expandedMenuKeys.value = []
  collapsedApiGroups.value = new Set()
  menuPermLoadFailed.value = false
  apiPermLoadFailed.value = false
  drawerVisible.value = true
  permLoading.value = true
  try {
    const [menuTreeRes, roleMenusRes, apisRes, roleApisRes] = await Promise.allSettled([
      canMenus ? getMenuTreeApi() : Promise.resolve({ items: [] as MenuInfo[] }),
      canMenus ? getRoleMenuIdsApi(role.id) : Promise.resolve({ ids: [] as number[] }),
      canApis ? listAllApisApi() : Promise.resolve({ items: [] as ApiInfo[] }),
      canApis ? getRoleApiIdsApi(role.id) : Promise.resolve({ ids: [] as number[] }),
    ])
    if (seq !== permDrawerSeq) return

    if (menuTreeRes.status === 'fulfilled') {
      rawMenus.value = menuTreeRes.value.items || []
    } else if (canMenus) {
      menuPermLoadFailed.value = true
    }
    if (apisRes.status === 'fulfilled') {
      allApis.value = apisRes.value.items || []
    } else if (canApis) {
      apiPermLoadFailed.value = true
    }
    // 内置 super_admin 拥有全站权限，抽屉内真实展示全选且只读
    if (role.code === 'super_admin') {
      checkedMenuIds.value = collectAllMenuIds(rawMenus.value)
      checkedApiIds.value = allApis.value.map((a) => a.id)
    } else {
      if (roleMenusRes.status === 'fulfilled') {
        checkedMenuIds.value = (roleMenusRes.value.ids || []).map(Number)
      } else if (canMenus) {
        menuPermLoadFailed.value = true
      }
      if (roleApisRes.status === 'fulfilled') {
        checkedApiIds.value = (roleApisRes.value.ids || []).map(Number)
      } else if (canApis) {
        apiPermLoadFailed.value = true
      }
    }
    // API 分组默认收起
    collapsedApiGroups.value = new Set(
      allApis.value.map((a) => a.group || '其他'),
    )
  } finally {
    if (seq === permDrawerSeq) {
      permLoading.value = false
    }
  }
}

function collectAllMenuIds(nodes: MenuInfo[]): number[] {
  const ids: number[] = []
  const walk = (list: MenuInfo[]) => {
    for (const m of list) {
      ids.push(Number(m.id))
      if (m.children?.length) walk(m.children)
    }
  }
  walk(nodes)
  return ids
}

function selectAllMenus() {
  checkedMenuIds.value = collectAllMenuIds(rawMenus.value)
}

const allMenusExpanded = computed(() => expandedMenuKeys.value.length > 0)

function toggleExpandAllMenus() {
  expandedMenuKeys.value = allMenusExpanded.value ? [] : collectExpandableIds(rawMenus.value)
}

function handleMenuTreeCheck(
  checkedKeys: Array<string | number>,
  data: { checked?: boolean; node?: TreeNodeData },
) {
  const set = new Set(checkedKeys.map(Number))
  // 勾选子节点时自动补选祖先目录，防止出现孤立子路由
  if (data.checked && data.node?.key !== undefined) {
    let cur = menuParentMap.get(Number(data.node.key))
    while (cur && cur > 0) {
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
    // 同步刷新当前登录用户的侧边栏菜单、动态路由与顶部 TagsView
    try {
      await userStore.fetchProfile()
      userStore.registeredRouteNames = syncDynamicRoutes(
        router,
        userStore.registeredRouteNames,
        userStore.menus,
        (validMeta) => appStore.syncTabsWithRoutes(validMeta),
        userStore.getFirstAccessiblePath(),
      )
    } catch {
      // 忽略刷新异常
    }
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

function toggleSingleApi(id: number, checked: boolean) {
  const set = new Set(checkedApiIds.value)
  if (checked) set.add(id)
  else set.delete(id)
  checkedApiIds.value = Array.from(set)
}

function selectAllApis() {
  checkedApiIds.value = allApis.value.map((a) => a.id)
}

function countGroupChecked(items: ApiInfo[]): number {
  return items.filter((a) => checkedApiIds.value.includes(a.id)).length
}

function toggleGroupCollapsed(groupName: string) {
  const next = new Set(collapsedApiGroups.value)
  if (next.has(groupName)) next.delete(groupName)
  else next.add(groupName)
  collapsedApiGroups.value = next
}

const allApiGroupsExpanded = computed(
  () =>
    groupedApis.value.length > 0 &&
    groupedApis.value.some((g) => !collapsedApiGroups.value.has(g.name)),
)

function toggleExpandAllApiGroups() {
  const next = new Set(collapsedApiGroups.value)
  if (allApiGroupsExpanded.value) {
    for (const g of groupedApis.value) next.add(g.name)
  } else {
    for (const g of groupedApis.value) next.delete(g.name)
  }
  collapsedApiGroups.value = next
}

async function handleSaveRoleApis() {
  if (!activeRole.value) return
  savingPerms.value = true
  try {
    await assignRoleApisApi(activeRole.value.id, checkedApiIds.value)
    Message.success('API 权限已保存')
  } finally {
    savingPerms.value = false
  }
}

const disabledParentRoleIds = computed(() =>
  isEdit.value
    ? collectSubtreeIds(fullRoleTree.value.length ? fullRoleTree.value : rows.value, editingId.value)
    : new Set<number>(),
)

async function fetchDeptOptions() {
  try {
    const res = await listDepartmentsApi(undefined, true)
    deptTree.value = res.items || []
  } catch {
    deptTree.value = []
  }
}

let shouldRefreshDeptOnActivate = false

onMounted(() => {
  fetchList()
  fetchDeptOptions()
})

// 仅在 KeepAlive 失活后重新切回页面时同步部门树，避免首屏重复请求
onDeactivated(() => {
  shouldRefreshDeptOnActivate = true
})

onActivated(() => {
  if (shouldRefreshDeptOnActivate) {
    shouldRefreshDeptOnActivate = false
    fetchDeptOptions()
  }
})
</script>

<style scoped>
.super-admin-banner {
  margin-bottom: 12px;
  padding: 10px 14px;
  border-radius: 6px;
  background-color: var(--kami-quiet-fill);
  border: 1px solid var(--kami-border);
  color: var(--kami-brand);
  font-size: 13px;
  line-height: 1.5;
}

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
  max-height: calc(100vh - 210px);
  overflow-y: auto;
}

.tree-box :deep(.arco-tree-node) {
  align-items: center;
  min-height: 36px;
  padding: 2px 6px;
  border-radius: 4px;
}

.tree-box :deep(.arco-tree-node-title) {
  flex: 1;
  min-width: 0;
  padding: 4px 6px;
}

.tree-node-extra {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: 8px;
  flex-shrink: 0;
}

.tree-perms-code {
  max-width: 190px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.api-groups-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: calc(100vh - 210px);
  overflow-y: auto;
  padding-right: 4px;
}

.api-group-card {
  flex-shrink: 0;
  background-color: var(--kami-parchment);
  border: 1px solid var(--kami-border);
  border-radius: 6px;
  overflow: hidden;
}

.api-group-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px;
  background-color: var(--kami-ivory);
}

.group-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: none;
  background: transparent;
  padding: 2px 6px;
  border-radius: 4px;
  cursor: pointer;
  color: var(--kami-stone);
}

.group-toggle-btn:hover {
  background-color: var(--kami-code-bg);
  color: var(--kami-ink);
}

.group-chevron {
  font-size: 12px;
  transition: transform 0.18s ease;
}

.group-chevron.is-collapsed {
  transform: rotate(-90deg);
}

.api-group-body {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--kami-border);
}

.api-item-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--kami-border-soft);
  cursor: pointer;
}

.api-item-row:last-child {
  border-bottom: none;
}

.api-item-row:hover {
  background-color: var(--kami-code-bg);
}

.api-item-check,
.api-method-tag {
  flex-shrink: 0;
}

.api-method-tag {
  min-width: 56px;
  justify-content: center;
}

.api-item-info {
  flex: 1;
  min-width: 0;
}

.api-item-desc {
  font-size: 13px;
  color: var(--kami-ink);
  line-height: 1.45;
  margin-bottom: 4px;
}

.api-item-path {
  line-height: 1.3;
}

.empty-api-tip {
  padding: 36px 0;
  text-align: center;
  color: var(--kami-stone);
  font-size: 13px;
}
</style>
