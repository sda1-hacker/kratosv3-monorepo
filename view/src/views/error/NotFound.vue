<template>
  <div class="error-page">
    <div class="kami-panel error-card">
      <div class="error-code">404</div>
      <h1 class="kami-h1">页面不存在或尚未授权</h1>
      <p class="kami-subtext">请确认访问路径是否正确，或返回工作台从左侧动态导航进入。</p>
      <a-button type="primary" @click="router.replace('/')">返回工作台</a-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
const router = useRouter()
</script>

<style scoped>
.error-page {
  min-height: 70vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.error-card {
  max-width: 440px;
  width: 100%;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 40px 32px;
}

.error-code {
  font-family: var(--kami-serif);
  font-size: 48px;
  color: var(--kami-brand);
  line-height: 1;
}
</style>
