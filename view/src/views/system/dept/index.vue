<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">部门管理</h1>
      </div>
      <div class="kami-page-actions">
        <a-button type="secondary" @click="toggleExpandAll">
          {{ allExpanded ? '全部收起' : '全部展开' }}
        </a-button>
        <a-button type="secondary" :loading="loading" @click="fetchList">刷新</a-button>
        <a-button v-permission="'iam:dept:create'" type="primary" @click="openCreate(0)">
          <template #icon><icon-plus /></template>
          新增部门
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <div class="kami-filter-bar">
        <div class="kami-filter-inputs">
          <a-input
            v-model="query.keyword"
            placeholder="搜索部门名称或编码"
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
        v-model:expanded-keys="expandedKeys"
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        :scroll="{ x: 1040 }"
      >
        <template #columns>
          <a-table-column title="部门名称" data-index="name" :width="220">
            <template #cell="{ record }">
              <span style="font-weight: 500">{{ record.name }}</span>
            </template>
          </a-table-column>

          <a-table-column title="部门编码" data-index="code" :width="120">
            <template #cell="{ record }">
              <span v-if="record.code" class="kami-code">{{ record.code }}</span>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="负责人" data-index="leader" :width="110">
            <template #cell="{ record }">
              {{ record.leader || '—' }}
            </template>
          </a-table-column>

          <a-table-column title="联系电话" data-index="phone" :width="130">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.phone || '—' }}</span>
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

          <a-table-column title="备注" data-index="remark" :width="130">
            <template #cell="{ record }">
              <span class="kami-meta">{{ record.remark || '—' }}</span>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="186">
            <template #cell="{ record }">
              <a-space :size="2">
                <a-button
                  v-permission="'iam:dept:create'"
                  type="text"
                  size="mini"
                  @click="openCreate(record.id)"
                >
                  加子部门
                </a-button>
                <a-button
                  v-permission="'iam:dept:update'"
                  type="text"
                  size="mini"
                  @click="openEdit(record)"
                >
                  编辑
                </a-button>
                <a-popconfirm
                  v-permission="'iam:dept:delete'"
                  content="确认删除该部门？"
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

    <!-- 新增 / 编辑部门弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑部门' : '新增部门'"
      :ok-loading="submitting"
      width="560px"
      @before-ok="handleSubmit"
    >
      <a-form ref="deptFormRef" :model="deptForm" :rules="deptFormRules" layout="vertical">
        <a-row :gutter="12">
          <a-col :span="14">
            <a-form-item field="parentId" label="上级部门">
              <a-tree-select
                v-model="deptForm.parentId"
                :data="parentTreeOptions"
                placeholder="请选择上级部门"
                allow-search
              />
            </a-form-item>
          </a-col>
          <a-col :span="10">
            <a-form-item field="sort" label="排序值" extra="0 - 9999，越小越靠前">
              <a-input-number v-model="deptForm.sort" :min="0" :max="9999" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item field="name" label="部门名称" extra="最多 64 个字符">
              <a-input v-model="deptForm.name" :max-length="64" placeholder="如 研发中心 / 华东大区" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="code" label="部门编码" extra="选填，字母/数字/下划线或短横线">
              <a-input v-model="deptForm.code" :max-length="64" placeholder="如 RD / EAST" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item field="leader" label="负责人">
              <a-input v-model="deptForm.leader" :max-length="64" placeholder="选填" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="phone" label="联系电话">
              <a-input v-model="deptForm.phone" :max-length="32" placeholder="选填" />
            </a-form-item>
          </a-col>
        </a-row>

        <a-row :gutter="12">
          <a-col :span="14">
            <a-form-item field="email" label="联系邮箱">
              <a-input v-model="deptForm.email" :max-length="128" placeholder="选填" />
            </a-form-item>
          </a-col>
          <a-col :span="10">
            <a-form-item field="status" label="状态">
              <a-radio-group v-model="deptForm.status">
                <a-radio :value="1">启用</a-radio>
                <a-radio :value="0">禁用</a-radio>
              </a-radio-group>
            </a-form-item>
          </a-col>
        </a-row>

        <a-form-item field="remark" label="备注">
          <a-textarea
            v-model="deptForm.remark"
            :max-length="255"
            show-word-limit
            :auto-size="{ minRows: 2, maxRows: 3 }"
            placeholder="选填，最多 255 字"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import type { FieldRule, FormInstance, TreeNodeData } from '@arco-design/web-vue'
import {
  createDepartmentApi,
  deleteDepartmentApi,
  listDepartmentsApi,
  updateDepartmentApi,
} from '@/api/system'
import type { DepartmentInfo } from '@/types/iam'
import { toNum } from '@/types/iam'

