<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">个人中心</h1>
      </div>
    </div>

    <div class="profile-grid">
      <!-- 左侧：基本资料编辑与角色信息 -->
      <section class="kami-panel">
        <div class="section-head">
          <h2 class="kami-h2">账号档案</h2>
          <a-button
            v-if="!editingProfile"
            type="secondary"
            size="small"
            @click="startEditProfile"
          >
            编辑资料
          </a-button>
        </div>

        <a-descriptions v-if="!editingProfile" :column="1" bordered size="medium">
          <a-descriptions-item label="用户 ID">
            <span class="kami-num">{{ userStore.user?.id || '—' }}</span>
          </a-descriptions-item>
          <a-descriptions-item label="登录用户名">
            <span class="kami-code">{{ userStore.user?.username || '—' }}</span>
          </a-descriptions-item>
          <a-descriptions-item label="昵称">
            {{ userStore.user?.nickname || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="所属部门">
            {{ userStore.user?.deptName || '未分配' }}
          </a-descriptions-item>
          <a-descriptions-item label="手机 / 邮箱">
            {{ userStore.user?.phone || '未填写' }} / {{ userStore.user?.email || '未填写' }}
          </a-descriptions-item>
          <a-descriptions-item label="拥有角色">
            <a-space wrap>
              <span
                v-for="(label, idx) in (userStore.user?.roleNames?.length ? userStore.user.roleNames : userStore.user?.roles) || []"
                :key="`my-role-${idx}`"
                class="kami-tag"
              >
                {{ label }}
              </span>
              <span v-if="!(userStore.user?.roleNames?.length || userStore.user?.roles?.length)" class="kami-meta">暂无分配角色</span>
            </a-space>
          </a-descriptions-item>
          <a-descriptions-item v-if="roleOptions.length > 1" label="默认主角色">
            <div class="role-switch-row">
              <a-select
                v-model="selectedRoleId"
                placeholder="选择默认主角色"
                style="width: 220px"
              >
                <a-option v-for="opt in roleOptions" :key="opt.id" :value="opt.id">
                  {{ opt.label }}
                </a-option>
              </a-select>
              <a-button
                type="secondary"
                size="small"
                :loading="switchingRole"
                :disabled="!selectedRoleId"
                @click="handleSwitchRole"
              >
                切换默认角色
              </a-button>
            </div>
          </a-descriptions-item>
        </a-descriptions>

        <a-form
          v-else
          ref="profileFormRef"
          :model="profileForm"
          :rules="profileRules"
          layout="vertical"
        >
          <a-form-item field="nickname" label="昵称 / 姓名" extra="最多 32 个字符">
            <a-input v-model="profileForm.nickname" :max-length="32" placeholder="请输入昵称" />
          </a-form-item>
          <a-form-item field="phone" label="手机号" extra="选填，11 位手机号">
            <a-input v-model="profileForm.phone" :max-length="20" placeholder="选填" />
          </a-form-item>
          <a-form-item field="email" label="邮箱">
            <a-input v-model="profileForm.email" :max-length="64" placeholder="选填" />
          </a-form-item>
          <a-space>
            <a-button type="primary" :loading="savingProfile" @click="handleSaveProfile">
              保存资料
            </a-button>
            <a-button type="secondary" @click="editingProfile = false">取消</a-button>
          </a-space>
        </a-form>

        <div class="perms-block">
          <h3 class="kami-h3" style="margin-bottom: 10px">
            已授权按钮权限码（{{ userStore.permsCodes.length }}）
          </h3>
          <a-space wrap>
            <span v-for="code in userStore.permsCodes" :key="code" class="kami-code">
              {{ code }}
            </span>
            <span v-if="userStore.permsCodes.length === 0" class="kami-meta">暂无按钮权限码</span>
          </a-space>
        </div>
      </section>

      <!-- 右侧：修改密码 -->
      <section class="kami-panel">
        <h2 class="kami-h2" style="margin-bottom: 6px">修改登录密码</h2>
        <p class="kami-subtext" style="margin-bottom: 18px">修改密码后需重新登录。</p>

        <a-form :model="pwdForm" layout="vertical" @submit-success="handleChangePassword">
          <a-form-item
            field="oldPassword"
            label="当前原密码"
            :rules="[{ required: true, message: '请输入当前原密码' }]"
          >
            <a-input-password v-model="pwdForm.oldPassword" placeholder="请输入原密码" allow-clear />
          </a-form-item>

          <a-form-item
            field="newPassword"
            label="新密码"
            :rules="[
              { required: true, message: '请输入新密码' },
              { minLength: 6, message: '新密码至少 6 位' },
              { maxLength: 64, message: '新密码不能超过 64 位' },
            ]"
          >
            <a-input-password v-model="pwdForm.newPassword" placeholder="6-64 位字符" allow-clear />
          </a-form-item>

          <a-form-item
            field="confirmPassword"
            label="确认新密码"
            :rules="[
              { required: true, message: '请再次输入新密码' },
              {
                validator: (val: string, cb: (msg?: string) => void) => {
                  if (val !== pwdForm.newPassword) cb('两次输入的新密码不一致')
                  else cb()
                },
              },
            ]"
          >
            <a-input-password
              v-model="pwdForm.confirmPassword"
              placeholder="再次输入新密码"
              allow-clear
            />
          </a-form-item>

          <a-button type="primary" html-type="submit" :loading="savingPwd" style="margin-top: 8px">
            确认修改密码
          </a-button>
        </a-form>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import type { FieldRule, FormInstance } from '@arco-design/web-vue'
