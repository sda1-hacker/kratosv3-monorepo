<template>
  <div class="login-page">
    <div class="login-grid">
      <!-- 左侧视觉插画与精简品牌介绍 -->
      <section class="login-editorial">
        <div class="editorial-top">
          <div class="seal-row">
            <span class="seal-mark">紙</span>
            <span class="seal-label">ENTERPRISE WORKSPACE</span>
          </div>
          <h1 class="kami-display editorial-title">
            {{ appTitle }}
          </h1>
          <p class="editorial-lead">
            秩序、清晰、高效协作的数字化工作空间。
          </p>
        </div>

        <figure class="editorial-visual" aria-hidden="true">
          <svg
            class="editorial-svg"
            viewBox="0 0 520 340"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <defs>
              <linearGradient id="kami-paper-top" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stop-color="#FAF9F5" />
                <stop offset="100%" stop-color="#F0EEE6" />
              </linearGradient>
              <linearGradient id="kami-washi" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0%" stop-color="#FAF9F5" stop-opacity="0.88" />
                <stop offset="100%" stop-color="#F0EEE6" stop-opacity="0.62" />
              </linearGradient>
              <linearGradient id="kami-indigo" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="#2D5A8A" />
                <stop offset="100%" stop-color="#1B365D" />
              </linearGradient>
              <filter id="kami-soft-shadow" x="-15%" y="-15%" width="130%" height="145%">
                <feDropShadow dx="0" dy="8" stdDeviation="8" flood-color="#1B365D" flood-opacity="0.06" />
              </filter>
            </defs>

            <!-- 极细制图延伸线与圆弧（直接落于页面宣纸底色，无突兀边框） -->
            <g stroke="#DCD9CE" stroke-width="0.9">
              <line x1="74" y1="74" x2="444" y2="274" />
              <line x1="444" y1="84" x2="78" y2="282" />
              <line x1="260" y1="24" x2="260" y2="316" stroke-dasharray="3 4" />
              <path d="M 110 112 A 76 76 0 0 1 178 66" fill="none" />
              <path d="M 360 284 A 64 64 0 0 0 418 246" fill="none" />
            </g>

            <!-- 底层大台基（与 --kami-sand / --kami-code-bg 精确同系） -->
            <g filter="url(#kami-soft-shadow)">
              <polygon points="260,108 424,202 260,296 96,202" fill="#ECEAE0" stroke="#DDDAD0" stroke-width="1" />
              <polygon points="96,202 260,296 260,304 96,210" fill="#E3E0D5" />
              <polygon points="260,296 424,202 424,210 260,304" fill="#D7D4C7" />
            </g>

            <!-- 底层嵌入式墨蓝模块（严格匹配 --kami-brand #1B365D） -->
            <polygon points="146,216 196,245 166,262 116,233" fill="url(#kami-indigo)" />
            <polygon points="268,256 330,292 296,312 234,276" fill="url(#kami-indigo)" />

            <!-- 左中主平台与阶梯 -->
            <g filter="url(#kami-soft-shadow)">
              <polygon points="236,110 332,166 202,241 106,185" fill="url(#kami-paper-top)" stroke="#E3E0D5" stroke-width="1" />
              <polygon points="106,185 202,241 202,249 106,193" fill="#E8E6DC" />
              <polygon points="202,241 332,166 332,174 202,249" fill="#DBD8CC" />
            </g>

            <!-- 居中微缩阶梯层叠 -->
            <g>
              <polygon points="154,190 192,212 198,208 160,186" fill="#FAF9F5" stroke="#E2DFD5" stroke-width="0.7" />
              <polygon points="163,183 201,205 207,201 169,179" fill="#F5F4ED" stroke="#E2DFD5" stroke-width="0.7" />
              <polygon points="172,176 210,198 216,194 178,172" fill="#F0EEE6" stroke="#E2DFD5" stroke-width="0.7" />
              <polygon points="181,169 219,191 225,187 187,165" fill="#EBE9DF" stroke="#E2DFD5" stroke-width="0.7" />
            </g>

            <!-- 后景线框结构与墨蓝立面墙 -->
            <g>
              <polygon points="256,112 318,76 318,136 256,172" fill="none" stroke="#B7B4A8" stroke-width="1" />
              <line x1="277" y1="100" x2="277" y2="160" stroke="#CECBC0" stroke-width="0.8" />
              <line x1="298" y1="88" x2="298" y2="148" stroke="#CECBC0" stroke-width="0.8" />
              <line x1="256" y1="132" x2="318" y2="96" stroke="#CECBC0" stroke-width="0.8" />
              <line x1="256" y1="152" x2="318" y2="116" stroke="#CECBC0" stroke-width="0.8" />
              <polygon points="248,140 310,104 310,144 248,180" fill="url(#kami-indigo)" />
              <polygon points="310,104 346,125 346,165 310,144" fill="#132744" />
            </g>

            <!-- 右侧悬挑平台与立式隔板 -->
            <g filter="url(#kami-soft-shadow)">
              <polygon points="318,168 418,226 342,270 242,212" fill="url(#kami-paper-top)" stroke="#E3E0D5" stroke-width="1" />
              <polygon points="242,212 342,270 342,277 242,219" fill="#E8E6DC" />
              <polygon points="342,270 418,226 418,233 342,277" fill="#D8D5C9" />

              <polygon points="330,96 388,130 388,216 330,182" fill="#FAF9F5" stroke="#E3E0D5" stroke-width="1" />
              <polygon points="366,110 394,126 394,188 366,172" fill="url(#kami-indigo)" />
              <polygon points="384,180 412,196 412,240 384,224" fill="url(#kami-indigo)" />

              <polygon points="338,146 374,167 352,180 316,159" fill="#FAF9F5" stroke="#E3E0D5" stroke-width="0.9" />
              <polygon points="338,170 374,191 352,204 316,183" fill="#F0EEE6" stroke="#E3E0D5" stroke-width="0.9" />
            </g>

            <!-- 左上两层轻透和纸卡片 -->
            <g filter="url(#kami-soft-shadow)">
              <polygon points="204,94 276,136 198,181 126,139" fill="url(#kami-washi)" stroke="#E5E3D8" stroke-width="1" />
              <polygon points="212,60 284,102 206,147 134,105" fill="url(#kami-washi)" stroke="#E5E3D8" stroke-width="1" />
            </g>

            <!-- 准星与浅墨蓝/印泥焦点 -->
            <g>
              <line x1="296" y1="219" x2="366" y2="219" stroke="#C5C2B6" stroke-width="0.8" />
              <line x1="331" y1="197" x2="331" y2="241" stroke="#C5C2B6" stroke-width="0.8" />
              <circle cx="331" cy="219" r="14" stroke="#D7D4C8" stroke-width="0.8" stroke-dasharray="2 3" />
              <circle cx="331" cy="219" r="6" fill="#1B365D" />
              <circle cx="331" cy="219" r="2" fill="#FAF9F5" />
            </g>
          </svg>
        </figure>
      </section>

      <!-- 右侧象牙白静谧登录 / 注册卡片 -->
      <section class="login-card-wrap">
        <div class="kami-panel login-card">
          <a-tabs v-model:active-key="activeTab" size="large" class="auth-tabs">
            <a-tab-pane key="login" title="账号登录">
              <div class="tab-body">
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

                  <a-form-item
                    v-if="captchaEnabled"
                    field="captchaCode"
                    label="验证码"
                    :validate-trigger="['blur']"
                    :rules="[
                      { required: true, message: '请输入 4 位数字验证码' },
                      { match: /^\d{4}$/, message: '请输入 4 位数字验证码' },
                    ]"
                  >
                    <div class="captcha-row">
                      <a-input
                        v-model="loginForm.captchaCode"
                        placeholder="4 位数字"
                        size="large"
                        :max-length="4"
                        allow-clear
                      >
                        <template #prefix><icon-safe /></template>
                      </a-input>
                      <button
                        type="button"
                        class="captcha-img-btn"
                        title="点击刷新验证码"
                        :disabled="captchaLoading"
                        @click="refreshCaptcha"
                      >
                        <img
                          v-if="captchaPic"
                          :src="captchaPic"
                          alt="图形验证码"
                          class="captcha-img"
                        />
                        <span v-else class="kami-meta">加载中…</span>
                      </button>
                    </div>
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
                    <div class="demo-title">默认管理员账号</div>
                    <div class="kami-meta">
                      账号 <code class="kami-code">admin</code> · 密码 <code class="kami-code">Admin@123456</code>
                    </div>
                  </div>
                  <a-button type="secondary" size="small" @click="fillDefaultAdmin">
                    一键填入
                  </a-button>
                </div>
              </div>
            </a-tab-pane>

            <a-tab-pane key="register" title="新用户注册">
              <div class="tab-body">
                <a-form
                  ref="registerFormRef"
                  :model="registerForm"
                  layout="vertical"
                  class="auth-form"
                  @submit-success="handleRegister"
                >
                  <a-form-item
                    field="username"
                    label="用户名"
                    :validate-trigger="['blur']"
                    :rules="[
                      { required: true, message: '请输入用户名' },
                      {
                        match: /^[a-zA-Z0-9_-]{3,32}$/,
                        message: '需为 3-32 位字母、数字、下划线或短横线',
                      },
                    ]"
                  >
                    <a-input
                      v-model="registerForm.username"
                      :max-length="32"
                      placeholder="3-32 位字母、数字、下划线或短横线"
                      size="large"
                      allow-clear
                    />
                  </a-form-item>

                  <a-form-item
                    field="nickname"
                    label="昵称 / 姓名"
                    :validate-trigger="['blur']"
                    :rules="[
                      { required: true, message: '请输入昵称或姓名' },
                      { validator: validateNickname },
                      { maxLength: 32, message: '昵称 / 姓名不能超过 32 个字符' },
                    ]"
                  >
                    <a-input
                      v-model="registerForm.nickname"
                      :max-length="32"
                      placeholder="请输入昵称或真实姓名（最多 32 字）"
                      size="large"
                      allow-clear
                    />
                  </a-form-item>

                  <a-form-item
                    field="password"
                    label="密码"
                    :validate-trigger="['blur']"
                    :rules="[
                      { required: true, message: '请输入密码' },
                      { minLength: 6, message: '密码至少 6 位' },
                      { maxLength: 64, message: '密码不能超过 64 位' },
                    ]"
                  >
                    <a-input-password
                      v-model="registerForm.password"
                      :max-length="64"
                      placeholder="请输入 6-64 位密码"
                      size="large"
                      allow-clear
                      @input="handleRegisterPasswordInput"
                    />
                  </a-form-item>

                  <a-form-item
                    field="confirmPassword"
                    label="确认密码"
                    :validate-trigger="['blur']"
                    :rules="[
                      { required: true, message: '请再次输入密码' },
                      { validator: validateConfirmPassword },
                    ]"
                  >
                    <a-input-password
                      v-model="registerForm.confirmPassword"
                      :max-length="64"
                      placeholder="请再次输入密码"
                      size="large"
                      allow-clear
                    />
                  </a-form-item>

                  <a-form-item
                    v-if="captchaEnabled"
                    field="captchaCode"
                    label="验证码"
                    :validate-trigger="['blur']"
                    :rules="[
                      { required: true, message: '请输入 4 位数字验证码' },
                      { match: /^\d{4}$/, message: '请输入 4 位数字验证码' },
                    ]"
                  >
                    <div class="captcha-row">
                      <a-input
                        v-model="registerForm.captchaCode"
                        placeholder="4 位数字"
                        size="large"
                        :max-length="4"
                        allow-clear
                      >
                        <template #prefix><icon-safe /></template>
                      </a-input>
                      <button
                        type="button"
                        class="captcha-img-btn"
                        title="点击刷新验证码"
                        :disabled="captchaLoading"
                        @click="refreshCaptcha"
                      >
                        <img
                          v-if="captchaPic"
                          :src="captchaPic"
                          alt="图形验证码"
                          class="captcha-img"
                        />
                        <span v-else class="kami-meta">加载中…</span>
                      </button>
                    </div>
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
                  新注册账号默认无管理权限，需由管理员分配角色后使用。
                </p>
              </div>
            </a-tab-pane>
          </a-tabs>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import type { FormInstance } from '@arco-design/web-vue'
