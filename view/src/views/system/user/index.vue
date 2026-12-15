<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">用户管理</h1>
        <p class="kami-subtext">管理系统账户、角色归属与启停状态（禁用或重置密码后将通过 Redis 秒踢所有旧会话）</p>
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
          <a-select
            v-model="query.status"
            placeholder="全部状态"
            style="width: 132px"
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
        :scroll="{ x: 960 }"
      >
        <template #columns>
          <a-table-column title="ID" data-index="id" :width="72">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.id }}</span>
            </template>
          </a-table-column>

          <a-table-column title="用户名" data-index="username" :width="140">
            <template #cell="{ record }">
              <span class="kami-code">{{ record.username }}</span>
            </template>
          </a-table-column>

          <a-table-column title="昵称" data-index="nickname" :width="130">
            <template #cell="{ record }">
              {{ record.nickname || '—' }}
            </template>
          </a-table-column>

          <a-table-column title="所属角色" :width="210">
            <template #cell="{ record }">
              <a-space wrap size="mini">
                <span v-for="code in record.roles || []" :key="code" class="kami-tag">
                  {{ code }}
                </span>
                <span v-if="!(record.roles?.length)" class="kami-meta">未分配</span>
              </a-space>
            </template>
          </a-table-column>

          <a-table-column title="联系方式" :width="190">
            <template #cell="{ record }">
              <div>{{ record.phone || '—' }}</div>
              <div class="kami-meta">{{ record.email || '' }}</div>
            </template>
          </a-table-column>

          <a-table-column title="状态" :width="105">
            <template #cell="{ record }">
              <a-popconfirm
                v-if="userStore.hasPermission('iam:user:status')"
                :content="
                  toNum(record.status) === 1
                    ? '禁用该账号将立刻递增 token_version 秒踢其所有在线会话，确认禁用？'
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

          <a-table-column title="创建时间" :width="165">
            <template #cell="{ record }">
              <span class="kami-meta kami-num">{{ formatTime(record.createdAt) }}</span>
            </template>
          </a-table-column>

          <a-table-column title="操作" fixed="right" :width="245">
            <template #cell="{ record }">
              <a-space size="mini">
                <a-button
                  v-permission="'iam:user:update'"
                  type="text"
                  size="mini"
                  @click="openEditModal(record)"
                >
                  编辑
                </a-button>
                <a-button
                  v-permission="'iam:user:assign-roles'"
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
                <a-popconfirm
                  v-permission="'iam:user:delete'"
                  content="确认软删除该用户？原用户名将被自动归档释放，且旧会话立即失效。"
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

    <!-- 新增 / 编辑用户弹窗 -->
    <a-modal
      v-model:visible="formVisible"
      :title="isEdit ? '编辑用户资料' : '新增用户'"
      :ok-loading="submitting"
      width="520px"
      @before-ok="handleSubmitUser"
    >
      <a-form :model="userForm" layout="vertical">
        <a-form-item v-if="!isEdit" label="登录用户名" required>
          <a-input v-model="userForm.username" placeholder="创建后不可修改" />
        </a-form-item>
        <a-form-item v-if="!isEdit" label="初始密码" required>
          <a-input-password v-model="userForm.password" placeholder="至少 6 位字符" />
        </a-form-item>
        <a-form-item label="昵称 / 姓名">
          <a-input v-model="userForm.nickname" placeholder="请输入昵称" />
        </a-form-item>
        <a-row :gutter="12">
          <a-col :span="12">
            <a-form-item label="手机号">
              <a-input v-model="userForm.phone" placeholder="选填" />
            </a-form-item>
          </a-col>
          <a-col :span="12">
            <a-form-item label="邮箱">
              <a-input v-model="userForm.email" placeholder="选填" />
            </a-form-item>
          </a-col>
        </a-row>
        <a-form-item v-if="!isEdit" label="初始分配角色">
          <a-select v-model="userForm.roleIds" multiple placeholder="请选择角色（可多选）">
            <a-option v-for="r in flatRoles" :key="r.id" :value="r.id">
              {{ r.name }} ({{ r.code }})
            </a-option>
          </a-select>
        </a-form-item>
        <a-form-item label="备注">
          <a-textarea v-model="userForm.remark" :auto-size="{ minRows: 2, maxRows: 4 }" />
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
        <a-form-item label="选择角色（可多选，数据权限按 ALL > CUSTOM > SELF 合并）">
          <a-select v-model="assignRoleIds" multiple placeholder="请选择一个或多个角色">
            <a-option v-for="r in flatRoles" :key="r.id" :value="r.id">
              {{ r.name }} ({{ r.code }})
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
      <p class="kami-subtext" style="margin-bottom: 14px">
        重置后将同时强制该用户旧令牌失效并解除可能存在的登录防爆破锁定。
      </p>
      <a-input-password v-model="resetNewPassword" placeholder="请输入至少 6 位新密码" />
    </a-modal>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import {
  assignUserRolesApi,
  createUserApi,
  deleteUserApi,
  listRolesApi,
  listUsersApi,
  resetPasswordApi,
  setUserStatusApi,
  updateUserApi,
} from '@/api/system'
import { useUserStore } from '@/stores/user'
import type { RoleInfo, UserInfo } from '@/types/iam'
import { toNum } from '@/types/iam'

