<template>
  <screen-card :title="title">
    <div class="alarm">
      <div class="header-item">
        <div>报警类型</div>
        <div>报警设备</div>
        <div>报警时间</div>
        <div>处理结果</div>
      </div>
      <div class="list-container">
        <div
          class="text-item"
          v-for="(i, index) in tableList"
          :key="i.uuid"
          @dblclick.stop="toPreview(i)"
          :class="{ 'highlight-animation': highlightTimer && index === 0 }"
          title="双击查看详情"
        >
          <div>{{ i.jobType }}</div>
          <div>{{ i.deviceName }}</div>
          <div>{{ i.createTime }}</div>
          <div class="success" v-if="i.confirm === 'yes'">已处理</div>
          <div class="warning" v-else-if="i.confirm === 'no'">未处理</div>
          <div v-else-if="i.confirm === 'false'">误报</div>
          <div v-else>-</div>
        </div>
      </div>
    </div>
    <preview-img
      ref="previewImgRef"
      :data="previewImgData"
      @confirm-success="getData"
    ></preview-img>
  </screen-card>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { list as alarmListRequest } from '@/api/main/alarm-query/alarm-query'
import PreviewImg from './cpns/preview-img.vue'
import { createSocket } from '@/utils/socket'
import alarmBeep from '@/assets/audio/alarm-beep.ogg'

const props = defineProps({
  item: {
    type: Object,
    default() {
      return {}
    }
  }
})
const title = computed(() => {
  return props.item.configMap.title.value
})

const tableList = ref([])
let alarmAudio = null
const highlightTimer = ref(null)

const playAlarmAudio = () => {
  if (!alarmAudio) return
  if (!alarmAudio.paused) {
    alarmAudio.pause()
  }
  alarmAudio.currentTime = 0
  void alarmAudio.play().catch(() => undefined)
}

const getData = async ({ highlightFirst = false } = {}) => {
  const params = {
    page: 1,
    pageSize: 5
  }
  const { taskDataList } = await alarmListRequest(params)
  tableList.value = taskDataList ?? []

  if (highlightFirst && tableList.value.length > 0) {
    resetHighlightTimer()
  } else {
    clearHighlightTimer()
  }
}

const previewImgData = ref({})
const previewImgRef = ref()
const toPreview = (data) => {
  previewImgData.value = data
  previewImgRef.value.visible = true
}

//连接ws
const socket = createSocket()
const handleSocketMessage = ({ wst }) => {
  if (wst !== 'border') return
  playAlarmAudio()
  getData({ highlightFirst: true })
}
socket.receive(handleSocketMessage)

onMounted(() => {
  alarmAudio = new Audio(alarmBeep)
  alarmAudio.preload = 'auto'
  getData()
})

onUnmounted(() => {
  socket.removeReceiveCallback(handleSocketMessage)
  clearHighlightTimer()
  if (alarmAudio) {
    alarmAudio.pause()
    alarmAudio.currentTime = 0
    alarmAudio = null
  }
})

const clearHighlightTimer = () => {
  if (highlightTimer.value) {
    clearTimeout(highlightTimer.value)
    highlightTimer.value = null
  }
}

const resetHighlightTimer = () => {
  clearHighlightTimer()
  highlightTimer.value = setTimeout(() => {
    highlightTimer.value = null
  }, 6000)
}
</script>
<script>
export default {
  name: 'MyAlarm'
}
</script>

<style lang="less" scoped>
.alarm {
  height: 100%;
  display: flex;
  flex-direction: column;
  font-size: 20px;
  overflow: hidden;
  .header-item {
    display: flex;
    padding: 16px 20px;
    background: rgba(10, 40, 80, 0.9);
    font-weight: bold;
    div:nth-child(1) {
      min-width: 100px;
      flex: 1;
    }
    div:nth-child(2) {
      min-width: 100px;
      flex: 1;
    }
    div:nth-child(3) {
      min-width: 200px;
      flex: 1;
    }
    div:nth-child(4) {
      width: 80px;
    }
  }

  .list-container {
    flex: 1;
    display: flex;
    flex-direction: column;
    .text-item {
      flex: 1;
      display: flex;
      align-items: center;
      cursor: pointer;
      border: 2px solid transparent;
      padding: 16px 20px;
      transition: background 0.2s ease;
      &:nth-child(odd) {
        background: rgba(10, 42, 74, 0.8);
      }
      &:nth-child(even) {
        background: rgba(12, 54, 94, 0.8);
      }
      // 鼠标悬停高亮效果
      &:hover {
        background: rgba(20, 70, 120, 0.9) !important;
      }
      div {
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;

        &:nth-child(1) {
          flex: 1;
          min-width: 100px;
          color: var(--el-color-warning);
        }
        &:nth-child(2) {
          flex: 1;
          min-width: 100px;
        }
        &:nth-child(3) {
          flex: 1;
          min-width: 200px;
        }
        &:nth-child(4) {
          width: 80px;
        }
      }
      .success {
        color: var(--el-color-success);
      }
      .warning {
        color: var(--el-color-warning);
      }
    }
  }
  @keyframes flash {
    0% {
      background-color: rgba(255, 0, 0, 0.2);
    }
    50% {
      background-color: rgba(255, 0, 0, 0.8);
    }
    100% {
      background-color: rgba(255, 0, 0, 0.2);
    }
  }
  .highlight-animation {
    animation: flash 1s infinite;
  }
}
</style>
