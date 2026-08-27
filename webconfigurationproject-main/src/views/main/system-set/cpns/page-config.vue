<template>
  <div class="page-config">
    <el-form :model="formData" :label-width="200" :rules="rules" ref="formRef">
      <el-form-item label="四画面大屏刷新时间(分钟)" prop="refreshTime">
        <el-input-number
          :min="10"
          :precision="0"
          v-model="formData.refreshTime"
        />
      </el-form-item>
      <el-form-item label="播放延迟(秒)" prop="playDelay">
        <el-input-number :min="0" :precision="0" v-model="formData.playDelay" />
      </el-form-item>
      <el-form-item label="跟机大屏码流" prop="genjiStream">
        <el-select v-model="formData.genjiStream">
          <el-option label="主码流" value="main" />
          <el-option label="辅码流" value="sub" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">确定</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import local from '@/utils/cache'

const formRef = ref()
const formData = ref({
  refreshTime: 30,
  playDelay: 2,
  genjiStream: 'main'
})
const rules = {
  refreshTime: [
    {
      required: true,
      message: '刷新时间不能为空',
      trigger: 'blur'
    }
  ],
  playDelay: [
    {
      required: true,
      message: '播放延迟不能为空',
      trigger: 'blur'
    }
  ],
  genjiStream: [
    {
      required: true,
      message: '跟机大屏码流不能为空',
      trigger: 'blur'
    }
  ]
}

//获取设置
const getData = async () => {
  formData.value.refreshTime = local.getCache('refresh-time') ?? 30
  formData.value.playDelay = local.getCache('play-delay') ?? 2
  formData.value.genjiStream = local.getCache('genji-stream') ?? 'main'
}
getData()

//提交
const submit = () => {
  formRef.value.validate((valid: boolean) => {
    if (valid) {
      local.setCache('refresh-time', formData.value.refreshTime)
      local.setCache('play-delay', formData.value.playDelay)
      local.setCache('genji-stream', formData.value.genjiStream)
      ElMessage.success('保存成功')
      getData()
    }
  })
}
</script>
