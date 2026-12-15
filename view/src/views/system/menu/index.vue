<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">动态菜单管理</h1>
        <p class="kami-subtext">统一维护前端导航目录、Vue 路由页面与按钮级权限点（perms_code）</p>
      </div>
      <div class="kami-page-actions">
        <a-button type="secondary" :loading="loading" @click="fetchTree">刷新</a-button>
        <a-button v-permission="'iam:menu:create'" type="primary" @click="openCreate('0', 1)">
          <template #icon><icon-plus /></template>
          新增顶级菜单
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <a-table
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        default-expand-all-rows
        :scroll="{ x: 1080 }"
      >
        <template #columns>
          <a-table-column title="菜单 / 按钮标题" data-index="title" :width="210">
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

          <a-table-column title="类型" :width="84">
            <template #cell="{ record }">
              <span class="kami-tag" :class="typeTagClass(record.type)">
                {{ typeLabel(record.type) }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="路由路径 / 组件" :width="280">
            <template #cell="{ record }">
              <template v-if="record.type !== 3">
                <div><code class="kami-code">{{ record.path || '—' }}</code></div>
                <div class="kami-meta" style="margin-top: 2px">{{ record.component || '' }}</div>
              </template>
              <span v-else class="kami-meta">按钮节点无路由</span>
            </template>
          </a-table-column>

          <a-table-column title="按钮权限码" :width="190">
            <template #cell="{ record }">
              <code v-if="record.permsCode" class="kami-code">{{ record.permsCode }}</code>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="排序" :width="68">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.sort ?? 0 }}</span>
            </template>
          </a-table-column>

          <a-table-column title="状态 / 缓存" :width="125">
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

          <a-table-column title="操作" fixed="right" :width="205">
            <template #cell="{ record }">
              <a-space size="mini">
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
                  content="确认删除该节点？（存在子菜单或按钮时将受后端保护禁止删除）"
                  @ok="handleDelete(record.id)"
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
      <a-form :model="menuForm" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item label="节点类型" required>
              <a-radio-group v-model="menuForm.type">
                <a-radio :value="1">目录</a-radio>
                <a-radio :value="2">菜单页面</a-radio>
                <a-radio :value="3">按钮</a-radio>
              </a-radio-group>
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="父级菜单">
              <a-select v-model="menuForm.parentId">
                <a-option value="0">顶级目录 / 页面</a-option>
                <a-option
                  v-for="m in parentOptions"
                  :key="m.id"
                  :value="m.id"
                  :disabled="isEdit && m.id === editingId"
                >
                  {{ m.title }} ({{ typeLabel(m.type) }})
                </a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item label="显示标题" required>
              <a-input v-model="menuForm.title" placeholder="如 用户管理 / 新增用户" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="同级排序（升序）">
              <a-input-number v-model="menuForm.sort" :min="0" :max="9999" />
            </a-form-item>
          </a-col>
        </a-row>

        <template v-if="menuForm.type !== 3">
          <a-row :gutter="12">
            <a-col :span="12">
              <a-form-item label="路由名称 (Vue Name)">
                <a-input v-model="menuForm.name" placeholder="如 SystemUser（用于 keep-alive）" />
              </a-form-item>
            </a-col>
            <a-col :span="12">
              <a-form-item label="图标">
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
              <a-form-item label="路由路径 (Path)">
                <a-input v-model="menuForm.path" placeholder="如 /system/user" />
              </a-form-item>
            </a-col>
            <a-col :span="12">
              <a-form-item label="前端组件路径 (Component)">
                <a-input
                  v-model="menuForm.component"
                  :placeholder="menuForm.type === 1 ? 'Layout' : 'views/system/user/index.vue'"
                />
              </a-form-item>
            </a-col>
          </a-row>

          <a-form-item v-if="menuForm.type === 1" label="目录默认重定向 (Redirect)">
            <a-input v-model="menuForm.redirect" placeholder="如 /system/user" />
          </a-form-item>
        </template>

        <a-form-item v-if="menuForm.type === 3" label="按钮权限码 (PermsCode)">
          <a-input v-model="menuForm.permsCode" placeholder="如 iam:user:create" />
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
import { computed, onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { createMenuApi, deleteMenuApi, getMenuTreeApi, updateMenuApi } from '@/api/system'
import type { MenuInfo } from '@/types/iam'
import { toNum } from '@/types/iam'
import { AVAILABLE_ICONS, resolveMenuIcon } from '@/utils/icon'

defineOptions({ name: 'SystemMenu' })

const loading = ref(false)
const submitting = ref(false)
const rows = ref<MenuInfo[]>([])

const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref('')

const menuForm = reactive({
  parentId: '0',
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

function openCreate(parentId: string, defaultType: number) {
  isEdit.value = false
  editingId.value = ''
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
  formVisible.value = true
}

function openEdit(m: MenuInfo) {
  isEdit.value = true
  editingId.value = m.id
  Object.assign(menuForm, {
    parentId: String(m.parentId || '0'),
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
  formVisible.value = true
}

async function handleSubmit(): Promise<boolean> {
  if (!menuForm.title.trim()) {
    Message.warning('请填写菜单或按钮标题')
    return false
  }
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
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: string) {
  await deleteMenuApi(id)
  Message.success('节点已删除')
  await fetchTree()
}

onMounted(() => {
  fetchTree()
})
</script>
