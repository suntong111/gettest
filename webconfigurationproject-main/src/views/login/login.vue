<template>
  <div class="login">
    <LoginPanel></LoginPanel>
  </div>
</template>

<script lang="ts" setup>
import LoginPanel from './cpns/login-panel.vue'
</script>

<style lang="less" scoped>
.login {
  position: relative;
  background-color: var(--el-bg-color-page);
}

@media screen and (min-width: 1025px) {
  .login {
    width: 100%;
    height: 100%;
    overflow: hidden;
  }
}

@media screen and (max-width: 1024px) {
  .login {
    width: 1920px;
    height: 1080px;
  }
}
</style>
