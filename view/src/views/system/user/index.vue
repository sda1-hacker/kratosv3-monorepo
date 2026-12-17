<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">用户管理</h1>
      </div>
      <div class="kami-page-actions">
        <a-button v-permission="'iam:user:create'" type="primary" @click="openCreateModal">
          <template #icon><icon-plus /></template>
          新增用户
        </a-button>
      </div>
    </div>

    <div class="kami-panel">
      <div class="kami-filter-bar">
        <div class="kami-filter-inputs">
          <a-input
            v-model="query.keyword"
            placeholder="搜索用户名 / 昵称 / 手机号"
            style="width: 240px"
            allow-clear
            @press-enter="handleSearch"
          />
          <a-tree-select
            v-model="query.deptId"
            :data="deptFilterTree"
            placeholder="全部部门"
            style="width: 170px"
            allow-clear
            allow-search
            @change="handleSearch"
          />
          <a-select
            v-model="query.status"
            placeholder="全部状态"
            style="width: 120px"
            allow-clear
            @change="handleSearch"
          >
            <a-option :value="1">正常启用</a-option>
            <a-option :value="0">已禁用</a-option>
          </a-select>
          <a-button type="primary" @click="handleSearch">查询</a-button>
          <a-button type="secondary" @click="handleReset">重置</a-button>
        </div>
        <span class="kami-meta kami-num">共 {{ pagination.total }} 名用户</span>
      </div>

      <a-table
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        :scroll="{ x: 1060 }"
      >
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="48">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.id }}</span>
            </template>
          </a-table-column>

          <a-table-column title="用户名" data-index="username" :width="108">
            <template #cell="{ record }">
              <span class="kami-code">{{ record.username }}</span>
            </template>
          </a-table-column>

          <a-table-column title="昵称" data-index="nickname" :width="92">
            <template #cell="{ record }">
              {{ record.nickname || '—' }}
            </template>
          </a-table-column>

          <a-table-column title="所属部门" :width="96">
            <template #cell="{ record }">
              <span v-if="record.deptName" class="kami-tag kami-tag-neutral">
                {{ record.deptName }}
              </span>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="所属角色" :width="148">
            <template #cell="{ record }">
              <a-space wrap size="mini">
                <span
                  v-for="(label, idx) in (record.roleNames?.length ? record.roleNames : record.roles) || []"
                  :key="`${record.id}-role-${idx}`"
                  class="kami-tag"
                >
                  {{ label }}
                </span>
                <span v-if="!(record.roleNames?.length || record.roles?.length)" class="kami-meta">未分配</span>
              </a-space>
            </template>
          </a-table-column>

          <a-table-column title="联系方式" :width="124">
            <template #cell="{ record }">
              <div>{{ record.phone || '—' }}</div>
              <div class="kami-meta">{{ record.email || '' }}</div>
            </template>
          </a-table-column>

          <a-table-column title="状态" :width="68">
            <template #cell="{ record }">
              <a-tooltip
                v-if="userStore.hasPermission('iam:user:status') && record.id === userStore.user?.id"
                content="当前登录账号不可禁用"
              >
                <a-switch
                  :model-value="toNum(record.status) === 1"
                  size="small"
                  checked-color="#1B365D"
                  disabled
                />
              </a-tooltip>
              <a-popconfirm
                v-else-if="userStore.hasPermission('iam:user:status')"
                :content="
                  toNum(record.status) === 1
                    ? '确认禁用该账号？禁用后将强制下线。'
                    : '确认重新启用该账号？'
                "
                @ok="handleToggleStatus(record)"
              >
                <a-switch
                  :model-value="toNum(record.status) === 1"
                  size="small"
                  checked-color="#1B365D"
                />
              </a-popconfirm>
              <span
                v-else
                class="kami-tag"
                :class="toNum(record.status) === 1 ? 'kami-tag-success' : 'kami-tag-danger'"
              >
                {{ toNum(record.status) === 1 ? '正常' : '禁用' }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="创建时间" :width="154">
            <template #cell="{ record }">
              <span class="kami-meta kami-num">{{ formatLocalDateTime(record.createdAt) }}</span>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="236">
            <template #cell="{ record }">
              <a-space :size="2">
                <a-button
                  v-permission="'iam:user:update'"
                  type="text"
                  size="mini"
                  @click="openEditModal(record)"
                >
                  编辑
                </a-button>
                <a-tooltip
                  v-if="userStore.hasPermission('iam:user:assign-roles') && record.id === userStore.user?.id && !userStore.isSuperAdmin"
                  content="当前登录账号不可自行修改角色"
                >
                  <a-button type="text" size="mini" disabled>分配角色</a-button>
                </a-tooltip>
                <a-button
                  v-else-if="userStore.hasPermission('iam:user:assign-roles')"
                  type="text"
                  size="mini"
                  @click="openRolesModal(record)"
                >
                  分配角色
                </a-button>
                <a-button
                  v-permission="'iam:user:reset-password'"
                  type="text"
                  size="mini"
                  @click="openResetPwdModal(record)"
                >
                  重置密码
                </a-button>
                <a-tooltip
                  v-if="userStore.hasPermission('iam:user:delete') && record.id === userStore.user?.id"
                  content="当前登录账号不可删除"
                >
                  <a-button type="text" status="danger" size="mini" disabled>删除</a-button>
                </a-tooltip>
                <a-popconfirm
                  v-else-if="userStore.hasPermission('iam:user:delete')"
                  content="确认删除该用户？"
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
          :page-size-options="[15, 30, 50, 100]"
          show-total
          show-page-size
          @change="fetchList"
          @page-size-change="handlePageSizeChange"
        />
      </div>
    </div>

    <!-- 新增 / 编辑用户弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑用户资料' : '新增用户'"
      :ok-loading="submitting"
      width="520px"
      @before-ok="handleSubmitUser"
    >
      <a-form ref="userFormRef" :model="userForm" :rules="userFormRules" layout="vertical">
        <a-form-item
          v-if="!isEdit"
          field="username"
          label="登录用户名"
          extra="3-32 位字母、数字、下划线或短横线，创建后不可修改"
        >
          <a-input
            v-model="userForm.username"
            :max-length="32"
            placeholder="请输入登录用户名"
          />
        </a-form-item>
        <a-form-item
          v-if="!isEdit"
          field="password"
          label="初始密码"
          extra="6-64 位字符"
        >
          <a-input-password
            v-model="userForm.password"
            :max-length="64"
            placeholder="请输入初始密码"
          />
        </a-form-item>
        <a-form-item field="nickname" label="昵称 / 姓名" extra="选填，最多 32 个字符">
          <a-input v-model="userForm.nickname" :max-length="32" placeholder="请输入昵称" />
        </a-form-item>
        <a-form-item field="deptId" label="所属部门">
          <a-tree-select
            v-model="userForm.deptId"
            :data="deptModalTree"
            :disabled="deptTree.length === 0"
            :placeholder="deptTree.length ? '请选择所属部门（选填）' : '无部门查询权限'"
            allow-clear
            allow-search
          />
        </a-form-item>
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item field="phone" label="手机号" extra="选填，11 位手机号">
              <a-input v-model="userForm.phone" :max-length="20" placeholder="选填" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item field="email" label="邮箱">
              <a-input v-model="userForm.email" :max-length="64" placeholder="选填" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item v-if="!isEdit" field="roleIds" label="初始分配角色">
          <a-select v-model="userForm.roleIds" multiple placeholder="请选择角色（可多选）">
            <a-option v-for="r in flatRoles" :key="r.id" :value="r.id">
              {{ r.name }} ({{ r.code }})
            </a-option>
          </a-select>
        </a-form-item>
        <a-form-item field="remark" label="备注">
          <a-textarea
            v-model="userForm.remark"
            :max-length="255"
            show-word-limit
            :auto-size="{ minRows: 2, maxRows: 4 }"
            placeholder="选填，最多 255 字"
          />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 分配角色弹窗 -->
    <a-modal
      v-model:visible="rolesModalVisible"
      :title="`分配角色 · ${activeUser?.username || ''}`"
      :ok-loading="submitting"
      width="460px"
      @before-ok="handleSubmitRoles"
    >
      <a-form :model="{ roleIds: assignRoleIds }" layout="vertical">
        <a-form-item label="分配角色">
          <a-select
            v-model="assignRoleIds"
            multiple
            :disabled="flatRoles.length === 0"
            :placeholder="flatRoles.length ? '请选择一个或多个角色' : '无角色列表查询权限'"
          >
            <a-option v-for="r in assignRoleOptions" :key="r.id" :value="r.id">
              {{ r.label }}
            </a-option>
          </a-select>
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 重置密码弹窗 -->
    <a-modal
      v-model:visible="resetPwdVisible"
      :title="`重置密码 · ${activeUser?.username || ''}`"
      :ok-loading="submitting"
      width="420px"
      @before-ok="handleSubmitResetPwd"
    >
      <a-form
        ref="resetPwdFormRef"
        :model="resetPwdForm"
        :rules="resetPwdRules"
        layout="vertical"
      >
        <a-form-item
          field="newPassword"
          label="新密码"
          extra="6-64 位字符，重置后用户需使用新密码重新登录"
        >
          <a-input-password
            v-model="resetPwdForm.newPassword"
            :max-length="64"
            placeholder="请输入新密码"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, onActivated, onDeactivated, onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import type { FieldRule, FormInstance, TreeNodeData } from '@arco-design/web-vue'
import {
  assignUserRolesApi,
  createUserApi,
  deleteUserApi,
  listDepartmentsApi,
  listRolesApi,
  listUsersApi,
  resetPasswordApi,
  setUserStatusApi,
  updateUserApi,
} from '@/api/system'
import { useUserStore } from '@/stores/user'
import type { DepartmentInfo, RoleInfo, UserInfo } from '@/types/iam'
import { toNum } from '@/types/iam'
import {
  normalizeOptionalNumber,
  validateOptionalEmail,
  validateOptionalPhone,
} from '@/utils/common'
import { formatLocalDateTime } from '@/utils/date'
import { flattenTree, toDeptTreeSelect } from '@/utils/tree'

defineOptions({ name: 'SystemUser' })

const userStore = useUserStore()
const loading = ref(false)
const submitting = ref(false)
const rows = ref<UserInfo[]>([])
const flatRoles = ref<RoleInfo[]>([])
const deptTree = ref<DepartmentInfo[]>([])

const deptFilterTree = computed<TreeNodeData[]>(() => toDeptTreeSelect(deptTree.value))
const editingUser = ref<UserInfo | null>(null)
const deptModalTree = computed<TreeNodeData[]>(() => {
  if (deptFilterTree.value.length > 0) return deptFilterTree.value
  const u = editingUser.value
  if (isEdit.value && u?.deptId && u.deptId > 0) {
    return [{ key: Number(u.deptId), title: u.deptName || `部门 #${u.deptId}` }]
  }
  return []
})
const assignRoleOptions = computed(() => {
  if (flatRoles.value.length > 0) {
    return flatRoles.value.map((r) => ({ id: r.id, label: `${r.name} (${r.code})` }))
  }
  const u = activeUser.value
  if (!u?.roleIds?.length) return []
  return u.roleIds.map((id, idx) => ({
    id: Number(id),
    label: u.roleNames?.[idx] || u.roles?.[idx] || `角色 #${id}`,
  }))
})

const query = reactive<{ keyword: string; status?: number; deptId?: number }>({
  keyword: '',
  status: undefined,
  deptId: undefined,
})

const pagination = reactive({
  page: 1,
  pageSize: 15,
  total: 0,
})

const userFormRef = ref<FormInstance>()
const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref(0)
const userForm = reactive({
  username: '',
  password: '',
  nickname: '',
  avatar: '',
  phone: '',
  email: '',
  deptId: undefined as number | undefined,
  remark: '',
  roleIds: [] as number[],
})

const userFormRules = computed<Record<string, FieldRule[]>>(() => ({
  username: isEdit.value
    ? []
    : [
        { required: true, message: '请输入登录用户名' },
        {
          match: /^[a-zA-Z0-9_-]{3,32}$/,
          message: '需为 3-32 位字母、数字、下划线或短横线',
        },
      ],
  password: isEdit.value
    ? []
    : [
        { required: true, message: '请输入初始密码' },
        { minLength: 6, message: '密码至少 6 位字符' },
        { maxLength: 64, message: '密码不能超过 64 位字符' },
      ],
  nickname: [{ maxLength: 32, message: '昵称不能超过 32 个字符' }],
  phone: [{ validator: validateOptionalPhone }],
  email: [{ validator: validateOptionalEmail }],
  remark: [{ maxLength: 255, message: '备注不能超过 255 个字符' }],
}))

const rolesModalVisible = ref(false)
const resetPwdFormRef = ref<FormInstance>()
const resetPwdVisible = ref(false)
const activeUser = ref<UserInfo | null>(null)
const assignRoleIds = ref<number[]>([])
const resetPwdForm = reactive({
  newPassword: '',
})
const resetPwdRules: Record<string, FieldRule[]> = {
  newPassword: [
    { required: true, message: '请输入新密码' },
    { minLength: 6, message: '新密码至少 6 位字符' },
    { maxLength: 64, message: '新密码不能超过 64 位字符' },
  ],
}

async function fetchList() {
  loading.value = true
  try {
    const res = await listUsersApi({
      keyword: query.keyword.trim() || undefined,
      status: normalizeOptionalNumber(query.status),
      deptId: normalizeOptionalNumber(query.deptId),
      page: pagination.page,
      pageSize: pagination.pageSize,
    })
    rows.value = res.items || []
    pagination.total = toNum(res.total, 0)
  } finally {
    loading.value = false
  }
}

async function fetchRolesOptions() {
  try {
    const res = await listRolesApi(undefined, true)
    flatRoles.value = flattenTree(res.items || [])
  } catch {
    flatRoles.value = []
  }
}

async function fetchDeptOptions() {
  try {
    const res = await listDepartmentsApi(undefined, true)
    deptTree.value = res.items || []
  } catch {
    deptTree.value = []
  }
}

function handleSearch() {
  pagination.page = 1
  fetchList()
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  query.deptId = undefined
  handleSearch()
}

function handlePageSizeChange(size: number) {
  pagination.pageSize = size
  pagination.page = 1
  fetchList()
}

function openCreateModal() {
  isEdit.value = false
  editingId.value = 0
  editingUser.value = null
  Object.assign(userForm, {
    username: '',
    password: '',
    nickname: '',
    avatar: '',
    phone: '',
    email: '',
    deptId: undefined,
    remark: '',
    roleIds: [],
  })
  userFormRef.value?.clearValidate()
  formVisible.value = true
}

function openEditModal(u: UserInfo) {
  isEdit.value = true
  editingId.value = u.id
  editingUser.value = u
  Object.assign(userForm, {
    username: u.username,
    password: '',
    nickname: u.nickname || '',
    avatar: u.avatar || '',
    phone: u.phone || '',
    email: u.email || '',
    deptId: u.deptId && u.deptId > 0 ? Number(u.deptId) : undefined,
    remark: u.remark || '',
    roleIds: (u.roleIds || []).map(Number),
  })
  userFormRef.value?.clearValidate()
  formVisible.value = true
}

async function handleSubmitUser(): Promise<boolean> {
  const errors = await userFormRef.value?.validate()
  if (errors) return false
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateUserApi(editingId.value, {
        nickname: userForm.nickname.trim(),
        avatar: userForm.avatar.trim(),
        phone: userForm.phone.trim(),
        email: userForm.email.trim(),
        deptId: userForm.deptId || 0,
        remark: userForm.remark.trim(),
      })
      Message.success('用户资料已更新')
    } else {
      await createUserApi({
        username: userForm.username.trim(),
        password: userForm.password,
        nickname: userForm.nickname.trim(),
        phone: userForm.phone.trim(),
        email: userForm.email.trim(),
        status: 1,
        deptId: userForm.deptId || 0,
        remark: userForm.remark.trim(),
        roleIds: userForm.roleIds,
      })
      Message.success('用户已创建')
    }
    await fetchList()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleToggleStatus(u: UserInfo) {
  try {
    const nextStatus = toNum(u.status) === 1 ? 0 : 1
    await setUserStatusApi(u.id, nextStatus)
    Message.success(nextStatus === 0 ? '账号已禁用' : '账号已启用')
    await fetchList()
  } catch {
    // 错误已由全局请求拦截器提示
  }
}

function openRolesModal(u: UserInfo) {
  activeUser.value = u
  assignRoleIds.value = (u.roleIds || []).map(Number)
  rolesModalVisible.value = true
}

async function handleSubmitRoles(): Promise<boolean> {
  if (!activeUser.value) return false
  submitting.value = true
  try {
    await assignUserRolesApi(activeUser.value.id, assignRoleIds.value)
    Message.success('角色分配已更新')
    await fetchList()
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

function openResetPwdModal(u: UserInfo) {
  activeUser.value = u
  resetPwdForm.newPassword = ''
  resetPwdFormRef.value?.clearValidate()
  resetPwdVisible.value = true
}

async function handleSubmitResetPwd(): Promise<boolean> {
  if (!activeUser.value) return false
  const errors = await resetPwdFormRef.value?.validate()
  if (errors) return false
  submitting.value = true
  try {
    await resetPasswordApi(activeUser.value.id, resetPwdForm.newPassword)
    Message.success('密码已重置')
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await deleteUserApi(id)
    Message.success('用户已删除')
    if (rows.value.length <= 1 && pagination.page > 1) {
      pagination.page -= 1
    }
    await fetchList()
  } catch {
    // 错误已由全局请求拦截器提示
  }
}

let shouldRefreshOnActivate = false

onMounted(() => {
  fetchList()
  fetchRolesOptions()
  fetchDeptOptions()
})

// 仅在 KeepAlive 失活后重新切回页面时刷新下拉选项，避免首次加载重复发请求
onDeactivated(() => {
  shouldRefreshOnActivate = true
})

onActivated(() => {
  if (shouldRefreshOnActivate) {
    shouldRefreshOnActivate = false
    fetchRolesOptions()
    fetchDeptOptions()
  }
})
</script>

<style scoped>
.pagination-wrap {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
