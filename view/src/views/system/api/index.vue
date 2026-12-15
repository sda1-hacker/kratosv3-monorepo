<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">API 资源管理</h1>
        <p class="kami-subtext">维护后端受控接口资源，以 Kratos Operation 作为全局唯一动态 RBAC 鉴权键</p>
      </div>
      <div class="kami-page-actions">
        <a-button v-permission="'iam:api:create'" type="primary" @click="openCreate">
          <template #icon><icon-plus /></template>
          新增 API
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <div class="kami-filter-bar">
        <div class="kami-filter-inputs">
          <a-input
            v-model="query.group"
            placeholder="按分组精确筛选（如 用户管理）"
            style="width: 210px"
            allow-clear
            @press-enter="handleSearch"
          />
          <a-input
            v-model="query.keyword"
            placeholder="搜索 Operation / 路径 / 描述"
            style="width: 240px"
            allow-clear
            @press-enter="handleSearch"
          />
          <a-button type="primary" @click="handleSearch">查询</a-button>
          <a-button type="secondary" @click="handleReset">重置</a-button>
        </div>
        <span class="kami-meta kami-num">共 {{ pagination.total }} 条 API 资源</span>
      </div>

      <a-table
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        :scroll="{ x: 1020 }"
      >
        <template #columns>
          <a-table-column title="分组" data-index="group" :width="120">
            <template #cell="{ record }">
              <span class="kami-tag">{{ record.group }}</span>
            </template>
          </a-table-column>

          <a-table-column title="HTTP 接口" :width="260">
            <template #cell="{ record }">
              <span class="kami-tag" :class="methodTagClass(record.method)" style="margin-right: 6px">
                {{ record.method || 'POST' }}
              </span>
              <code class="kami-code">{{ record.path || '—' }}</code>
            </template>
          </a-table-column>

          <a-table-column title="Kratos Operation（鉴权键）" data-index="operation" :width="320">
            <template #cell="{ record }">
              <code class="kami-code clickable-code" @click="copyText(record.operation)">
                {{ record.operation }}
              </code>
            </template>
          </a-table-column>

          <a-table-column title="中文说明" data-index="description">
            <template #cell="{ record }">
              {{ record.description || '—' }}
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="130">
            <template #cell="{ record }">
              <a-space size="mini">
                <a-button
                  v-permission="'iam:api:update'"
                  type="text"
                  size="mini"
                  @click="openEdit(record)"
                >
                  编辑
                </a-button>
                <a-popconfirm
                  v-permission="'iam:api:delete'"
                  content="确认删除该 API？将同步清除关联角色的 Redis 权限缓存。"
                  @ok="handleDelete(record.id)"
                >
                  <a-button type="text" status="danger" size="mini">删除</a-button>
                </a-popconfirm>
              </a-space>
            </template>
          </a-table-column>
        </template>
      </a-table>

      <div class="pagination-wrap">
        <a-pagination
          v-model:current="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          show-total
          show-page-size
          @change="fetchList"
          @page-size-change="handlePageSizeChange"
        />
      </div>
    </div>

    <!-- 新增 / 编辑 API 弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑 API 资源' : '新增 API 资源'"
      :ok-loading="submitting"
      width="540px"
      @before-ok="handleSubmit"
    >
      <a-form :model="apiForm" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item label="业务分组" required>
              <a-input v-model="apiForm.group" placeholder="如 用户管理 / 库存管理" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="HTTP 方法" required>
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

        <a-form-item label="Kratos Operation（全局唯一鉴权标识）" required>
          <a-input
            v-model="apiForm.operation"
            :disabled="isEdit"
            placeholder="例如：/api.bff.v1.AuthService/ListUsers"
          />
        </a-form-item>

        <a-form-item label="HTTP 路由路径（展示用）">
          <a-input v-model="apiForm.path" placeholder="例如：/v1/system/users" />
        </a-form-item>

        <a-form-item label="接口中文说明">
          <a-input v-model="apiForm.description" placeholder="简明说明该接口职责" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { createApiApi, deleteApiApi, listApisApi, updateApiApi } from '@/api/system'
import type { ApiInfo } from '@/types/iam'
import { toNum } from '@/types/iam'

defineOptions({ name: 'SystemApi' })

const loading = ref(false)
const submitting = ref(false)
const rows = ref<ApiInfo[]>([])

const query = reactive({
  group: '',
  keyword: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref('')
const apiForm = reactive({
  group: '',
  operation: '',
  method: 'GET',
  path: '',
  description: '',
})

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

async function fetchList() {
  loading.value = true
  try {
    const res = await listApisApi({
      group: query.group.trim() || undefined,
      keyword: query.keyword.trim() || undefined,
      page: pagination.page,
      page_size: pagination.pageSize,
    })
    rows.value = res.items || []
    pagination.total = toNum(res.total, 0)
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  fetchList()
}

function handleReset() {
  query.group = ''
  query.keyword = ''
  handleSearch()
}

function handlePageSizeChange(size: number) {
  pagination.pageSize = size
  pagination.page = 1
  fetchList()
}

function openCreate() {
  isEdit.value = false
  editingId.value = ''
  Object.assign(apiForm, {
    group: '',
    operation: '',
    method: 'POST',
    path: '',
    description: '',
  })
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
  formVisible.value = true
}

async function handleSubmit(): Promise<boolean> {
  if (!apiForm.group.trim() || (!isEdit.value && !apiForm.operation.trim())) {
    Message.warning('请填写业务分组和 Operation')
    return false
  }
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
    await fetchList()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: string) {
  await deleteApiApi(id)
  Message.success('API 资源已删除')
  await fetchList()
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    Message.success('已复制 Operation')
  } catch {
    Message.info(text)
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.pagination-wrap {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.clickable-code {
  cursor: pointer;
}
</style>
