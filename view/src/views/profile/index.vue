<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">个人中心</h1>
        <p class="kami-subtext">查看账号档案、多角色切换、已授权权限点及安全改密</p>
      </div>
    </div>

    <div class="profile-grid">
      <!-- 左侧：基本资料与角色切换 -->
      <section class="kami-panel">
        <h2 class="kami-h2" style="margin-bottom: 16px">账号档案</h2>

        <a-descriptions :column="1" bordered size="medium">
          <a-descriptions-item label="用户 ID">
            <span class="kami-num">{{ userStore.user?.id || '—' }}</span>
          </a-descriptions-item>
          <a-descriptions-item label="登录用户名">
            <span class="kami-code">{{ userStore.user?.username || '—' }}</span>
          </a-descriptions-item>
          <a-descriptions-item label="昵称">
            {{ userStore.user?.nickname || '—' }}
          </a-descriptions-item>
          <a-descriptions-item label="手机 / 邮箱">
            {{ userStore.user?.phone || '未填写' }} / {{ userStore.user?.email || '未填写' }}
          </a-descriptions-item>
          <a-descriptions-item label="拥有角色">
            <a-space wrap>
              <span v-for="code in userStore.user?.roles || []" :key="code" class="kami-tag">
                {{ code }}
              </span>
              <span v-if="!(userStore.user?.roles?.length)" class="kami-meta">暂无分配角色</span>
            </a-space>
          </a-descriptions-item>
          <a-descriptions-item label="默认激活角色">
            <div class="role-switch-row">
              <a-select
                v-model="selectedRoleId"
                placeholder="选择默认激活角色"
                style="width: 220px"
                :disabled="roleOptions.length === 0"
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
        <p class="kami-subtext" style="margin-bottom: 18px">
          修改密码后系统会递增 <code class="kami-code">token_version</code> 并立刻令所有旧登录会话失效，需重新登录。
        </p>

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
            ]"
          >
            <a-input-password v-model="pwdForm.newPassword" placeholder="至少 6 位字符" allow-clear />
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

          <a-button type="primary" html-type="submit" :loading="savingPwd">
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
import { changeMyPasswordApi } from '@/api/auth'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'
import { clearDynamicRoutes, mountDynamicRoutes } from '@/router/dynamic'

defineOptions({ name: 'UserProfile' })

const router = useRouter()
const userStore = useUserStore()
const appStore = useAppStore()

const selectedRoleId = ref('')
const switchingRole = ref(false)
const savingPwd = ref(false)

const pwdForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const roleOptions = computed(() => {
  const ids = userStore.user?.roleIds || []
  const codes = userStore.user?.roles || []
  return ids.map((id, idx) => ({
    id: String(id),
    label: `${codes[idx] || '角色'} (ID: ${id})`,
  }))
})

watchEffect(() => {
  if (userStore.user?.defaultRoleId && userStore.user.defaultRoleId !== '0') {
    selectedRoleId.value = String(userStore.user.defaultRoleId)
  } else if (roleOptions.value.length > 0 && !selectedRoleId.value) {
    selectedRoleId.value = roleOptions.value[0]?.id || ''
  }
})

async function handleSwitchRole() {
  if (!selectedRoleId.value) return
  switchingRole.value = true
  try {
    await userStore.switchRole(selectedRoleId.value)
    clearDynamicRoutes(router, userStore.registeredRouteNames)
    userStore.registeredRouteNames = mountDynamicRoutes(router, userStore.menus)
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
    Message.success('密码修改成功，旧令牌已失效，请重新登录')
    userStore.resetSession()
    clearDynamicRoutes(router, userStore.registeredRouteNames)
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
