<style lang="less" scoped>
.camera {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  .title {
    position: relative;
    .icon-wrapper {
      position: relative;

      .icon {
        width: 40px;
        height: 40px;
        object-fit: contain;
        position: relative;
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
    .text {
      position: absolute;
      left: 100%;
      top: 50%;
      transform: translateY(-50%);
      white-space: nowrap;
      font-size: 16px;
      height: 20px;
      padding: 0 20px 0 4px;
      background: linear-gradient(
        90deg,
        rgba(0, 197, 255, 1) 0%,
        rgba(0, 197, 255, 0) 100%
      );
      .danger {
        color: var(--el-color-danger);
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
    <div class="title" :title="title">
      <div class="icon-wrapper">
        <div class="ripple">
          <div class="ripple-circle"></div>
        </div>
        <img class="icon" :src="icon" />
      </div>
      <div
        class="text"
        v-if="
          typeof val === 'number' &&
          typeof min === 'number' &&
          typeof max === 'number' &&
          min < max
        "
      >
        <span v-if="val >= min && val <= max"> {{ val }}</span>
        <span v-else class="danger"> {{ val }}</span>
      </div>
      <div class="text" v-else>
        {{ val }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onUnmounted, onMounted } from 'vue'
import { BASE_URL } from '@/api/request/config'
import { sensorDataRequest } from '@/api/screen/screen'
import defaultIcon from './icon.png'

const props = defineProps({
  item: {
    type: Object,
    default() {
      return {}
    }
  }
})
const deviceData = ref({})

const icon = computed(() => {
  const val = props.item.configMap.icon.value
  return val ? BASE_URL + val : defaultIcon
})
const uuid = computed(() => {
  return props.item.configMap.uuid.value
})
const min = computed(() => {
  return props.item.configMap.min.value
})
const max = computed(() => {
  return props.item.configMap.max.value
})
const interval = computed(() => {
  return props.item.configMap.interval.value
})

const title = computed(() => {
  if (Object.keys(deviceData.value).length === 0) {
    return '未绑定设备'
  }
  const name = deviceData.value.name
  const status = deviceData.value.status === 'online' ? '在线' : '离线'
  return `${name}/${status}`
})
const val = computed(() => {
  return deviceData.value?.value ?? '-'
})

const getData = async () => {
  if (!uuid.value || !interval.value) {
    return
  }
  const params = {
    uuid: uuid.value
  }
  const res = await sensorDataRequest(params)
  deviceData.value = {
    ...res
  }
}

let timer = null

const startAutoRefresh = () => {
  stopAutoRefresh()

  if (typeof interval.value === 'number' && interval.value > 0) {
    timer = setInterval(() => {
      getData()
    }, interval.value * 1000)
  }
}

const stopAutoRefresh = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

watch(
  () => uuid.value,
  () => {
    getData()
  }
)

watch(
  () => interval.value,
  () => {
    startAutoRefresh()
  }
)

onMounted(() => {
  getData()
  startAutoRefresh()
})

onUnmounted(() => {
  stopAutoRefresh()
})
</script>
<script>
export default {
  name: 'MySensor'
}
</script>
