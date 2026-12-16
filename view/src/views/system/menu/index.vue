<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">菜单管理</h1>
      </div>
      <div class="kami-page-actions">
        <a-button type="secondary" @click="toggleExpandAll">
          {{ allExpanded ? '全部收起' : '全部展开' }}
        </a-button>
        <a-button type="secondary" :loading="loading" @click="fetchTree">刷新</a-button>
        <a-button v-permission="'iam:menu:create'" type="primary" @click="openCreate(0, 1)">
          <template #icon><icon-plus /></template>
          新增顶级菜单
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <a-table
        v-model:expanded-keys="expandedKeys"
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        :scroll="{ x: 1060 }"
      >
        <template #columns>
          <a-table-column title="菜单 / 按钮标题" data-index="title" :width="196">
            <template #cell="{ record }">
              <a-space size="small">
                <component
                  :is="resolveMenuIcon(record.icon)"
                  v-if="record.type !== 3"
                  style="color: var(--kami-brand)"
                />
                <span style="font-weight: 500">{{ record.title }}</span>
              </a-space>
            </template>
          </a-table-column>

          <a-table-column title="类型" :width="74">
            <template #cell="{ record }">
              <span class="kami-tag" :class="typeTagClass(record.type)">
                {{ typeLabel(record.type) }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="路由路径 / 组件" :width="232">
            <template #cell="{ record }">
              <template v-if="record.type !== 3">
                <div><code class="kami-code">{{ record.path || '—' }}</code></div>
                <div class="kami-meta" style="margin-top: 2px">{{ record.component || '' }}</div>
              </template>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="按钮权限码" :width="214">
            <template #cell="{ record }">
              <code v-if="record.permsCode" class="kami-code" style="white-space: nowrap">{{ record.permsCode }}</code>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="排序" :width="60">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.sort ?? 0 }}</span>
            </template>
          </a-table-column>

          <a-table-column title="状态" :width="84">
            <template #cell="{ record }">
              <a-space size="mini">
                <span
                  class="kami-tag"
                  :class="toNum(record.status) === 1 ? 'kami-tag-success' : 'kami-tag-danger'"
                >
                  {{ toNum(record.status) === 1 ? '启用' : '禁用' }}
                </span>
                <span v-if="record.hidden" class="kami-tag kami-tag-neutral">隐藏</span>
              </a-space>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="200">
            <template #cell="{ record }">
              <a-space :size="2">
                <a-button
                  v-if="record.type !== 3"
                  v-permission="'iam:menu:create'"
                  type="text"
                  size="mini"
                  @click="openCreate(record.id, record.type === 1 ? 2 : 3)"
                >
                  加子节点
                </a-button>
                <a-button
                  v-permission="'iam:menu:update'"
                  type="text"
                  size="mini"
                  @click="openEdit(record)"
                >
                  编辑
                </a-button>
                <a-popconfirm
                  v-permission="'iam:menu:delete'"
                  content="确认删除该节点？"
                  @ok="handleDelete(record)"
                >
                  <a-button type="text" status="danger" size="mini">删除</a-button>
                </a-popconfirm>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </div>

    <!-- 新增 / 编辑菜单弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑菜单 / 按钮' : '新增菜单 / 按钮'"
      :ok-loading="submitting"
      width="600px"
      @before-ok="handleSubmit"
    >
      <a-form ref="menuFormRef" :model="menuForm" :rules="menuFormRules" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item field="type" label="节点类型">
              <a-radio-group v-model="menuForm.type">
                <a-radio :value="1">目录</a-radio>
                <a-radio :value="2">菜单页面</a-radio>
                <a-radio :value="3">按钮</a-radio>
              </a-radio-group>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="parentId" label="父级菜单">
              <a-select v-model="menuForm.parentId">
                <a-option :value="0">顶级目录 / 页面</a-option>
                <a-option
                  v-for="m in parentOptions"
                  :key="m.id"
                  :value="m.id"
                  :disabled="isEdit && disabledParentMenuIds.has(m.id)"
                >
                  {{ m.title }} ({{ typeLabel(m.type) }})
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item field="title" label="显示标题" extra="最多 50 个字符">
              <a-input v-model="menuForm.title" :max-length="50" placeholder="如 用户管理 / 新增用户" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="sort" label="同级排序（升序）" extra="0 - 9999，越小越靠前">
              <a-input-number v-model="menuForm.sort" :min="0" :max="9999" />
            </a-form-item>
          </a-col>
        </a-row>

        <template v-if="menuForm.type !== 3">
          <a-row :gutter="12">
            <a-col :span="12">
              <a-form-item
                field="name"
                label="路由名称 (Vue Name)"
                extra="建议大驼峰，如 SystemUser"
              >
                <a-input v-model="menuForm.name" :max-length="64" placeholder="如 SystemUser" />
              </a-form-item>
            </a-col>
            <a-col :span="12">
              <a-form-item field="icon" label="图标">
                <a-select v-model="menuForm.icon" allow-clear placeholder="选择菜单图标">
                  <a-option v-for="iconName in AVAILABLE_ICONS" :key="iconName" :value="iconName">
                    <a-space size="small">
                      <component :is="resolveMenuIcon(iconName)" />
                      <span>{{ iconName }}</span>
                    </a-space>
                  </a-option>
                </a-select>
              </a-form-item>
            </a-col>
          </a-row>

          <a-row :gutter="12">
            <a-col :span="12">
              <a-form-item field="path" label="路由路径 (Path)" extra="须以 / 开头">
                <a-input v-model="menuForm.path" :max-length="128" placeholder="如 /system/user" />
              </a-form-item>
            </a-col>
            <a-col :span="12">
              <a-form-item
                field="component"
                label="前端组件路径 (Component)"
                :extra="menuForm.type === 1 ? '目录默认填 Layout' : '相对 src 目录路径'"
              >
                <a-input
                  v-model="menuForm.component"
                  :max-length="128"
                  :placeholder="menuForm.type === 1 ? 'Layout' : 'views/system/user/index.vue'"
                />
              </a-form-item>
            </a-col>
          </a-row>

          <a-form-item
            v-if="menuForm.type === 1"
            field="redirect"
            label="目录默认重定向 (Redirect)"
            extra="选填，须以 / 开头"
          >
            <a-input v-model="menuForm.redirect" :max-length="128" placeholder="如 /system/user" />
          </a-form-item>
        </template>

        <a-form-item
          v-if="menuForm.type === 3"
          field="permsCode"
          label="按钮权限码 (PermsCode)"
          extra="格式建议 模块:资源:动作，例如 iam:user:create"
        >
          <a-input v-model="menuForm.permsCode" :max-length="64" placeholder="如 iam:user:create" />
        </a-form-item>

        <a-row :gutter="12">
          <a-col :span="8">
            <a-form-item label="状态">
              <a-radio-group v-model="menuForm.status">
                <a-radio :value="1">启用</a-radio>
                <a-radio :value="0">禁用</a-radio>
              </a-radio-group>
            </a-form-item>
          </a-col>
          <a-col v-if="menuForm.type !== 3" :span="8">
            <a-form-item label="隐藏侧边栏">
              <a-switch v-model="menuForm.hidden" checked-color="#1B365D" />
            </a-form-item>
          </a-col>
          <a-col v-if="menuForm.type === 2" :span="8">
            <a-form-item label="页面缓存 KeepAlive">
              <a-switch v-model="menuForm.keepAlive" checked-color="#1B365D" />
            </a-form-item>
          </a-col>
        </a-row>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import type { FieldRule, FormInstance } from '@arco-design/web-vue'
