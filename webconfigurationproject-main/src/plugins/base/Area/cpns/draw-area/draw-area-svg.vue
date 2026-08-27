<template>
  <div class="draw-area-svg" ref="containerRef">
    <svg
      width="100%"
      height="100%"
      @click="handleSvgClick"
      style="display: block"
    >
      <!-- 绘制中的多边形（未闭合） -->
      <polyline
        v-if="pointList.length > 0 && !isClosed"
        :points="pointsString"
        fill="none"
        :stroke="color.pointColor"
        stroke-width="2"
      />

      <!-- 闭合后的多边形 -->
      <polygon
        v-if="isClosed"
        :points="pointsString"
        :fill="color.bgColor"
        :stroke="color.pointColor"
        stroke-width="2"
        @click.stop="handleAreaClick"
        style="cursor: pointer"
      />

      <!-- 控制点 -->
      <circle
        v-for="(point, index) in pointList"
        :key="`point-${index}`"
        :cx="point.x"
        :cy="point.y"
        :r="pointRadius"
        :fill="
          index === 0 && pointList.length > 2
            ? firstPointColor
            : color.pointColor
        "
        :stroke="index === 0 && pointList.length > 2 ? '#fff' : 'none'"
        :stroke-width="index === 0 && pointList.length > 2 ? 2 : 0"
        @click.stop="handlePointClick(index)"
        @mouseenter="hoveredPointIndex = index"
        @mouseleave="hoveredPointIndex = null"
        :style="{
          cursor: index === 0 && pointList.length > 2 ? 'pointer' : 'default',
          transform: hoveredPointIndex === index ? 'scale(1.2)' : 'scale(1)',
          transformOrigin: `${point.x}px ${point.y}px`,
          transition: 'transform 0.2s'
        }"
      />

      <!-- 临时线（从最后一个点到鼠标位置） -->
      <line
        v-if="pointList.length > 0 && !isClosed && mousePosition"
        :x1="pointList[pointList.length - 1].x"
        :y1="pointList[pointList.length - 1].y"
        :x2="mousePosition.x"
        :y2="mousePosition.y"
        :stroke="color.pointColor"
        stroke-width="1"
        stroke-dasharray="5,5"
        opacity="0.5"
      />
    </svg>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'

// Props
const props = defineProps({
  modelValue: {
    type: Array,
    default: () => []
  },
  color: {
    type: Object,
    default: () => ({
      pointColor: 'rgba(220,20,60,1)',
      bgColor: 'rgba(220,20,60,0.3)'
    })
  }
})

// Emits
const emit = defineEmits(['update:modelValue', 'area-click', 'closed'])

// Refs
const containerRef = ref(null)
const pointList = ref([])
const isClosed = ref(false)
const hoveredPointIndex = ref(null)
const mousePosition = ref(null)
const containerSize = ref({ width: 0, height: 0 })

// Constants
const pointRadius = 6
const firstPointColor = 'rgba(50,205,50,1)' // 第一个点用绿色高亮
const closeThreshold = 12 // 点击第一个点的阈值距离

// Computed
const pointsString = computed(() => {
  return pointList.value.map((p) => `${p.x},${p.y}`).join(' ')
})

// 监听 modelValue 变化
watch(
  () => props.modelValue,
  (newVal) => {
    if (newVal && newVal.length > 0) {
      pointList.value = rateToPx(newVal)
      isClosed.value = true
    } else {
      pointList.value = []
      isClosed.value = false
    }
  },
  { immediate: true }
)

// SVG 点击事件
const handleSvgClick = (e) => {
  if (isClosed.value) return

  const point = getSvgPoint(e)

  // 检查是否点击了第一个点附近（闭合区域）
  if (pointList.value.length > 2) {
    const firstPoint = pointList.value[0]
    const distance = Math.sqrt(
      Math.pow(point.x - firstPoint.x, 2) + Math.pow(point.y - firstPoint.y, 2)
    )

    if (distance < closeThreshold) {
      closePolygon()
      return
    }
  }

  // 添加新点
  pointList.value.push(point)
  emitValue()
}

// 点击控制点
const handlePointClick = (index) => {
  if (index === 0 && pointList.value.length > 2 && !isClosed.value) {
    closePolygon()
  }
}

// 闭合多边形
const closePolygon = () => {
  if (pointList.value.length < 3) return

  isClosed.value = true
  emit('closed', pxToRate(pointList.value))
  emitValue()
}

// 点击已闭合的区域
const handleAreaClick = (e) => {
  emit('area-click', {
    event: e,
    points: pxToRate(pointList.value)
  })
}

// 重置绘制
const reset = () => {
  pointList.value = []
  isClosed.value = false
  mousePosition.value = null
  emitValue()
}

// 获取 SVG 坐标
const getSvgPoint = (e) => {
  const svg = e.currentTarget
  const rect = svg.getBoundingClientRect()
  return {
    x: e.clientX - rect.left,
    y: e.clientY - rect.top
  }
}

// 鼠标移动（显示临时线）
const handleMouseMove = (e) => {
  if (isClosed.value || pointList.value.length === 0) {
    mousePosition.value = null
    return
  }

  const svg = containerRef.value?.querySelector('svg')
  if (!svg) return

  const rect = svg.getBoundingClientRect()
  mousePosition.value = {
    x: e.clientX - rect.left,
    y: e.clientY - rect.top
  }
}

const handleMouseLeave = () => {
  mousePosition.value = null
}

// 像素转比例
const pxToRate = (arr) => {
  if (!containerSize.value.width || !containerSize.value.height) return []

  return arr.map((item) => ({
    x: Math.floor((item.x / containerSize.value.width) * 100) / 100,
    y: Math.floor((item.y / containerSize.value.height) * 100) / 100
  }))
}

// 比例转像素
const rateToPx = (arr) => {
  if (!containerSize.value.width || !containerSize.value.height) return []

  return arr.map((item) => ({
    x: item.x * containerSize.value.width,
    y: item.y * containerSize.value.height
  }))
}

// 发送值
const emitValue = () => {
  emit('update:modelValue', pxToRate(pointList.value))
}

// 更新容器尺寸
const updateContainerSize = () => {
  if (containerRef.value) {
    containerSize.value = {
      width: containerRef.value.clientWidth,
      height: containerRef.value.clientHeight
    }
  }
}

// ResizeObserver
let resizeObserver = null

onMounted(() => {
  updateContainerSize()

  // 监听容器尺寸变化
  resizeObserver = new ResizeObserver(() => {
    updateContainerSize()
    if (props.modelValue && props.modelValue.length > 0) {
      pointList.value = rateToPx(props.modelValue)
    }
  })

  if (containerRef.value) {
    resizeObserver.observe(containerRef.value)

    // 添加鼠标移动监听
    const svg = containerRef.value.querySelector('svg')
    if (svg) {
      svg.addEventListener('mousemove', handleMouseMove)
      svg.addEventListener('mouseleave', handleMouseLeave)
    }
  }
})

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
  }

  if (containerRef.value) {
    const svg = containerRef.value.querySelector('svg')
    if (svg) {
      svg.removeEventListener('mousemove', handleMouseMove)
      svg.removeEventListener('mouseleave', handleMouseLeave)
    }
  }
})

// 暴露方法
defineExpose({
  reset,
  closePolygon,
  pointList,
  isClosed
})
</script>

<style lang="less" scoped>
.draw-area-svg {
  width: 100%;
  height: 100%;
  position: relative;

  svg {
    user-select: none;
  }
}
</style>
