<template>
  <div class="my-upload-file">
    <el-upload
      :action="action"
      :headers="headers"
      :accept="accept"
      :before-upload="beforeUpload"
      :name="name"
      :show-file-list="false"
      :on-success="handleSuccess"
      :on-error="handleError"
    >
      <slot>
        <el-button>批量导入</el-button>
      </slot>
    </el-upload>
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'
import { UploadProps } from 'element-plus'
import { ElMessage } from 'element-plus'
import localCache from '@/utils/cache'

export default defineComponent({
  name: 'MyUploadOne',
  props: {
    action: {
      type: String,
      require: true
    },
    name: {
      type: String,
      default: 'file'
    },
    accept: {
      type: String,
      default: '.jpg,.jpeg,.png'
    }
  },
  emits: ['on-success', 'on-error'],
  setup(props, { emit }) {
    const headers = {
      token: localCache.getCache('token')
    }

    const beforeUpload = (file: any) => {
      //限制格式
      if (props.accept) {
        const fileSuffix = file.name.substring(file.name.lastIndexOf('.'))
        const whiteList = props.accept.split(',')
        if (!whiteList.includes(fileSuffix)) {
          ElMessage.warning('上传文件的格式只能为' + props.accept)
          return false
        }
      }
      //限制大小
      const fileSize = file.size / 1024 / 1024
      if (fileSize > 2) {
        ElMessage.warning('上传文件的大小不能超过2MB')
        return false
      }
    }

    const handleSuccess: UploadProps['onSuccess'] = (res) => {
      emit('on-success', res)
    }

    const handleError: UploadProps['onError'] = (res) => {
      emit('on-error', res)
    }

    return {
      handleSuccess,
      beforeUpload,
      headers,
      handleError
    }
  }
})
</script>

<style lang="less" scoped>
.my-upload-file {
  display: inline-block;
}
</style>
