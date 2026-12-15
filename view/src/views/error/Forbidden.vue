<template>
  <div class="error-page">
    <div class="kami-panel error-card">
      <div class="error-code">403</div>
      <h1 class="kami-h1">当前角色无权访问</h1>
      <p class="kami-subtext">如需访问该模块，请联系超级管理员在「角色管理」中分配对应的菜单与 API 权限。</p>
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
