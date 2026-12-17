<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">API 资源管理</h1>
      </div>
      <div class="kami-page-actions">
        <a-button type="secondary" @click="toggleExpandAll">
          {{ allExpanded ? '全部收起' : '全部展开' }}
        </a-button>
        <a-button type="secondary" :loading="loading" @click="fetchList">刷新</a-button>
        <a-button v-permission="'iam:api:create'" type="primary" @click="openCreate('')">
          <template #icon><icon-plus /></template>
          新增 API
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <div class="kami-filter-bar">
        <div class="kami-filter-inputs">
          <a-select
            v-model="query.group"
            placeholder="全部分组"
            style="width: 180px"
            allow-clear
            allow-search
            @change="fetchList"
          >
            <a-option v-for="g in groupOptions" :key="g" :value="g">{{ g }}</a-option>
          </a-select>
          <a-input
            v-model="query.keyword"
            placeholder="搜索路径 / Operation / 说明"
            style="width: 240px"
            allow-clear
            @press-enter="fetchList"
          />
          <a-button type="primary" @click="fetchList">查询</a-button>
          <a-button type="secondary" @click="handleReset">重置</a-button>
        </div>
        <span class="kami-meta kami-num">
          共 {{ treeRows.length }} 个分组 · {{ totalApis }} 条接口
        </span>
      </div>

      <a-table
        v-model:expanded-keys="expandedKeys"
        :data="treeRows"
        :loading="loading"
        :pagination="false"
        row-key="rowKey"
        :scroll="{ x: 1060 }"
      >
        <template #columns>
          <a-table-column title="分组 / 接口说明" :width="240">
            <template #cell="{ record }">
              <a-space v-if="record.isGroup" size="small">
                <icon-folder style="color: var(--kami-brand)" />
                <span style="font-weight: 500">{{ record.group }}</span>
                <span class="kami-tag kami-tag-neutral kami-num">
                  {{ record.children?.length || 0 }}
                </span>
              </a-space>
              <span v-else>{{ record.description || '—' }}</span>
            </template>
          </a-table-column>

          <a-table-column title="HTTP 接口" :width="280">
            <template #cell="{ record }">
              <span v-if="!record.isGroup" class="kami-endpoint">
                <span class="kami-tag method-badge" :class="methodTagClass(record.method)">
                  {{ record.method || 'POST' }}
                </span>
                <code class="kami-code" :title="record.path">{{ record.path || '—' }}</code>
              </span>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="接口标识 (Operation)" :width="390">
            <template #cell="{ record }">
              <code
                v-if="!record.isGroup && record.operation"
                class="kami-code clickable-code"
                title="点击复制"
                @click="copyText(record.operation)"
              >
                {{ record.operation }}
              </code>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="150">
            <template #cell="{ record }">
              <template v-if="record.isGroup">
                <a-button
                  v-permission="'iam:api:create'"
                  type="text"
                  size="mini"
                  @click="openCreate(record.group)"
                >
                  新增接口
                </a-button>
              </template>
              <a-space v-else :size="2">
                <a-button
                  v-permission="'iam:api:update'"
                  type="text"
                  size="mini"
                  @click="openEdit(record.raw!)"
                >
                  编辑
                </a-button>
                <a-popconfirm
                  v-if="userStore.hasPermission('iam:api:delete')"
                  content="确认删除该 API 资源？"
                  @ok="handleDelete(record.raw!.id)"
                >
                  <a-button type="text" status="danger" size="mini">删除</a-button>
                </a-popconfirm>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>
    </div>

    <!-- 新增 / 编辑 API 弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑 API 资源' : '新增 API 资源'"
      :ok-loading="submitting"
      width="540px"
      @before-ok="handleSubmit"
    >
      <a-form ref="apiFormRef" :model="apiForm" :rules="apiFormRules" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="14">
            <a-form-item
              field="group"
              label="业务分组"
              extra="可选择已有分组，或直接输入新分组名称（最多 50 字）"
            >
              <a-select
                v-model="apiForm.group"
                allow-create
                allow-search
                placeholder="如 用户管理 / 角色管理"
              >
                <a-option v-for="g in groupOptions" :key="g" :value="g">{{ g }}</a-option>
              </a-select>
            </a-form-item>
          </a-col>
          <a-col :span="10">
            <a-form-item field="method" label="HTTP 方法">
              <a-select v-model="apiForm.method">
                <a-option value="GET">GET</a-option>
                <a-option value="POST">POST</a-option>
                <a-option value="PUT">PUT</a-option>
                <a-option value="PATCH">PATCH</a-option>
                <a-option value="DELETE">DELETE</a-option>
              </a-select>
            </a-form-item>
          </a-col>
        </a-row>

        <a-form-item
          field="operation"
          label="接口标识 (Operation)"
          :extra="isEdit ? '接口标识创建后不可修改' : '格式：/package.Service/Method，例如：/api.bff.v1.AuthService/ListUsers'"
        >
          <a-input
            v-model="apiForm.operation"
            :disabled="isEdit"
            :max-length="128"
            placeholder="例如：/api.bff.v1.AuthService/ListUsers"
          />
        </a-form-item>

        <a-form-item field="path" label="HTTP 路径" extra="须以 / 开头，例如：/v1/system/users">
          <a-input v-model="apiForm.path" :max-length="128" placeholder="例如：/v1/system/users" />
        </a-form-item>

        <a-form-item field="description" label="说明">
          <a-input
            v-model="apiForm.description"
            :max-length="128"
            show-word-limit
            placeholder="选填，简述接口用途"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import type { FieldRule, FormInstance } from '@arco-design/web-vue'
