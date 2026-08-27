<template>
  <screen-card :title="title">
    <div class="status">
      <div class="text-item">
        <div class="label">位置</div>
        <div class="value">{{ position }}</div>
      </div>
      <div class="text-item">
        <div class="label">方向</div>
        <div class="value warning" v-if="direction === 0">停止</div>
        <div class="value primary" v-else-if="direction === 1">左</div>
        <div class="value primary" v-else-if="direction === 2">右</div>
        <div class="value" v-else>-</div>
      </div>
      <div class="text-item">
        <div class="label">状态</div>
        <div class="value primary" v-if="status === 'normal'">启动</div>
        <div class="value warning" v-else-if="status === 'outTime'">停止</div>
        <div class="value" v-else>-</div>
      </div>
    </div>
  </screen-card>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { createSocket } from '@/utils/socket'
import { machinePositionRequest } from '@/api/screen/screen'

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
const type = computed(() => {
  return props.item.configMap.type.value
})
/*
watch(
  () => type.value,
  () => {
    //
  }
)
*/

const position = ref('-')
const direction = ref('-')
const status = ref('-')

const getData = async () => {
  const res = await machinePositionRequest()
  position.value = res.machinePosition
  direction.value = res.direction
  status.value = res.machineStatus
}

onMounted(() => {
  getData()
})

//连接ws
const socket = createSocket()
const handleSocketMessage = ({ wst, data }) => {
  if (wst !== 'machinePosition') return
  position.value = data.machinePosition
  direction.value = data.direction
  status.value = data.machineStatus
}
socket.receive(handleSocketMessage)
</script>
<script>
export default {
  name: 'MyStatus'
}
</script>

<style lang="less" scoped>
.status {
  display: flex;
  justify-content: space-between;
  height: 100%;
  padding: 10px 0;
  .text-item {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    .label {
      font-size: 20px;
    }
    .value {
      font-size: 30px;
      font-weight: bold;
    }
  }
  .warning {
    color: var(--el-color-warning);
  }
  .danger {
    color: var(--el-color-danger);
  }
  .primary {
    color: var(--el-color-primary);
  }
}
</style>