import { createMenuApi, deleteMenuApi, getMenuTreeApi, updateMenuApi } from '@/api/system'
import { clearDynamicRoutes, mountDynamicRoutes } from '@/router/dynamic'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import type { MenuInfo } from '@/types/iam'
import { toNum } from '@/types/iam'
import { AVAILABLE_ICONS, resolveMenuIcon } from '@/utils/icon'

defineOptions({ name: 'SystemMenu' })

const router = useRouter()
const appStore = useAppStore()
const userStore = useUserStore()
const loading = ref(false)
const submitting = ref(false)
const rows = ref<MenuInfo[]>([])
const expandedKeys = ref<number[]>([])

const menuFormRef = ref<FormInstance>()
const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(0)

const menuForm = reactive({
  parentId: 0,
  type: 2,
  name: '',
  path: '',
  component: '',
  redirect: '',
  title: '',
  icon: '',
  permsCode: '',
  sort: 10,
  hidden: false,
  keepAlive: true,
  status: 1,
})

const menuFormRules = computed<Record<string, FieldRule[]>>(() => ({
  type: [{ required: true, message: '请选择节点类型' }],
  title: [
    { required: true, message: '请输入显示标题' },
    { maxLength: 50, message: '标题不能超过 50 个字符' },
  ],
  name:
    menuForm.type !== 3
      ? [
          {
            validator: (val: string, cb: (msg?: string) => void) => {
              const v = (val || '').trim()
              if (v && !/^[a-zA-Z][a-zA-Z0-9_]*$/.test(v)) {
                cb('路由名称须以字母开头，仅含字母、数字或下划线')
              } else {
                cb()
              }
            },
          },
        ]
      : [],
  path:
    menuForm.type !== 3
      ? [
          { required: true, message: '请输入路由路径' },
          {
            validator: (val: string, cb: (msg?: string) => void) => {
              const v = (val || '').trim()
              if (v && !v.startsWith('/')) cb('路由路径必须以 / 开头')
              else cb()
            },
          },
        ]
      : [],
  component:
    menuForm.type === 2
      ? [{ required: true, message: '请输入前端组件路径，如 views/system/user/index.vue' }]
      : [],
  redirect:
    menuForm.type === 1
      ? [
          {
            validator: (val: string, cb: (msg?: string) => void) => {
              const v = (val || '').trim()
              if (v && !v.startsWith('/')) cb('重定向路径必须以 / 开头')
              else cb()
            },
          },
        ]
      : [],
  permsCode:
    menuForm.type === 3
      ? [
          { required: true, message: '请输入按钮权限码' },
          {
            match: /^[a-zA-Z0-9_:-]{2,64}$/,
            message: '需为 2-64 位字母、数字、冒号、下划线或短横线',
          },
        ]
      : [],
}))

