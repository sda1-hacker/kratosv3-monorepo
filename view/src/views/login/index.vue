<template>
  <div class="login-page">
    <div class="login-grid">
      <!-- 左侧 Kami 编辑排版风格品牌说明区 -->
      <section class="login-editorial">
        <div class="editorial-top">
          <div class="seal-row">
            <span class="seal-mark">紙</span>
            <span class="seal-label">KRATOS V3 · MICROSERVICES IAM BASE</span>
          </div>
          <h1 class="kami-display editorial-title">
            WMS 权限与治理中枢
          </h1>
          <p class="editorial-lead">
            基于 Go Kratos v3 微服务网关、Ent ORM 与 Redis Cache-Aside 构建的生产级身份认证与动态 RBAC 底座，前端采用 Vue 3 + TypeScript + Arco Design Vue。
          </p>
        </div>

        <div class="editorial-specs">
          <div class="spec-row">
            <span class="spec-index">01</span>
            <div>
              <div class="spec-title">动态路由与按钮级权限</div>
              <div class="kami-subtext">后端菜单树驱动 Vue Router 动态挂载，按钮按 perms_code 精确控制显隐。</div>
            </div>
          </div>
          <div class="spec-row">
            <span class="spec-index">02</span>
            <div>
              <div class="spec-title">JWT 双令牌与 Redis 秒踢</div>
              <div class="kami-subtext">无感自动续期、账号防爆破锁定，禁用或改密立即递增版本号令旧令牌失效。</div>
            </div>
          </div>
          <div class="spec-row">
            <span class="spec-index">03</span>
            <div>
              <div class="spec-title">Nacos 实时热治理与全链路审计</div>
              <div class="kami-subtext">双模式（单机 / Redis Lua）动态限流与写操作异步审计，响应头直出 Jaeger TraceID。</div>
            </div>
          </div>
        </div>
      </section>

      <!-- 右侧象牙白静谧登录 / 注册卡片 -->
      <section class="login-card-wrap">
        <div class="kami-panel login-card">
          <a-tabs v-model:active-key="activeTab" size="large">
            <a-tab-pane key="login" title="账号登录">
              <a-form
                :model="loginForm"
                layout="vertical"
                class="auth-form"
                @submit-success="handleLogin"
              >
                <a-form-item
                  field="username"
                  label="用户名"
                  :rules="[{ required: true, message: '请输入用户名' }]"
                >
                  <a-input
                    v-model="loginForm.username"
                    placeholder="请输入登录用户名"
                    size="large"
                    allow-clear
                  >
                    <template #prefix><icon-user /></template>
                  </a-input>
                </a-form-item>

                <a-form-item
                  field="password"
                  label="密码"
                  :rules="[{ required: true, message: '请输入密码' }]"
                >
                  <a-input-password
                    v-model="loginForm.password"
                    placeholder="请输入登录密码"
                    size="large"
                    allow-clear
                  >
                    <template #prefix><icon-lock /></template>
                  </a-input-password>
                </a-form-item>

                <a-button
                  type="primary"
                  html-type="submit"
                  size="large"
                  long
                  :loading="submitting"
                  class="submit-btn"
                >
                  进入工作台
                </a-button>
              </a-form>

              <div class="demo-callout">
                <div>
                  <div class="demo-title">初始化管理员凭证（来自 002_iam_seed.sql）</div>
                  <div class="kami-meta">
                    账号 <code class="kami-code">admin</code> · 密码 <code class="kami-code">Admin@123456</code>
                  </div>
                </div>
                <a-button type="secondary" size="small" @click="fillDefaultAdmin">
                  一键填入
                </a-button>
              </div>
            </a-tab-pane>

            <a-tab-pane key="register" title="新用户注册">
              <a-form
                :model="registerForm"
                layout="vertical"
                class="auth-form"
                @submit-success="handleRegister"
              >
                <a-form-item
                  field="username"
                  label="用户名"
                  :rules="[{ required: true, message: '请输入用户名' }]"
                >
                  <a-input
                    v-model="registerForm.username"
                    placeholder="建议字母与数字组合"
                    size="large"
                    allow-clear
                  />
                </a-form-item>

                <a-form-item field="nickname" label="昵称 / 姓名">
                  <a-input
                    v-model="registerForm.nickname"
                    placeholder="选填，默认与用户名一致"
                    size="large"
                    allow-clear
                  />
                </a-form-item>

                <a-form-item
                  field="password"
                  label="密码"
                  :rules="[
                    { required: true, message: '请输入密码' },
                    { minLength: 6, message: '密码至少 6 位' },
                  ]"
                >
                  <a-input-password
                    v-model="registerForm.password"
                    placeholder="至少 6 位字符"
                    size="large"
                    allow-clear
                  />
                </a-form-item>

                <a-button
                  type="primary"
                  html-type="submit"
                  size="large"
                  long
                  :loading="submitting"
                  class="submit-btn"
                >
                  注册账号
                </a-button>
              </a-form>

              <p class="kami-meta register-tip">
                注：注册入口受 Nacos <code class="kami-code">allow_register</code> 开关实时控制；新注册用户默认无管理权限，需由管理员分配角色。
              </p>
            </a-tab-pane>
          </a-tabs>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { registerApi } from '@/api/auth'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const activeTab = ref<'login' | 'register'>('login')
