<template>
  <div class="my-upload">
    <div class="upload-item" v-for="(item, index) in modelValue" :key="index">
      <el-image
        class="item-image"
        fit="cover"
        :src="imgBaseUrl + item"
      ></el-image>
      <div class="item-mask">
        <el-icon class="item-icon" @click.stop="handlePreview(index)">
          <ZoomIn />
        </el-icon>
        <el-icon class="item-icon ml" @click.stop="handleRemove(index)">
          <Delete />
        </el-icon>
      </div>
    </div>
    <el-upload
      :show-file-list="false"
      :action="action"
      :headers="headers"
      :accept="accept"
      :before-upload="handleBeforeUpload"
      :name="name"
      :limit="limit"
      :on-exceed="handleExceed"
      list-type="picture-card"
      :on-success="handleSuccess"
      :disabled="disabled"
    >
      <img src="../img/pop_pic.png" />
    </el-upload>
  </div>
  <el-image-viewer
    v-if="viewerVisible"
    :url-list="viewerUrlList"
    :initial-index="viewerInitialIndex"
    hide-on-click-modal
    teleported
    @close="viewerClose"
  />
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { UploadProps } from 'element-plus'
import { ElMessage } from 'element-plus'

const emit = defineEmits(['update:modelValue', 'change'])
const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  },
  action: {
    type: String,
    required: true
  },
  imgBaseUrl: {
    type: String,
    required: true
  },
  headers: {
    type: Object
  },
  limit: {
    type: Number
  },
  name: {
    type: String,
    default: 'file'
  },
  disabled: {
    type: Boolean,
    default: false
  },
  beforeUpload: {
    type: Function
  },
  maxSize: {
    type: Number,
    default: 2
  }
})

const accept = '.jpg,.jpeg,.png'
const checkFile = (file: any) => {
  //限制后缀
  const fileSuffix = file.name.substring(file.name.lastIndexOf('.'))
  const whiteList = accept.split(',')
  if (!whiteList.includes(fileSuffix)) {
    ElMessage.warning('上传文件的格式只能为' + accept)
    return false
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

const handleSuccess = (res: any) => {
  emit('update:modelValue', [...props.modelValue, res.data.md5])
  emit('change', res.data.md5)
}

const handleRemove = (index: number) => {
  const filterArr = props.modelValue.filter((i, idx) => idx !== index)
  emit('update:modelValue', filterArr)
}

const handleExceed: UploadProps['onExceed'] = () => {
  ElMessage.warning('超出上传数量限制，请先删除再上传！')
}

const viewerVisible = ref(false)
const viewerUrlList = ref()
const viewerInitialIndex = ref(0)
const handlePreview = (index: number) => {
  viewerUrlList.value = props.modelValue.map((i) => props.imgBaseUrl + i)
  viewerInitialIndex.value = index
  viewerVisible.value = true
}
const viewerClose = () => {
  viewerVisible.value = false
}
</script>

<style lang="less">
.my-upload {
  .el-upload-list__item.is-success {
    .el-upload-list__item-status-label {
      display: none;
    }
  }
  .el-upload--picture-card {
    --el-upload-picture-card-size: 100px;
    border: 1px solid var(--el-border-color-darker);
  }
  .el-upload-list--picture-card {
    --el-upload-list-picture-card-size: 100px;
  }
  .el-icon--close-tip {
    display: none !important;
  }
}
</style>
<style scoped lang="less">
.my-upload {
  width: 100%;
  display: flex;
  .upload-item {
    width: 100px;
    height: 100px;
    border: 1px solid var(--el-border-color-darker);
    border-radius: 6px;
    margin: 0 8px 8px 0;
    overflow: hidden;
    position: relative;
    .item-image {
      width: 100%;
      height: 100%;
    }
    .item-mask {
      position: absolute;
      width: 100%;
      height: 100%;
      left: 0;
      top: 0;
      cursor: default;
      display: inline-flex;
      justify-content: center;
      align-items: center;
      color: #fff;
      opacity: 0;
      font-size: 20px;
      background-color: var(--el-overlay-color-lighter);
      transition: opacity var(--el-transition-duration);
      .item-icon {
        cursor: pointer;
      }
    }
    .item-mask:hover {
      opacity: 1;
    }
  }
  .ml {
    margin-left: 16px;
  }
}
</style>
