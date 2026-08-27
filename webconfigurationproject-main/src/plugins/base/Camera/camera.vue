<style lang="less" scoped>
.camera {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  .title {
    .icon-wrapper {
      position: relative;

      .icon {
        width: 40px;
        height: 40px;
        object-fit: contain;
        position: relative;
        cursor: pointer;
      }

      // 水波纹容器
      .ripple {
        position: absolute;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        width: 40px;
        height: 40px;
        pointer-events: none;

        &::before,
        &::after {
          content: '';
          position: absolute;
          top: 50%;
          left: 50%;
          transform: translate(-50%, -50%);
          width: 40px;
          height: 40px;
          border: 2px solid rgba(0, 197, 255, 0.8);
          border-radius: 50%;
          animation: ripple-animation 2s ease-out infinite;
        }

        &::after {
          animation-delay: 0.6s;
        }

        .ripple-circle {
          position: absolute;
          top: 50%;
          left: 50%;
          transform: translate(-50%, -50%);
          width: 40px;
          height: 40px;
          border: 2px solid rgba(0, 197, 255, 0.8);
          border-radius: 50%;
          animation: ripple-animation 2s ease-out infinite;
          animation-delay: 1.2s;
        }
      }
    }
  }

  .camera-popover {
    width: 900px;

    .popover-video {
      height: 400px;
      position: relative;

      .video-info {
        position: absolute;
        top: 5px;
        left: 50%;
        transform: translateX(-50%);
        display: flex;
        gap: 5px;

        .info {
          background-color: rgba(0, 0, 0, 0.5);
          border-radius: 20px;
          padding: 6px 12px;
          white-space: nowrap;
        }
      }
    }
  }
}

// 水波纹动画
@keyframes ripple-animation {
  0% {
    transform: translate(-50%, -50%) scale(0.8);
    opacity: 1;
  }
  100% {
    transform: translate(-50%, -50%) scale(2);
    opacity: 0;
  }
}
</style>

<template>
  <div class="camera">
    <el-popover
      :visible="popoverVisible"
      :teleported="false"
      :show-arrow="false"
      :popper-style="{
        width: 'auto',
        backgroundColor: 'transparent',
        border: 'none',
        boxShadow: 'none'
      }"
    >
      <template #reference>
        <div class="title" :title="title">
          <div class="icon-wrapper">
            <div class="ripple">
              <div class="ripple-circle"></div>
            </div>
            <img class="icon" :src="icon" @dblclick.stop="clickVideoIcon" />
          </div>
        </div>
      </template>
      <div class="camera-popover" v-if="popoverVisible">
        <div class="popover-video">
          <player
            ref="playerRef"
            :close-icon="true"
            :full-icon="true"
            @close="closePopover"
          ></player>
          <div class="video-info">
            <div class="info">
              {{ currentDeviceData?.deviceName ?? '-' }}
            </div>
            <div class="info">
              {{
                `电池状态:${batteryData?.status || '-'}, 电量:${
                  batteryData?.dianLiang ?? '-'
                }, 电压:${batteryData?.dianYa ?? '-'}`
              }}
            </div>
          </div>
        </div>
        <ptz
          :uuid="uuid"
          :deviceList="deviceList"
          :deviceTree="deviceTree"
        ></ptz>
      </div>
    </el-popover>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
import { BASE_URL } from '@/api/request/config'
import Ptz from './cpns/ptz.vue'
import { createSocket } from '@/utils/socket'
import { useStore } from '@/store/index'
import {
  list as deviceListRequest,
  batteryDetailRequest
} from '@/api/main/device-manage/device-manage'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { twoListToTreeSelect } from '@/utils/map-menus'
import { ElMessage } from 'element-plus'
import defaultIcon from './icon.png'

const props = defineProps({
  item: {
    type: Object,
    default() {
      return {}
    }
  },
  pageConfig: {
    type: Object,
    default() {
      return {}
    }
  }
})
const deviceList = ref([])
const deviceTree = ref([])

const icon = computed(() => {
  const val = props.item.configMap.icon.value
  return val ? BASE_URL + val : defaultIcon
})
const uuid = computed(() => {
  return props.item.configMap.uuid.value
})
const currentDeviceData = computed(() => {
  return deviceList.value.find((i) => i.uuid === uuid.value) ?? {}
})
const title = computed(() => {
  if (Object.keys(currentDeviceData.value).length === 0) {
    return '未绑定设备'
  }
  const deviceName = currentDeviceData.value.deviceName
  const deviceIp = currentDeviceData.value.ip
  const deviceStatus =
    currentDeviceData.value.status === 'online' ? '在线' : '离线'
  return `${deviceName}/${deviceIp}/${deviceStatus}`
})

const getDeviceTree = async () => {
  const [res1, res2] = await Promise.all([
    areaListRequest(),
    deviceListRequest()
  ])
  deviceList.value = res2.deviceInfoList ?? []
  deviceTree.value = twoListToTreeSelect(
    res1.placeList ?? [],
    res2.deviceInfoList ?? [],
    'pid',
    'name',
    'placeId',
    'deviceName',
    'uuid',
    'placeId'
  )
}
getDeviceTree()

const playerRef = ref()
const play = () => {
  if (uuid.value) {
    playerRef.value.play(uuid.value)
  }
}

const store = useStore()
const popoverVisible = ref(false)
const clickVideoIcon = () => {
  if (!uuid.value) {
    ElMessage.warning('未绑定设备')
    return
  }
  if (popoverVisible.value) {
    store.setActiveCamera(null)
  } else {
    store.setActiveCamera(uuid.value)
  }
}
const closePopover = () => {
  store.setActiveCamera(null)
}

//连接ws
const socket = createSocket()
const handleSocketMessage = ({ wst, data }) => {
  if (wst !== 'border') return
  if (props.pageConfig.cameraAlarmAutoPlay === false) return
  if (data.deviceUuid === uuid.value) {
    store.setActiveCamera(uuid.value)
  }
}
socket.receive(handleSocketMessage)

watch(
  () => store.activeCameraUuid + uuid.value,
  () => {
    if (store.activeCameraUuid === uuid.value) {
      popoverVisible.value = true
      nextTick(() => {
        play()
      })
    } else {
      popoverVisible.value = false
    }
  }
)

const batteryData = ref({})
const getBatteryData = async () => {
  if (!uuid.value) {
    batteryData.value = {}
    return
  }
  const params = {
    deviceUuid: uuid.value
  }
  batteryData.value = await batteryDetailRequest(params)
}
watch(
  () => uuid.value,
  () => {
    getBatteryData()
  },
  { immediate: true }
)

//关闭ws
onUnmounted(() => {
  socket.removeReceiveCallback(handleSocketMessage)
  if (popoverVisible.value) {
    store.setActiveCamera(null)
  }
})
</script>
<script>
export default {
  name: 'MyCamera'
}
</script>
