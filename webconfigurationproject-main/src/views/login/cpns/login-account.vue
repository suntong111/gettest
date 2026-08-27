<template>
  <div class="login-account">
    <el-form :model="account" :rules="rules" ref="formRef">
      <el-form-item prop="name">
        <el-input
          size="large"
          prefix-icon="User"
          placeholder="请输入用户名"
          v-model="account.name"
        />
      </el-form-item>
      <el-form-item prop="password" class="form-password">
        <el-input
          size="large"
          prefix-icon="Lock"
          placeholder="请输入密码"
          show-password
          v-model="account.password"
          @keyup.enter="handleLogin"
        />
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ElForm } from 'element-plus'
import { reactive, ref } from 'vue'
import localCache from '@/utils/cache'
import { rules } from '../config/account-config'
import { accountLoginRequest } from '@/api/login/login'
import { useRouter } from 'vue-router'

const emit = defineEmits(['login'])

const account = reactive({
  name: '',
  password: ''
})
const formRef = ref<InstanceType<typeof ElForm>>()

const router = useRouter()

const loginAction = () => {
  formRef.value?.validate(async (valid) => {
    if (valid) {
      const loginResult = await accountLoginRequest(account)
      const { token, userId, username, rolename, roleId, rightId } = loginResult
      localCache.setCache('token', token)
      const userInfo = {
        userId,
        username,
        rolename,
        roleId,
        rightId: rightId ?? []
      }
      localCache.setCache('userInfo', userInfo)
      router.push('/screen')
    }
  })
}

const handleLogin = () => {
  emit('login')
}

defineExpose({
  loginAction
})
</script>

<style lang="less">
.login-account {
  .form-password {
    margin-top: 20px;
  }
}
</style>
