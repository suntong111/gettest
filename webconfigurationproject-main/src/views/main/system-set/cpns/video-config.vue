<template>
  <div class="video-config">
    <el-form :model="formData" :label-width="120" :rules="rules" ref="formRef">
      <el-form-item label="最大视频数量" prop="maxVideoNum">
        <el-input-number v-model="formData.maxVideoNum" :min="1" />
      </el-form-item>
      <el-form-item label="切换时间(s)" prop="pollInterval">
        <el-input-number v-model="formData.pollInterval" :min="1" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">确定</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import {
  videoConfigRequest,
  editVideoConfigRequest
} from '@/api/main/system-set/video-config'
import { ElMessage, type FormInstance } from 'element-plus'

const formRef = ref<FormInstance>()
const formData = ref({
  maxVideoNum: 4,
  pollInterval: 1
})

const rules = {
  maxVideoNum: [
    {
      required: true,
      message: '最大视频数量不能为空',
      trigger: 'blur'
    }
  ],
  pollInterval: [
    {
      required: true,
      message: '切换时间不能为空',
      trigger: 'blur'
    }
  ]
}

const getData = async () => {
  const data = await videoConfigRequest()
  formData.value = {
    maxVideoNum: data?.maxVideoNum ?? 1,
    pollInterval: data?.pollInterval ?? 1
  }
}
getData()

const submit = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  const params = {
    ...formData.value
  }

  editVideoConfigRequest(params).then(() => {
    ElMessage.success('保存成功')
    getData()
  })
}
</script>