import { createApiApi, deleteApiApi, listAllApisApi, updateApiApi } from '@/api/system'
import { useUserStore } from '@/stores/user'
import type { ApiInfo } from '@/types/iam'
import { copyToClipboard, methodTagClass } from '@/utils/common'

defineOptions({ name: 'SystemApi' })

const userStore = useUserStore()

interface ApiTreeRow {
  rowKey: string
  isGroup: boolean
  group: string
  method?: string
  path?: string
  operation?: string
  description?: string
  raw?: ApiInfo
  children?: ApiTreeRow[]
}

const loading = ref(false)
const submitting = ref(false)
const allApis = ref<ApiInfo[]>([])
const allKnownGroups = ref<string[]>([])
const expandedKeys = ref<string[]>([])

const query = reactive<{ group?: string; keyword: string }>({
  group: undefined,
  keyword: '',
})

const apiFormRef = ref<FormInstance>()
const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(0)
const apiForm = reactive({
  group: '',
  operation: '',
  method: 'GET',
  path: '',
  description: '',
})

const apiFormRules = computed<Record<string, FieldRule[]>>(() => ({
  group: [
    { required: true, message: '请选择或输入业务分组' },
    { maxLength: 50, message: '分组名称不能超过 50 个字符' },
  ],
  method: [{ required: true, message: '请选择 HTTP 方法' }],
  operation: isEdit.value
    ? []
    : [
        { required: true, message: '请输入接口标识 (Operation)' },
        {
          match: /^\/[a-zA-Z0-9._-]+\/[a-zA-Z0-9_]+$/,
          message: '格式须为 /package.Service/Method，例如：/api.bff.v1.AuthService/ListUsers',
        },
      ],
  path: [
    { required: true, message: '请输入 HTTP 路径' },
    {
      validator: (val: string, cb: (msg?: string) => void) => {
        const v = (val || '').trim()
        if (v && !v.startsWith('/')) cb('HTTP 路径必须以 / 开头')
        else cb()
      },
    },
  ],
  description: [{ maxLength: 128, message: '说明不能超过 128 个字符' }],
}))

const groupOptions = computed(() => {
  const set = new Set<string>(allKnownGroups.value)
  for (const a of allApis.value) {
    if (a.group) set.add(a.group)
  }
  return Array.from(set)
})