import { getCaptchaApi, registerApi } from '@/api/auth'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const appTitle = import.meta.env.VITE_APP_TITLE || '企业管理平台'
const activeTab = ref<'login' | 'register'>('login')
const registerFormRef = ref<FormInstance>()
const submitting = ref(false)
const captchaEnabled = ref(true)
const captchaLoading = ref(false)
const captchaId = ref('')
const captchaPic = ref('')

const loginForm = reactive({
  username: '',
  password: '',
  captchaCode: '',
})

const registerForm = reactive({
  username: '',
  nickname: '',
  password: '',
  confirmPassword: '',
  captchaCode: '',
})

function validateNickname(value: string | undefined, cb: (error?: string) => void) {
  if (!value || !value.trim()) {
    cb('请输入昵称或姓名')
    return
  }
  cb()
}

function validateConfirmPassword(value: string | undefined, cb: (error?: string) => void) {
  if (value && value !== registerForm.password) {
    cb('两次输入的密码不一致')
    return
  }
  cb()
}

function handleRegisterPasswordInput() {
  if (registerForm.confirmPassword) {
    void registerFormRef.value?.validateField('confirmPassword')
  }
}

let captchaReqSeq = 0

async function refreshCaptcha() {
  const seq = ++captchaReqSeq
  captchaLoading.value = true
  try {
    const res = await getCaptchaApi()
    if (seq !== captchaReqSeq) return
    captchaEnabled.value = Boolean(res.enabled)
    captchaId.value = res.captchaId || ''
    captchaPic.value = res.picBase64 || ''
  } catch {
    if (seq !== captchaReqSeq) return
    captchaPic.value = ''
  } finally {
    if (seq === captchaReqSeq) {
      captchaLoading.value = false
    }
  }
}