import { changeMyPasswordApi, updateMyProfileApi } from '@/api/auth'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { clearDynamicRoutes, syncDynamicRoutes } from '@/router/dynamic'
import { validateOptionalEmail, validateOptionalPhone } from '@/utils/common'

defineOptions({ name: 'UserProfile' })

const router = useRouter()
const userStore = useUserStore()
const appStore = useAppStore()

const selectedRoleId = ref<number | undefined>(undefined)
const switchingRole = ref(false)
const savingPwd = ref(false)

const editingProfile = ref(false)
const savingProfile = ref(false)
const profileFormRef = ref<FormInstance>()
const profileForm = reactive({
  nickname: '',
  phone: '',
  email: '',
})

const profileRules: Record<string, FieldRule[]> = {
  nickname: [{ maxLength: 32, message: '昵称不能超过 32 个字符' }],
  phone: [{ validator: validateOptionalPhone }],
  email: [{ validator: validateOptionalEmail }],
}

const pwdForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const roleOptions = computed(() => {
  const ids = userStore.user?.roleIds || []
  const codes = userStore.user?.roles || []
  const names = userStore.user?.roleNames || []
  return ids.map((id, idx) => ({
    id: Number(id),
    label: names[idx] ? `${names[idx]} (${codes[idx] || id})` : `${codes[idx] || '角色'} (ID: ${id})`,
  }))
})

watchEffect(() => {
  if (userStore.user?.defaultRoleId && userStore.user.defaultRoleId > 0) {
    selectedRoleId.value = Number(userStore.user.defaultRoleId)
  } else if (roleOptions.value.length > 0 && selectedRoleId.value === undefined) {
    selectedRoleId.value = roleOptions.value[0]?.id
  }
})

function startEditProfile() {
  profileForm.nickname = userStore.user?.nickname || ''
  profileForm.phone = userStore.user?.phone || ''
  profileForm.email = userStore.user?.email || ''
  editingProfile.value = true
}

async function handleSaveProfile() {
  const errors = await profileFormRef.value?.validate()
  if (errors) return
  savingProfile.value = true
  try {
    const updated = await updateMyProfileApi({
      nickname: profileForm.nickname.trim(),
      avatar: userStore.user?.avatar || '',
      phone: profileForm.phone.trim(),
      email: profileForm.email.trim(),
    })
    userStore.user = updated
    editingProfile.value = false
    Message.success('个人资料已更新')
  } finally {
    savingProfile.value = false
  }
}

async function handleSwitchRole() {
  if (!selectedRoleId.value) return
  switchingRole.value = true
  try {
    await userStore.switchRole(selectedRoleId.value)
    userStore.registeredRouteNames = syncDynamicRoutes(
      router,
      userStore.registeredRouteNames,
      userStore.menus,
      (validMeta) => appStore.syncTabsWithRoutes(validMeta),
      userStore.getFirstAccessiblePath(),
    )
    Message.success('默认角色已切换')
  } finally {
    switchingRole.value = false
  }
}

async function handleChangePassword() {
  savingPwd.value = true
  try {
    await changeMyPasswordApi({
      oldPassword: pwdForm.oldPassword,
      newPassword: pwdForm.newPassword,
    })
    Message.success('密码修改成功，请重新登录')
    const oldNames = [...userStore.registeredRouteNames]
    clearDynamicRoutes(router, oldNames)
    userStore.resetSession()
    appStore.resetTabs()
    router.replace('/login')
  } finally {
    savingPwd.value = false
  }
}
</script>

<style scoped>
.profile-grid {
  display: grid;
  grid-template-columns: 1.25fr 0.9fr;
  gap: 16px;
  align-items: start;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.role-switch-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.perms-block {
  margin-top: 22px;
  padding-top: 18px;
  border-top: 1px solid var(--kami-border);
}

@media (max-width: 960px) {
  .profile-grid {
    grid-template-columns: 1fr;
  }
}
</style>
