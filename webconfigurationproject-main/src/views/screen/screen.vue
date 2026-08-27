<style lang="less">
.screen {
  /* 禁止所有子元素选中 */
  * {
    user-select: none;
    -webkit-user-select: none;
    -moz-user-select: none;
    -ms-user-select: none;
  }

  /* 禁止图片拖动 */
  img {
    -webkit-user-drag: none;
    user-drag: none;
  }
}
</style>

<style lang="less" scoped>
.screen {
  width: 100%;
  height: 100%;
  position: relative;
  /* 禁止文字选中 */
  user-select: none;
  -webkit-user-select: none;
  -moz-user-select: none;
  -ms-user-select: none;

  /* 隐藏滚动条 */
  overflow: hidden;

  /* 兼容性隐藏滚动条（如果有滚动需求但不想显示滚动条） */
  &::-webkit-scrollbar {
    display: none; /* Chrome, Safari */
  }
  -ms-overflow-style: none; /* IE, Edge */
  scrollbar-width: none; /* Firefox */

  .component-wrap {
    position: absolute;
  }
  .bg-layer {
    width: 1920px;
    height: 1080px;
    position: relative;
    background-repeat: no-repeat;
    background-position: center;
    background-size: contain;
    transform-origin: 0 0;
  }
  .screen-header {
    position: absolute;
    top: 0;
    left: 0;
    z-index: 999;
  }
}
</style>

<template>
  <div class="screen" v-if="Object.keys(pageData).length > 0">
    <AdaptivePage
      ref="adaptivePageRef"
      :style="{
        ...pageData.commonStyle,
        backgroundColor: pageData.commonStyle['background-color'],
        overflow: 'hidden'
      }"
      @wheel.prevent="handleBgWheel"
      @mousedown.prevent="handleBgMouseDown"
    >
      <screen-title
        class="screen-header"
        :title="pageData.title"
        :sub-title="pageData.subTitle"
        background-color="#000714"
      ></screen-title>
      <div
        class="bg-layer"
        :style="{
          backgroundImage:
            'url(' + BASE_URL + pageData.commonStyle['background-image'] + ')',
          transform: 'scale(' + bgTransform.scale + ')',
          left: bgTransform.left + 'px',
          top: bgTransform.top + 'px'
        }"
      ></div>
      <ComponentWrap
        v-for="(item, index) in pageData.elements"
        :key="index"
        :style-info="item.styleInfo"
        :style="getComponentStyle(item)"
        :designWidth="dimensions.width"
        :designHeight="dimensions.height"
        :bgTransform="bgTransform"
        :scale="item.configMap?.scale?.value ?? false"
      >
        <component
          :is="item.name"
          mode="view"
          :item="item"
          :page-config="pageData"
        />
      </ComponentWrap>
    </AdaptivePage>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { screenFileRequest } from '@/api/screen/screen'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { BASE_URL } from '@/api/request/config'
import ScreenTitle from '@/components/screen-title'
import ComponentWrap from './childComps/componentWrap.vue'
import { deepClone } from '@/utils'
import { page } from '@/views/edit/config/page.js'

const adaptivePageRef = ref(null)
let mainWidth = computed(() => {
  if (!adaptivePageRef.value) return 0
  return adaptivePageRef.value.screenWidth
})
let mainHeight = computed(() => {
  if (!adaptivePageRef.value) return 0
  return adaptivePageRef.value.screenHeight
})
const dimensions = computed(() => {
  if (!adaptivePageRef.value)
    return {
      width: 0,
      height: 0
    }
  return {
    width: adaptivePageRef.value.autoWidth,
    height: adaptivePageRef.value.autoHeight
  }
})

const route = useRoute()
const pageData = ref(deepClone(page))
const disableDragZoom = computed(() => {
  return pageData.value.disableDragZoom ?? false
})
const bgTransform = ref({
  scale: 1,
  left: 0,
  top: 0
})
const isDraggingBg = ref(false)
const dragStartPos = ref({ x: 0, y: 0 })
const dragStartTransform = ref({ x: 0, y: 0 })
const rafId = ref(null)