const submitting = ref(false)

const loginForm = reactive({
  username: '',
  password: '',
})

const registerForm = reactive({
  username: '',
  nickname: '',
  password: '',
})

function fillDefaultAdmin() {
  loginForm.username = 'admin'
  loginForm.password = 'Admin@123456'
}

async function handleLogin() {
  submitting.value = true
  try {
    await userStore.login({
      username: loginForm.username.trim(),
      password: loginForm.password,
    })
    Message.success('登录成功，正在载入工作台')
    const redirect = (route.query.redirect as string | undefined) || '/'
    await router.replace(redirect)
  } finally {
    submitting.value = false
  }
}

async function handleRegister() {
  submitting.value = true
  try {
    await registerApi({
      username: registerForm.username.trim(),
      nickname: registerForm.nickname.trim(),
      password: registerForm.password,
    })
    Message.success('注册成功，请使用新账号登录')
    loginForm.username = registerForm.username.trim()
    loginForm.password = ''
    activeTab.value = 'login'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  background-color: var(--kami-parchment);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 24px;
}

.login-grid {
  width: 100%;
  max-width: 1060px;
  display: grid;
  grid-template-columns: 1.15fr 0.85fr;
  gap: 56px;
  align-items: center;
}

.login-editorial {
  display: flex;
  flex-direction: column;
  gap: 36px;
}

.seal-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;
}

.seal-mark {
  width: 34px;
  height: 34px;
  border-radius: 6px;
  background-color: var(--kami-brand);
  color: var(--kami-ivory);
  font-family: var(--kami-serif);
  font-size: 17px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.seal-label {
  font-size: 11.5px;
  letter-spacing: 0.12em;
  color: var(--kami-stone);
  font-weight: 500;
}

.editorial-title {
  margin-bottom: 14px;
}

.editorial-lead {
  margin: 0;
  color: var(--kami-olive);
  font-size: 15px;
  line-height: 1.7;
  max-width: 500px;
}

.editorial-specs {
  display: flex;
  flex-direction: column;
  gap: 20px;
  border-top: 1px solid var(--kami-border);
  padding-top: 24px;
}

.spec-row {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.spec-index {
  font-family: var(--kami-serif);
  font-size: 14px;
  color: var(--kami-brand);
  font-variant-numeric: tabular-nums;
  padding-top: 2px;
}

.spec-title {
  font-family: var(--kami-serif);
  font-size: 15px;
  font-weight: 500;
  color: var(--kami-ink);
  margin-bottom: 2px;
}

.login-card {
  padding: 28px 32px;
}

.auth-form {
  margin-top: 16px;
}

.submit-btn {
  margin-top: 8px;
}

.demo-callout {
  margin-top: 22px;
  padding: 14px 16px;
  background-color: var(--kami-parchment);
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.demo-title {
  font-size: 12.5px;
  color: var(--kami-ink-secondary);
  margin-bottom: 4px;
}

.register-tip {
  margin-top: 16px;
  line-height: 1.6;
}

@media (max-width: 880px) {
  .login-grid {
    grid-template-columns: 1fr;
    gap: 28px;
    max-width: 460px;
  }
  .editorial-specs {
    display: none;
  }
}
</style>