function resolveSafeRedirect(raw: unknown): string {
  if (typeof raw !== 'string' || !raw.startsWith('/') || raw.startsWith('//')) {
    return '/'
  }
  const pathOnly = raw.split('?')[0]?.split('#')[0] || ''
  if (pathOnly === '/login' || pathOnly === '/403' || pathOnly === '/404') {
    return '/'
  }
  return raw
}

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
      captchaId: captchaEnabled.value ? captchaId.value : undefined,
      captchaCode: captchaEnabled.value ? loginForm.captchaCode.trim() : undefined,
    })
    const redirect = resolveSafeRedirect(route.query.redirect)
    await router.replace(redirect)
    if (router.currentRoute.value.path !== '/login') {
      Message.success('登录成功，正在载入工作台')
    }
  } catch {
    // 验证码为一次性消费，登录失败后自动刷新换图
    if (captchaEnabled.value) {
      loginForm.captchaCode = ''
      void refreshCaptcha()
    }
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
      captchaId: captchaEnabled.value ? captchaId.value : undefined,
      captchaCode: captchaEnabled.value ? registerForm.captchaCode.trim() : undefined,
    })
    Message.success('注册成功，请使用新账号登录')
    const registeredUsername = registerForm.username.trim()
    loginForm.username = registeredUsername
    loginForm.password = ''
    loginForm.captchaCode = ''
    registerForm.username = ''
    registerForm.nickname = ''
    registerForm.password = ''
    registerForm.confirmPassword = ''
    registerForm.captchaCode = ''
    registerFormRef.value?.clearValidate()
    // 切换至登录 Tab 会自动触发 watch(activeTab) 刷新一次验证码，无需重复请求
    activeTab.value = 'login'
  } catch {
    if (captchaEnabled.value) {
      registerForm.captchaCode = ''
      void refreshCaptcha()
    }
  } finally {
    submitting.value = false
  }
}

