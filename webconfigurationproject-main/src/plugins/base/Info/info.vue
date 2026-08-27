<template>
  <screen-card :title="title">
    <div class="info">
      <div class="header-item">
        <div>状态</div>
        <div>时间</div>
      </div>
      <div class="list-container">
        <div class="text-item" v-for="i in tableList" :key="i.uuid">
          <div :class="i.status === 'normal' ? 'primary' : 'danger'">
            {{ i.status === 'normal' ? '启动' : '停止' }}
          </div>
          <div>{{ i.createTime }}</div>
        </div>
      </div>
    </div>
  </screen-card>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { machineStatusRequest } from '@/api/screen/screen'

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
const interval = computed(() => {
  return props.item.configMap.interval.value
})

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
      getData()
    }, interval.value * 1000)
  }
}

watch(
  () => type.value,
  () => {
    getData()
  }
)

const tableList = ref([])
const getData = async () => {
  const params = {
    page: 1,
    pageSize: 5
  }
  const { list } = await machineStatusRequest(params)
  tableList.value = list ?? []
}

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
  name: 'MyInfo'
}
</script>

<style lang="less" scoped>
.info {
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
    div {
      flex: 1;
      &:nth-child(1) {
        min-width: 100px;
      }
      &:nth-child(2) {
        min-width: 100px;
      }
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
      &:nth-child(odd) {
        background: rgba(10, 42, 74, 0.8);
      }
      &:nth-child(even) {
        background: rgba(12, 54, 94, 0.8);
      }
      div {
        flex: 1;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;

        &:nth-child(1) {
          min-width: 100px;
        }
        &:nth-child(2) {
          min-width: 100px;
        }
      }
    }
  }
  .danger {
    color: var(--el-color-danger);
  }
  .primary {
    color: var(--el-color-primary);
  }
}
</style>
