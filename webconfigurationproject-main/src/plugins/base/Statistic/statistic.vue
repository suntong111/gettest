<template>
  <screen-card :title="title">
    <div class="statistic">
      <div class="statistic-text">
        <div
          :class="[
            'text-item',
            { line: type === 1, pie: type === 2 || type === 3 }
          ]"
          v-for="(i, index) in textList"
          :key="index"
        >
          <div class="label">{{ i.label }}</div>
          <div class="value" :style="{ color: i.color }">{{ i.value }}</div>
        </div>
      </div>
      <div class="statistic-chart">
        <!--报警统计-折线图-->
        <my-chart :options="chartOptions" v-if="type === 1" />
        <!--设备在线统计-饼状图-->
        <my-chart :options="chartOptions1" v-else-if="type === 2" />
        <!--区域设备统计-饼状图-->
        <my-chart :options="chartOptions2" v-else-if="type === 3" />
      </div>
    </div>
  </screen-card>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  warningStatisticRequest,
  warningStatisticChartRequest,
  deviceStatisticRequest,
  placeDevCountRequest
} from '@/api/screen/screen'
import { useChart, usePieChart, usePieChart1 } from './use-chart'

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
const deviceType = computed(() => {
  return props.item.configMap.deviceType.value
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

watch(
  () => deviceType.value,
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

const textList = ref([])
const chartOptions = ref({})
const chartOptions1 = ref({})
const chartOptions2 = ref({})
const getData = async () => {
  if (type.value === 1) {
    const [res, res1] = await Promise.all([
      warningStatisticRequest(),
      warningStatisticChartRequest()
    ])
    textList.value = res.list
      ? [
          {
            label: '总报警数量',
            value: res.total,
            color: 'var(--el-color-danger)'
          },
          ...res.list.map((i) => ({
            label: i.jobType,
            value: i.count,
            color: 'var(--el-color-danger)'
          }))
        ]
      : [
          {
            label: '总报警数量',
            value: res.total,
            color: 'var(--el-color-danger)'
          }
        ]
    const chartData = res1.list ? res1.list.map((i) => [i.date, i.count]) : []
    const { options } = useChart(chartData)
    chartOptions.value = options
  } else if (type.value === 2) {
    const params = {
      codeList: deviceType.value.join(',')
    }
    const res = await deviceStatisticRequest(params)
    textList.value = [
      {
        label: '总数量',
        value: res.totalCount ?? 0
      },
      {
        label: '在线数量',
        value: res.onlineCount ?? 0,
        color: 'var(--el-color-success)'
      },
      {
        label: '离线数量',
        value: res.offlineCount ?? 0,
        color: 'var(--el-color-danger)'
      }
    ]
    const pieChartData = [
      { name: '在线数量', value: res.onlineCount ?? 0 },
      { name: '离线数量', value: res.offlineCount ?? 0 }
    ]
    const { options } = usePieChart(pieChartData)
    chartOptions1.value = options
  } else if (type.value === 3) {
    const res = await placeDevCountRequest()
    textList.value = [
      {
        label: '总设备数',
        value: res.totalDevCount ?? 0
      },
      {
        label: '重点区域设备数及占比',
        value: `${res.keyPlaceDevCount} (${(
          res.keyPlaceDevPercent * 100
        ).toFixed(2)}%)`
      }
    ]
    const pieChartData =
      res.placeDevList?.map((i) => ({
        name: i.placeName,
        value: i.devCount
      })) ?? []
    const { options } = usePieChart1(pieChartData)
    chartOptions2.value = options
  }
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
  name: 'MyStatistic'
}
</script>

<style lang="less" scoped>
.statistic {
  height: 100%;
  display: flex;
  flex-direction: column;
  .statistic-text {
    width: 100%;
    display: flex;
    justify-content: space-between;
    overflow-x: auto;
    gap: 10px;
    .text-item {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      background: rgba(18, 85, 153, 0.7);
      padding: 10px 16px;
      .label {
        font-size: 20px;
        white-space: nowrap;
      }
      .value {
        font-size: 30px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }
    .line {
      flex: 1;
      min-width: 220px;
    }
    .pie {
      flex: 1;
    }
  }
  .statistic-chart {
    margin-top: 20px;
    flex: 1;
    min-height: 0;
  }
  .danger {
    color: var(--el-color-danger);
  }
}
</style>