watch(activeTab, () => {
  loginForm.captchaCode = ''
  registerForm.captchaCode = ''
  if (captchaEnabled.value) {
    void refreshCaptcha()
  }
})

onMounted(() => {
  void refreshCaptcha()
})
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  background-color: var(--kami-parchment);
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: clamp(48px, 11vh, 116px) 24px 48px;
  scrollbar-gutter: stable;
}

.login-grid {
  width: 100%;
  max-width: 1060px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 440px;
  gap: 56px;
  align-items: start;
}

.login-editorial {
  min-width: 0;
  padding-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.seal-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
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
  margin-bottom: 10px;
}

.editorial-lead {
  margin: 0;
  color: var(--kami-olive);
  font-size: 15px;
  line-height: 1.65;
  max-width: 440px;
}

.editorial-visual {
  margin: 0;
  width: 100%;
  max-width: 520px;
  aspect-ratio: 520 / 340;
  background-color: transparent;
}

.editorial-svg {
  width: 100%;
  height: 100%;
  display: block;
}

.login-card-wrap {
  width: 100%;
  min-width: 0;
}

.login-card {
  width: 100%;
  box-sizing: border-box;
  padding: 24px 32px 26px;
}

/* 顶部锚定布局下，登录/注册各自贴合内容自然高度，切换时整页与卡片顶部 0 位移、登录底部无冗余空白 */
.tab-body {
  display: flex;
  flex-direction: column;
}

