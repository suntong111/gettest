<template>
  <el-input
    :model-value="modelValue"
    placeholder="请输入图片链接"
    @input="handleInput"
  >
    <template #append>
      <el-upload
        :action="uploadApi"
        :headers="headers"
        :show-file-list="false"
        name="uploadfile"
        :data="uploadData"
        :on-success="handleSuccess"
        :before-upload="beforeUpload"
      >
        <el-button>上传</el-button>
      </el-upload>
    </template>
  </el-input>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { BASE_URL } from '@/api/request/config'
import localCache from '@/utils/cache'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['update:model-value'])

const headers = ref({
  token: localCache.getCache('token')
})
const uploadData = ref({
  filename: ''
})

const uploadApi = computed(() => BASE_URL + '/webMims/upload')

const handleInput = (val) => {
  emit('update:model-value', val)
}

const handleSuccess = (res) => {
  emit('update:model-value', res.data)
  uploadData.value.filename = ''
}

const beforeUpload = (file) => {
  uploadData.value.filename = file.name
  const isJPGPNGGIF = [
    'image/jpg',
    'image/jpeg',
    'image/png',
    'image/gif',
    'image/svg+xml'
  ].includes(file.type)
  const isLt2M = file.size / 1024 / 1024 < 10

  if (!isJPGPNGGIF) {
    ElMessage.error('上传图片只能是 JPG/PNG/GIF/SVG 格式!')
  }
  if (!isLt2M) {
    ElMessage.error('上传图片大小不能超过 2MB!')
  }
  return isJPGPNGGIF && isLt2M
}
</script>

<style lang="less" scoped>
.upload-and-input-prepend {
  width: 30px;
}
</style>
