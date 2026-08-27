<template>
  <div class="chart" ref="chartRef"></div>
</template>

<script lang="ts">
import {
  ref,
  onMounted,
  defineComponent,
  watch,
  shallowRef,
  onUnmounted
} from 'vue'
import * as echarts from 'echarts'

export default defineComponent({
  name: 'MyChart',
  props: {
    options: {
      type: Object,
      required: true
    }
  },
  setup(props) {
    const chartRef = ref<any>()
    const charts = shallowRef()
    let resizeObserver: ResizeObserver | null = null

    const setOptions = (opt: any) => {
      charts.value.clear()
      charts.value.setOption(opt, true)
    }

    onMounted(() => {
      charts.value = echarts.init(chartRef.value)
      setOptions(props.options)

      // 添加 ResizeObserver 监听 chartRef 元素大小变化
      resizeObserver = new ResizeObserver(() => {
        charts.value.resize()
      })
      resizeObserver.observe(chartRef.value)
    })

    onUnmounted(() => {
      if (resizeObserver) {
        resizeObserver.disconnect()
      }
    })

    watch(
      () => props.options,
      () => {
        setOptions(props.options)
      },
      {
        deep: true
      }
    )

    return { charts, chartRef }
  }
})
</script>

<style scoped lang="less">
.chart {
  width: 100%;
  height: 100%;
}
</style>