.auth-form {
  margin-top: 12px;
}

/* 锁定每个表单项的间距与错误槽位，避免输入/校验时表单高度抖动 */
.auth-form :deep(.arco-form-item-layout-vertical > .arco-form-item-label-col) {
  margin-bottom: 4px;
  line-height: 20px;
}

.auth-form :deep(.arco-form-item),
.auth-form :deep(.arco-form-item.arco-form-item-error),
.auth-form :deep(.arco-form-item.arco-form-item-has-help) {
  margin-bottom: 20px;
}

.auth-form :deep(.arco-form-item-wrapper-col) {
  position: relative;
}

.auth-form :deep(.arco-form-item-message) {
  position: absolute;
  top: 100%;
  left: 0;
  width: 100%;
  margin-top: 2px;
  line-height: 16px;
  min-height: 16px;
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.submit-btn {
  margin-top: 2px;
}

.captcha-row {
  width: 100%;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 10px;
}

/* 锁定验证码输入框伸缩边界，避免输入时出现清除图标撑宽整张表单 */
.captcha-row :deep(.arco-input-wrapper) {
  flex: 1;
  width: 0;
  min-width: 0;
}

.captcha-img-btn {
  flex-shrink: 0;
  width: 122px;
  height: 36px;
  padding: 0;
  border: 1px solid var(--kami-border);
  border-radius: 6px;
  background-color: var(--kami-code-bg);
  cursor: pointer;
  overflow: hidden;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: border-color 0.15s ease, opacity 0.15s ease;
}

.captcha-img-btn:hover {
  border-color: var(--kami-brand);
}

.captcha-img-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.captcha-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
  /* 将验证码 PNG 纯白底色自然正片叠底融入 Kami 暖纸底色，避免刺眼白块 */
  mix-blend-mode: multiply;
}

.demo-callout {
  margin-top: 20px;
  padding: 12px 16px;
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
  margin-bottom: 3px;
}

.register-tip {
  margin: 14px 0 0;
  line-height: 1.5;
}

@media (max-width: 880px) {
  .login-page {
    padding-top: 36px;
  }
  .login-grid {
    grid-template-columns: 1fr;
    gap: 24px;
    max-width: 440px;
  }
  .login-editorial {
    padding-top: 0;
  }
  .editorial-visual {
    display: none;
  }
}
</style>