const getPageData = () => {
  const id = route.query.id
  // 如果存在id，则跳转到该区域的页面
  // 如果不存在id，则跳转到主区域页面（即主页大屏）
  if (id) {
    const params = {
      fileName: id
    }
    screenFileRequest(params)
      .then((res) => {
        pageData.value = res
      })
      .catch(() => {
        ElMessage.warning('组态文件不存在')
      })
  } else {
    areaListRequest().then((res) => {
      const placeId = res.placeList?.find((i) => i.mainPage === 1)?.placeId
      if (placeId) {
        const params = {
          fileName: placeId
        }
        screenFileRequest(params)
          .then((res) => {
            pageData.value = res
          })
          .catch(() => {
            ElMessage.warning('组态文件不存在')
          })
      } else {
        ElMessage.warning('未设置主区域')
      }
    })
  }
}
getPageData()

const getComponentStyle = (item) => {
  const { scale, left, top } = bgTransform.value
  // 从组件配置中读取 move 和 scale 属性
  const canMove = item.configMap?.move?.value ?? false
  const canScale = item.configMap?.scale?.value ?? false

  // 初始样式对象，基于原始 styleInfo
  const style = { ...item.styleInfo }

  // 如果能跟随移动，添加移动相关属性
  if (canMove) {
    style.left = Number(item.styleInfo.left.slice(0, -2)) * scale + left + 'px'
    style.top = Number(item.styleInfo.top.slice(0, -2)) * scale + top + 'px'
  }

  // 如果能跟随放大缩小，添加缩放相关属性
  if (canScale) {
    style.width = Number(item.styleInfo.width.slice(0, -2)) * scale + 'px'
    style.height = Number(item.styleInfo.height.slice(0, -2)) * scale + 'px'
  }

  return style
}

// 背景图拖动相关方法
const handleBgMouseDown = (e) => {
  if (disableDragZoom.value) return
  isDraggingBg.value = true
  dragStartPos.value = { x: e.clientX, y: e.clientY }
  dragStartTransform.value = {
    left: bgTransform.value.left,
    top: bgTransform.value.top
  }
  document.addEventListener('mousemove', handleBgMouseMove)
  document.addEventListener('mouseup', handleBgMouseUp)
}
const handleBgMouseMove = (e) => {
  if (!isDraggingBg.value) return
  // 取消之前的动画帧
  if (rafId.value) {
    cancelAnimationFrame(rafId.value)
  }
  // 使用 requestAnimationFrame 优化性能
  rafId.value = requestAnimationFrame(() => {
    const deltaX = Math.round(
      ((e.clientX - dragStartPos.value.x) / mainWidth.value) *
        dimensions.value.width
    )
    const deltaY = Math.round(
      ((e.clientY - dragStartPos.value.y) / mainHeight.value) *
        dimensions.value.height
    )
    bgTransform.value.left = dragStartTransform.value.left + deltaX
    bgTransform.value.top = dragStartTransform.value.top + deltaY
  })
}
const handleBgMouseUp = () => {
  isDraggingBg.value = false
  // 清理动画帧
  if (rafId.value) {
    cancelAnimationFrame(rafId.value)
    rafId.value = null
  }
  document.removeEventListener('mousemove', handleBgMouseMove)
  document.removeEventListener('mouseup', handleBgMouseUp)
}
// 背景图缩放方法
const handleBgWheel = (e) => {
  if (disableDragZoom.value) return
  // 获取鼠标相对于容器的像素坐标
  const mouseX = e.clientX
  const mouseY = e.clientY

  // 将鼠标的屏幕像素坐标转换为设计稿坐标
  const designMouseX = (mouseX / mainWidth.value) * dimensions.value.width
  const designMouseY = (mouseY / mainHeight.value) * dimensions.value.height

  // 计算缩放前鼠标位置对应的背景图坐标（设计稿坐标系）
  const oldScale = bgTransform.value.scale
  const bgX = (designMouseX - bgTransform.value.left) / oldScale
  const bgY = (designMouseY - bgTransform.value.top) / oldScale

  // 向上滚动(deltaY < 0)放大，向下滚动(deltaY > 0)缩小
  const delta = e.deltaY > 0 ? -0.5 : 0.5
  const newScale = Math.max(1, Math.min(20, oldScale + delta))

  // 计算新的偏移量，使鼠标位置保持在背景图的同一点上
  bgTransform.value.left = designMouseX - bgX * newScale
  bgTransform.value.top = designMouseY - bgY * newScale
  bgTransform.value.scale = newScale
}
</script>
