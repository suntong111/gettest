<template>
  <el-dialog
    class="preview-img"
    title="预览"
    v-model="visible"
    width="35%"
    @opened="opened"
    @close="close"
    :append-to-body="true"
  >
    <div class="content">
      <div class="content-img">
        <img class="img" :src="BASE_URL + data.md5" />
        <el-tooltip
          :visible="tooltipVisible"
          placement="top"
          v-for="(item, index) in area"
          :key="index"
          :content="item.class"
        >
          <div
            :style="{
              border: '1px solid red',
              position: 'absolute',
              width: item.w * 100 + '%',
              height: item.h * 100 + '%',
              left: item.x * 100 + '%',
              top: item.y * 100 + '%'
            }"
          ></div>
        </el-tooltip>
      </div>
      <div class="content-footer">
        <el-button
          class="btn"
          type="primary"
          v-if="data.confirm !== 'yes'"
          @click="openAlarmDialog('confirm')"
          >处理</el-button
        >
        <el-button
          class="btn"
          type="primary"
          v-if="data.confirm !== 'no'"
          @click="openAlarmDialog('recover')"
          >恢复</el-button
        >
        <el-button
          class="btn"
          type="primary"
          v-if="data.confirm !== 'false'"
          @click="openAlarmDialog('false')"
          >误报</el-button
        >
      </div>
    </div>
  </el-dialog>
  <HandleAlarm
    ref="handleAlarmRef"
    :data="data"
    :confirm-type="currentConfirmType"
    @success="handleSuccess"
  />
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import { getClass } from '@/utils'
import { BASE_URL } from '@/api/request/config'
import HandleAlarm from './handle-alarm/handle-alarm.vue'

const props = defineProps({
  data: {
    type: Object,
    required: true
  }
})
const emit = defineEmits(['confirm-success'])

const visible = ref(false)
const area = computed(() => {
  return props.data.detBox
    ? props.data.detBox.map((i: any) => {
        return {
          ...i,
          class: getClass(props.data.jobType, props.data.content)
        }
      })
    : []
})

const tooltipVisible = ref(false)
const opened = () => {
  tooltipVisible.value = true
}
const close = () => {
  tooltipVisible.value = false
}

const handleAlarmRef = ref()
const currentConfirmType = ref('confirm')

const openAlarmDialog = (type: string) => {
  currentConfirmType.value = type
  handleAlarmRef.value.visible = true
}

const handleSuccess = () => {
  emit('confirm-success')
  visible.value = false
}

defineExpose({
  visible
})
</script>

<style lang="less" scoped>
.preview-img {
  .content {
    overflow: hidden;
    .content-img {
      position: relative;
      .img {
        width: 100%;
      }
    }
    .content-footer {
      margin-top: 10px;
      display: flex;
      .btn {
        flex: 1;
        height: 40px;
      }
    }
  }
}
</style>
