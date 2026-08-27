<template>
  <div class="login-panel">
    <img class="panel-left" src="@/assets/img/login/login-bg.png" />
    <div class="panel-right">
      <div class="title">Web组态式AI智能监控系统</div>
      <login-account ref="accountRef" @login="handleLogin"></login-account>
      <el-button
        type="primary"
        class="login-btn"
        size="large"
        @click="handleLogin"
      >
        登录
      </el-button>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, ref } from 'vue'
import LoginAccount from './login-account.vue'

export default defineComponent({
  components: {
    LoginAccount
  },
  setup() {
    const accountRef = ref<any>()
    const handleLogin = () => {
      accountRef.value?.loginAction()
    }
    return {
      accountRef,
      handleLogin
    }
  }
})
</script>

<style lang="less" scoped>
.login-panel {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  background-color: var(--el-fill-color-light);
  border-radius: 10px;
  display: flex;
  justify-content: space-between;
  overflow: hidden;

  .panel-left {
    width: 500px;
    height: 500px;
  }
  .panel-right {
    width: 500px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    padding: 50px;
    .title {
      text-align: center;
      margin-bottom: 60px;
      font-size: 30px;
      font-weight: var(--font-weight-bold);
      text-align: center;
    }
    .login-btn {
      width: 100%;
      height: 50px;
      border-radius: 5px;
      font-size: 18px;
    }
  }
}
</style>