defineOptions({ name: 'SystemUser' })

const userStore = useUserStore()
const loading = ref(false)
const submitting = ref(false)
const rows = ref<UserInfo[]>([])
const flatRoles = ref<RoleInfo[]>([])

const query = reactive<{ keyword: string; status?: number }>({
  keyword: '',
  status: undefined,
})

const pagination = reactive({
  page: 1,
  pageSize: 15,
  total: 0,
})

const formVisible = ref(false)
const isEdit = ref(false)
const editingId = ref('')
const userForm = reactive({
  username: '',
  password: '',
  nickname: '',
  avatar: '',
  phone: '',
  email: '',
  remark: '',
  roleIds: [] as string[],
})

const rolesModalVisible = ref(false)
const resetPwdVisible = ref(false)
const activeUser = ref<UserInfo | null>(null)
const assignRoleIds = ref<string[]>([])
const resetNewPassword = ref('')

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

function formatTime(iso?: string): string {
  if (!iso) return '—'
  return iso.replace('T', ' ').replace(/Z|\+\d{2}:\d{2}$/, '').slice(0, 19)
}

async function fetchList() {
  loading.value = true
  try {
    const res = await listUsersApi({
      keyword: query.keyword.trim() || undefined,
      status: query.status,
      page: pagination.page,
      page_size: pagination.pageSize,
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
    flatRoles.value = flattenRoles(res.items || [])
  } catch {
    flatRoles.value = []
  }
}

function handleSearch() {
  pagination.page = 1
  fetchList()
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  handleSearch()
}

function handlePageSizeChange(size: number) {
  pagination.pageSize = size
  pagination.page = 1
  fetchList()
}

function openCreateModal() {
  isEdit.value = false
  editingId.value = ''
  Object.assign(userForm, {
    username: '',
    password: '',
    nickname: '',
    avatar: '',
    phone: '',
    email: '',
    remark: '',
    roleIds: [],
  })
  formVisible.value = true
}

function openEditModal(u: UserInfo) {
  isEdit.value = true
  editingId.value = u.id
  Object.assign(userForm, {
    username: u.username,
    password: '',
    nickname: u.nickname || '',
    avatar: u.avatar || '',
    phone: u.phone || '',
    email: u.email || '',
    remark: u.remark || '',
    roleIds: (u.roleIds || []).map(String),
  })
  formVisible.value = true
}

async function handleSubmitUser(): Promise<boolean> {
  if (!isEdit.value) {
    if (!userForm.username.trim() || userForm.password.length < 6) {
      Message.warning('请填写用户名且密码至少 6 位')
      return false
    }
  }
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateUserApi(editingId.value, {
        nickname: userForm.nickname.trim(),
        avatar: userForm.avatar.trim(),
        phone: userForm.phone.trim(),
        email: userForm.email.trim(),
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
  const nextStatus = toNum(u.status) === 1 ? 0 : 1
  await setUserStatusApi(u.id, nextStatus)
  Message.success(nextStatus === 0 ? '已禁用账号并吊销其旧会话' : '已启用该账号')
  await fetchList()
}

function openRolesModal(u: UserInfo) {
  activeUser.value = u
  assignRoleIds.value = (u.roleIds || []).map(String)
  rolesModalVisible.value = true
}

async function handleSubmitRoles(): Promise<boolean> {
  if (!activeUser.value) return false
  submitting.value = true
  try {
    await assignUserRolesApi(activeUser.value.id, assignRoleIds.value)
    Message.success('用户角色已更新并刷新 Redis 缓存')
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
  resetNewPassword.value = ''
  resetPwdVisible.value = true
}

async function handleSubmitResetPwd(): Promise<boolean> {
  if (!activeUser.value || resetNewPassword.value.length < 6) {
    Message.warning('新密码至少 6 位')
    return false
  }
  submitting.value = true
  try {
    await resetPasswordApi(activeUser.value.id, resetNewPassword.value)
    Message.success('密码已重置并解除登录锁定')
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

async function handleDelete(id: string) {
  await deleteUserApi(id)
  Message.success('用户已软删除')
  await fetchList()
}

onMounted(() => {
  fetchList()
  fetchRolesOptions()
})
</script>

<style scoped>
.pagination-wrap {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
