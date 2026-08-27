<template>
  <div class="my-upload-file">
    <el-upload
      :action="action"
      :headers="headers"
      :accept="accept"
      :before-upload="handleBeforeUpload"
      :name="name"
      :data="data"
      :show-file-list="false"
      :multiple="multiple"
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

export default defineComponent({
  name: 'MyUploadOne',
  props: {
    action: {
      type: String,
      required: true
    },
    name: {
      type: String,
      default: 'file'
    },
    accept: {
      type: String,
      default: ''
    },
    data: {
      type: Object
    },
    beforeUpload: {
      type: Function
    },
    maxSize: {
      type: Number,
      default: 2
    },
    multiple: {
      type: Boolean,
      default: false
    }
  },
  emits: ['on-success', 'on-error'],
  setup(props, { emit }) {
    const headers = {
      token: ''
    }

    const checkFile = (file: any) => {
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
      if (fileSize > props.maxSize) {
        ElMessage.warning('上传文件的大小不能超过' + props.maxSize + 'MB')
        return false
      }
      return true
    }
    const handleBeforeUpload = (file: any) => {
      //校验文件
      if (!checkFile(file)) return false
      //执行beforeUpload
      if (props.beforeUpload) {
        return props.beforeUpload(file)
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
      handleBeforeUpload,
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