defineOptions({ name: 'SystemDept' })

const loading = ref(false)
const submitting = ref(false)
const rows = ref<DepartmentInfo[]>([])
const fullDeptTree = ref<DepartmentInfo[]>([])
const expandedKeys = ref<number[]>([])

const query = reactive<{ keyword: string; status?: number }>({
  keyword: '',
  status: undefined,
})

const deptFormRef = ref<FormInstance>()
const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(0)

const deptForm = reactive({
  parentId: 0,
  name: '',
  code: '',
  leader: '',
  phone: '',
  email: '',
  sort: 10,
  status: 1,
  remark: '',
})

const deptFormRules: Record<string, FieldRule[]> = {
  name: [
    { required: true, message: '请输入部门名称' },
    { maxLength: 64, message: '部门名称不能超过 64 个字符' },
  ],
  code: [
    {
      validator: (val: string, cb: (msg?: string) => void) => {
        const v = (val || '').trim()
        if (v && !/^[a-zA-Z0-9_-]{1,64}$/.test(v)) {
          cb('编码仅允许字母、数字、下划线或短横线')
        } else {
          cb()
        }
      },
    },
  ],
  email: [
    {
      validator: (val: string, cb: (msg?: string) => void) => {
        const v = (val || '').trim()
        if (v && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v)) cb('请输入正确的邮箱地址')
        else cb()
      },
    },
  ],
  remark: [{ maxLength: 255, message: '备注不能超过 255 个字符' }],
}

function toParentSelectTree(
  nodes: DepartmentInfo[],
  disabledId: number,
  forceDisabled = false,
): TreeNodeData[] {
  return nodes.map((d) => {
    const disabled = forceDisabled || (disabledId > 0 && d.id === disabledId)
    return {
      key: d.id,
      title: d.code ? `${d.name} (${d.code})` : d.name,
      disabled,
      children: d.children?.length ? toParentSelectTree(d.children, disabledId, disabled) : undefined,
    }
  })
}

const parentTreeOptions = computed<TreeNodeData[]>(() => [
  { key: 0, title: '顶级组织 (无上级)' },
  ...toParentSelectTree(fullDeptTree.value, isEdit.value ? editingId.value : 0),
])

function collectExpandableIds(nodes: DepartmentInfo[]): number[] {
  const ids: number[] = []
  const walk = (list: DepartmentInfo[]) => {
    for (const d of list) {
      if (d.children?.length) {
        ids.push(Number(d.id))
        walk(d.children)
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

async function fetchList() {
  loading.value = true
  try {
    const res = await listDepartmentsApi({
      keyword: query.keyword.trim() || undefined,
      status: query.status,
    })
    rows.value = res.items || []
    if (!query.keyword.trim() && query.status === undefined) {
      fullDeptTree.value = rows.value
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

function openCreate(parentId: number) {
  isEdit.value = false
  editingId.value = 0
  Object.assign(deptForm, {
    parentId: parentId || 0,
    name: '',
    code: '',
    leader: '',
    phone: '',
    email: '',
    sort: 10,
    status: 1,
    remark: '',
  })
  deptFormRef.value?.clearValidate()
  formVisible.value = true
}

function openEdit(d: DepartmentInfo) {
  isEdit.value = true
  editingId.value = d.id
  Object.assign(deptForm, {
    parentId: Number(d.parentId || 0),
    name: d.name,
    code: d.code || '',
    leader: d.leader || '',
    phone: d.phone || '',
    email: d.email || '',
    sort: d.sort ?? 0,
    status: toNum(d.status, 1),
    remark: d.remark || '',
  })
  deptFormRef.value?.clearValidate()
  formVisible.value = true
}

async function handleSubmit(): Promise<boolean> {
  const errors = await deptFormRef.value?.validate()
  if (errors) return false
  submitting.value = true
  try {
    const payload = {
      parentId: deptForm.parentId || 0,
      name: deptForm.name.trim(),
      code: deptForm.code.trim(),
      leader: deptForm.leader.trim(),
      phone: deptForm.phone.trim(),
      email: deptForm.email.trim(),
      sort: deptForm.sort,
      status: deptForm.status,
      remark: deptForm.remark.trim(),
    }
    if (isEdit.value) {
      await updateDepartmentApi(editingId.value, payload)
      Message.success('部门已更新')
    } else {
      await createDepartmentApi(payload)
      Message.success('部门已创建')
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
  await deleteDepartmentApi(id)
  Message.success('部门已删除')
  await fetchList()
}

onMounted(() => {
  fetchList()
})
</script>
