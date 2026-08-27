<style lang="less" scoped>
.monitor-player {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  position: relative;
  .player-video {
    flex: 1;
    z-index: -1;
  }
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
  .player-ptz {
    height: 160px;
  }
}
</style>

<template>
  <div class="monitor-player">
    <player class="player-video" ref="playerRef"></player>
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
      <div class="info">
        {{ { 1: '轮播', 2: '指定', 3: '报警', 4: '跟机' }[type] ?? '-' }}
      </div>
    </div>
    <ptz
      class="player-ptz"
      :uuid="currentUuid"
      :deviceList="deviceList"
      :deviceTree="deviceTree"
    ></ptz>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onUnmounted } from 'vue'
import Ptz from './cpns/ptz.vue'
import { createSocket } from '@/utils/socket'
import {
  list as deviceListRequest,
  batteryDetailRequest
} from '@/api/main/device-manage/device-manage'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { twoListToTreeSelect } from '@/utils/map-menus'

const props = defineProps({
  item: {
    type: Object,
    default() {
      return {}
    }
  }
})
const deviceList = ref([])
const deviceTree = ref([])

// 1:轮播 2:指定 3:报警 4:跟机
const type = computed(() => {
  return props.item.configMap.type.value
})
const uuid = computed(() => {
  return props.item.configMap.uuid.value
})
const uuids = computed(() => {
  return props.item.configMap.uuids.value ?? []
})
const interval = computed(() => {
  return props.item.configMap.interval.value
})
const currentUuid = ref('')
const currentDeviceData = computed(() => {
  return deviceList.value.find((i) => i.uuid === currentUuid.value) ?? {}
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
  if (currentUuid.value) {
    nextTick(() => {
      playerRef.value?.play(currentUuid.value)
    })
  }
}

let timer = null
const stopAutoRefresh = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}
const startAutoRefresh = () => {
  stopAutoRefresh()
  if (typeof interval.value === 'number' && interval.value > 0) {
    timer = setInterval(() => {
      const targetIndex = uuids.value.findIndex((i) => i === currentUuid.value)
      currentUuid.value =
        targetIndex === -1 || targetIndex === uuids.value.length - 1
          ? uuids.value[0]
          : uuids.value[targetIndex + 1]
      play()
    }, interval.value * 1000)
  }
}

watch(
  () => type.value,
  () => {
    stopAutoRefresh()
    // 当修改状态类型时，需要销毁当前的播放
    if (playerRef.value) {
      playerRef.value?.destroy()
    }
    if (type.value === 1 && uuids.value.length > 0) {
      currentUuid.value = uuids.value[0]
      play()
      startAutoRefresh()
    }
    if (type.value === 2 && uuid.value) {
      currentUuid.value = uuid.value
      play()
    }
  },
  {
    immediate: true
  }
)
watch(
  () => interval.value,
  () => {
    if (uuids.value.length > 0) {
      startAutoRefresh()
    }
  }
)
watch(
  () => uuids.value,
  () => {
    stopAutoRefresh()
    // 当修改设备绑定为空时，需要销毁当前的播放
    if (playerRef.value) {
      playerRef.value?.destroy()
    }
    if (uuids.value.length > 0) {
      currentUuid.value = uuids.value[0]
      play()
      startAutoRefresh()
    } else {
      currentUuid.value = ''
    }
  }
)
watch(
  () => uuid.value,
  () => {
    // 当修改设备绑定为空时，需要销毁当前的播放
    if (playerRef.value) {
      playerRef.value?.destroy()
    }
    if (uuid.value) {
      currentUuid.value = uuid.value
      play()
    } else {
      currentUuid.value = ''
    }
  }
)

const batteryData = ref({})
const getBatteryData = async () => {
  if (!currentUuid.value) {
    batteryData.value = {}
    return
  }
  const params = {
    deviceUuid: currentUuid.value
  }
  batteryData.value = await batteryDetailRequest(params)
}
watch(
  () => currentUuid.value,
  () => {
    getBatteryData()
  },
  { immediate: true }
)

//连接ws
const socket = createSocket()
const handleSocketMessage = ({ wst, data }) => {
  //处理报警
  if (wst === 'border' && type.value === 3) {
    currentUuid.value = data.deviceUuid
    play()
  }
  //处理煤机移动
  if (wst === 'machinePosition' && type.value === 4) {
    currentUuid.value = data.trace1DeviceUuid
    play()
  }
}
socket.receive(handleSocketMessage)

//关闭ws
onUnmounted(() => {
  socket.removeReceiveCallback(handleSocketMessage)
  stopAutoRefresh()
})
</script>
<script>
export default {
  name: 'MyMonitorPlayer'
}
</script>
