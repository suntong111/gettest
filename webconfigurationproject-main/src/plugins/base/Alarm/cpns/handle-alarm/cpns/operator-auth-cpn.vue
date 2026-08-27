<template>
  <div class="operator-auth-cpn">
    <el-form ref="formRef" :model="formData" :rules="rules" label-width="100px">
      <el-form-item label="账号" prop="name">
        <el-input v-model="formData.name" placeholder="请输入操作人账号" />
      </el-form-item>
      <el-form-item label="密码" prop="password">
        <el-input
          v-model="formData.password"
          type="password"
          show-password
          placeholder="请输入操作人密码"
          @keyup.enter="submit"
        />
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { reactive, ref } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { accountLoginRequest } from '@/api/login/login'

const emit = defineEmits(['verified'])

const formRef = ref<FormInstance>()
const formData = reactive({
  name: '',
  password: ''
})

const rules: FormRules = {
  name: [{ required: true, message: '请输入账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

const submit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  const loginResult = await accountLoginRequest({
    name: formData.name,
    password: formData.password
  })
  const rightIds = loginResult?.rightId ?? []
  if (!rightIds.includes('900')) {
    ElMessage.error('该账号没有报警处理权限')
    return
  }
  emit('verified', {
    username: loginResult?.username
  })
}

defineExpose({
  submit
})
</script>

<style lang="less" scoped>
.operator-auth-cpn {
  .tip {
    color: #909399;
    line-height: 1.5;
  }
}
</style>