const treeRows = computed<ApiTreeRow[]>(() => {
  const map = new Map<string, ApiInfo[]>()
  for (const api of allApis.value) {
    const g = api.group || '未分组'
    if (!map.has(g)) map.set(g, [])
    map.get(g)!.push(api)
  }
  return Array.from(map.entries()).map(([groupName, items]) => ({
    rowKey: `group::${groupName}`,
    isGroup: true,
    group: groupName,
    children: items.map((item) => ({
      rowKey: `api::${item.id}`,
      isGroup: false,
      group: groupName,
      method: item.method,
      path: item.path,
      operation: item.operation,
      description: item.description,
      raw: item,
    })),
  }))
})

const totalApis = computed(() => allApis.value.length)
const allExpanded = computed(() => treeRows.value.length > 0 && expandedKeys.value.length >= treeRows.value.length)

function toggleExpandAll() {
  if (allExpanded.value) {
    expandedKeys.value = []
  } else {
    expandedKeys.value = treeRows.value.map((r) => r.rowKey)
  }
}

async function fetchList() {
  loading.value = true
  try {
    const res = await listAllApisApi({
      group: query.group?.trim() || undefined,
      keyword: query.keyword.trim() || undefined,
    })
    allApis.value = res.items || []
    // 无筛选时同步刷新完整分组选项
    if (!query.group && !query.keyword.trim()) {
      const set = new Set<string>()
      for (const item of allApis.value) {
        if (item.group) set.add(item.group)
      }
      allKnownGroups.value = Array.from(set)
    }
    // 若用户正在按分组或关键词筛选则自动展开匹配分组，否则保持默认收起
    if (query.group || query.keyword.trim()) {
      expandedKeys.value = treeRows.value.map((r) => r.rowKey)
    } else {
      expandedKeys.value = []
    }
  } finally {
    loading.value = false
  }
}

function handleReset() {
  query.group = undefined
  query.keyword = ''
  fetchList()
}

function openCreate(defaultGroup: string) {
  isEdit.value = false
  editingId.value = 0
  Object.assign(apiForm, {
    group: defaultGroup || '',
    operation: '',
    method: 'POST',
    path: '',
    description: '',
  })
  apiFormRef.value?.clearValidate()
  formVisible.value = true
}

function openEdit(a: ApiInfo) {
  isEdit.value = true
  editingId.value = a.id
  Object.assign(apiForm, {
    group: a.group,
    operation: a.operation,
    method: a.method || 'POST',
    path: a.path || '',
    description: a.description || '',
  })
  apiFormRef.value?.clearValidate()
  formVisible.value = true
}

async function handleSubmit(): Promise<boolean> {
  const errors = await apiFormRef.value?.validate()
  if (errors) return false
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateApiApi(editingId.value, {
        group: apiForm.group.trim(),
        method: apiForm.method,
        path: apiForm.path.trim(),
        description: apiForm.description.trim(),
      })
      Message.success('API 资源已更新')
    } else {
      await createApiApi({
        group: apiForm.group.trim(),
        operation: apiForm.operation.trim(),
        method: apiForm.method,
        path: apiForm.path.trim(),
        description: apiForm.description.trim(),
      })
      Message.success('API 资源已新增')
    }
    const savedGroup = apiForm.group.trim()
    if (savedGroup && !allKnownGroups.value.includes(savedGroup)) {
      allKnownGroups.value = [...allKnownGroups.value, savedGroup]
    }
    await fetchList()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await deleteApiApi(id)
    Message.success('API 资源已删除')
    await fetchList()
  } catch {
    // 错误已由全局请求拦截器提示
  }
}

async function copyText(text: string) {
  await copyToClipboard(text, 'Operation')
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.method-badge {
  min-width: 56px;
  justify-content: center;
}

.clickable-code {
  cursor: pointer;
}
</style>