function collectExpandableIds(nodes: MenuInfo[]): number[] {
  const ids: number[] = []
  const walk = (list: MenuInfo[]) => {
    for (const m of list) {
      if (m.children?.length) {
        ids.push(Number(m.id))
        walk(m.children)
      }
    }
  }
  walk(nodes)
  return ids
}

const allExpanded = computed(() => expandedKeys.value.length > 0)

function toggleExpandAll() {
  expandedKeys.value = allExpanded.value ? [] : collectExpandableIds(rows.value)
}

const parentOptions = computed(() => {
  const out: MenuInfo[] = []
  const walk = (list: MenuInfo[]) => {
    for (const m of list) {
      if (m.type !== 3) out.push(m)
      if (m.children?.length) walk(m.children)
    }
  }
  walk(rows.value)
  return out
})

const disabledParentMenuIds = computed(() => {
  const blocked = new Set<number>()
  if (!isEdit.value || editingId.value <= 0) return blocked
  const collectSubtree = (list: MenuInfo[], mark: boolean) => {
    for (const m of list) {
      const hit = mark || m.id === editingId.value
      if (hit) blocked.add(m.id)
      if (m.children?.length) collectSubtree(m.children, hit)
    }
  }
  collectSubtree(rows.value, false)
  return blocked
})

function typeLabel(t?: number): string {
  if (t === 1) return '目录'
  if (t === 3) return '按钮'
  return '页面'
}

function typeTagClass(t?: number): string {
  if (t === 1) return ''
  if (t === 3) return 'kami-tag-neutral'
  return 'kami-tag-success'
}

async function fetchTree() {
  loading.value = true
  try {
    const res = await getMenuTreeApi()
    rows.value = res.items || []
  } finally {
    loading.value = false
  }
}

/** 菜单变更后实时同步左侧导航栏与动态路由 */
async function syncSidebarMenus() {
  try {
    await userStore.fetchProfile()
    clearDynamicRoutes(router, userStore.registeredRouteNames)
    userStore.registeredRouteNames = mountDynamicRoutes(router, userStore.menus)
  } catch {
    // 忽略同步异常，避免干扰主流程提示
  }
}

function openCreate(parentId: number, defaultType: number) {
  isEdit.value = false
  editingId.value = 0
  Object.assign(menuForm, {
    parentId,
    type: defaultType,
    name: '',
    path: '',
    component: defaultType === 1 ? 'Layout' : '',
    redirect: '',
    title: '',
    icon: '',
    permsCode: '',
    sort: 10,
    hidden: false,
    keepAlive: true,
    status: 1,
  })
  menuFormRef.value?.clearValidate()
  formVisible.value = true
}

function openEdit(m: MenuInfo) {
  isEdit.value = true
  editingId.value = m.id
  Object.assign(menuForm, {
    parentId: Number(m.parentId || 0),
    type: toNum(m.type, 2),
    name: m.name || '',
    path: m.path || '',
    component: m.component || '',
    redirect: m.redirect || '',
    title: m.title,
    icon: m.icon || '',
    permsCode: m.permsCode || '',
    sort: m.sort ?? 0,
    hidden: Boolean(m.hidden),
    keepAlive: Boolean(m.keepAlive),
    status: toNum(m.status, 1),
  })
  menuFormRef.value?.clearValidate()
  formVisible.value = true
}

async function handleSubmit(): Promise<boolean> {
  const errors = await menuFormRef.value?.validate()
  if (errors) return false
  submitting.value = true
  try {
    const payload = {
      parentId: menuForm.parentId,
      type: menuForm.type,
      name: menuForm.name.trim(),
      path: menuForm.path.trim(),
      component: menuForm.component.trim(),
      redirect: menuForm.redirect.trim(),
      title: menuForm.title.trim(),
      icon: menuForm.icon,
      permsCode: menuForm.permsCode.trim(),
      sort: menuForm.sort,
      hidden: menuForm.hidden,
      keepAlive: menuForm.keepAlive,
      status: menuForm.status,
    }
    if (isEdit.value) {
      await updateMenuApi(editingId.value, payload)
      Message.success('菜单已更新')
    } else {
      await createMenuApi(payload)
      Message.success('菜单已创建')
    }
    await fetchTree()
    await syncSidebarMenus()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(m: MenuInfo) {
  await deleteMenuApi(m.id)
  Message.success('节点已删除')
  // 清理已删除页面在顶部 TagsView 残留的标签页，避免点入 404
  if (m.path) {
    appStore.removeTab(m.path)
  }
  await fetchTree()
  await syncSidebarMenus()
}

watch(
  () => menuForm.type,
  (nextType) => {
    if (!formVisible.value) return
    if (nextType === 1 && !menuForm.component) {
      menuForm.component = 'Layout'
    } else if (nextType === 2 && menuForm.component === 'Layout') {
      menuForm.component = ''
    }
    menuFormRef.value?.clearValidate()
  },
)

onMounted(() => {
  fetchTree()
})
</script>
