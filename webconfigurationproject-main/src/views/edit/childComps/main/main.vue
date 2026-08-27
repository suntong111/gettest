<style scoped lang="less">
#main {
  position: absolute;
  left: 50%;
  top: 20px;
  transform: translateX(-50%);
  border: 1px solid var(--el-border-color);
  overflow: hidden;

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
  <div
    id="main"
    :style="{
      width: mainWidth + 'px',
      height: mainHeight + 'px'
    }"
  >
    <AdaptivePage
      ref="adaptivePageRef"
      :customWidth="mainWidth"
      :customHeight="mainHeight"
      :draggable="false"
      @drop="handleDrop"
      @dragover.prevent
      @mousedown="cancelCurComponent"
      @wheel.prevent="handleBgWheel"
      v-contextmenu="handleContextMenu"
      :style="{
        ...commonStyle,
        backgroundColor: commonStyle['background-color']
      }"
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
            'url(' + BASE_URL + commonStyle['background-image'] + ')',
          transform: 'scale(' + bgTransform.scale + ')',
          left: bgTransform.left + 'px',
          top: bgTransform.top + 'px'
        }"
        @mousedown.prevent="handleBgMouseDown"
      ></div>
      <ComponentWrap
        v-for="item in pageData.elements"
        :key="item.uuid"
        :active="curComponent.uuid == item.uuid"
        :style-info="item.styleInfo"
        :style="getComponentStyle(item)"
        :designWidth="dimensions.width"
        :designHeight="dimensions.height"
        :name="item.name"
        :bgTransform="bgTransform"
        :move="item.configMap?.move?.value ?? false"
        :scale="item.configMap?.scale?.value ?? false"
        @mousedown.stop="setCurComponent(item)"
        v-contextmenu="handleActiveContextMenu"
      >
        <component
          :is="item.name"
          :item="item"
          mode="edit"
          :page-config="pageData"
        />
      </ComponentWrap>
    </AdaptivePage>
  </div>
</template>

<script>
import ComponentWrap from './childComps/componentWrap'
import AdaptivePage from '@/components/adaptive-page'
import ScreenTitle from '@/components/screen-title'
import { deepClone } from '@/utils'
import { ElMessage } from 'element-plus'
import { BASE_URL } from '@/api/request/config'

export default {
  name: 'Main',
  components: {
    ComponentWrap,
    AdaptivePage,
    ScreenTitle
  },
  data() {
    return {
      BASE_URL,
      clipBoardElement: {},
      adaptivePageRef: null,
      // 背景图拖动和缩放相关状态
      bgTransform: {
        scale: 1,
        left: 0,
        top: 0
      },
      isDraggingBg: false,
      dragStartPos: { x: 0, y: 0 },
      dragStartTransform: { x: 0, y: 0 },
      rafId: null // 用于 requestAnimationFrame 优化
    }
  },
  props: {
    pageData: {
      type: Object
    },
    curComponent: {
      type: Object
    },
    dimensions: {
      type: Object
    },
    configList: {
      type: Object,
      default: () => ({})
    }
  },
  computed: {
    commonStyle() {
      return {
        ...this.pageData.commonStyle
      }
    },
    mainWidth() {
      const clientWidth = document.body.clientWidth
      return clientWidth * this.dimensions.zoom
    },
    mainHeight() {
      return (this.mainWidth * this.dimensions.height) / this.dimensions.width
    },
    disableDragZoom() {
      return this.pageData.disableDragZoom ?? false
    }
  },
  emits: ['update:curComponent'],
  mounted() {
    this.adaptivePageRef = this.$refs.adaptivePageRef
  },
  methods: {
    getComponentStyle(item) {
      const { scale, left, top } = this.bgTransform
      // 从组件配置中读取 move 和 scale 属性
      const canMove = item.configMap?.move?.value ?? false
      const canScale = item.configMap?.scale?.value ?? false

      // 初始样式对象，基于原始 styleInfo
      const style = { ...item.styleInfo }

      // 如果能跟随移动，添加移动相关属性
      if (canMove) {
        style.left =
          Number(item.styleInfo.left.slice(0, -2)) * scale + left + 'px'
        style.top = Number(item.styleInfo.top.slice(0, -2)) * scale + top + 'px'
      }

      // 如果能跟随放大缩小，添加缩放相关属性
      if (canScale) {
        style.width = Number(item.styleInfo.width.slice(0, -2)) * scale + 'px'
        style.height = Number(item.styleInfo.height.slice(0, -2)) * scale + 'px'
      }

      return style
    },
    getUuid() {
      return new Date().getTime()
    },
    handleDrop(e) {
      const key = e.dataTransfer.getData('key')
      if (!key) return
      const item = deepClone(this.configList[key])
      //时间戳作为uuid
      item.uuid = this.getUuid()
      this.setDropElementPosition(e, item)
      this.setCurComponent(item)
      this.pageData.elements.push(item)
    },
    setDropElementPosition(e, item) {
      const { top, left, width, height } = document
        .querySelector('#main')
        .getBoundingClientRect()

      // 计算相对于 main 容器的坐标
      let currentLeft = ((e.clientX - left) / width) * this.dimensions.width
      let currentTop = ((e.clientY - top) / height) * this.dimensions.height

      // 从组件配置中读取 move 属性，判断是否需要考虑背景图 transform
      const canMove = item.configMap?.move?.value ?? false
      if (canMove) {
        const { scale, left, top } = this.bgTransform
        currentLeft = (currentLeft - left) / scale
        currentTop = (currentTop - top) / scale
      } else {
        currentLeft = Math.floor(currentLeft)
        currentTop = Math.floor(currentTop)
      }
      item.styleInfo.left = currentLeft + 'px'
      item.styleInfo.top = currentTop + 'px'
    },
    //粘贴组件
    pasteElement(e) {
      if (!Object.keys(this.clipBoardElement).length) {
        ElMessage.warning('未复制任何组件')
        return
      }
      //深拷贝保证多次连续粘贴不会互相影响
      const item = deepClone(this.clipBoardElement)
      item.uuid = this.getUuid()
      this.setDropElementPosition(e, item)
      this.setCurComponent(item)
      this.pageData.elements.push(item)
    },
    setCurComponent(item) {
      this.$emit('update:curComponent', item)
    },
    cancelCurComponent() {
      this.$emit('update:curComponent', {})
    },
    handleMouseUp() {
      document.removeEventListener('mousemove', this.showHoveredGridBg)
      document.removeEventListener('mouseup', this.handleMouseUp)
    },
    //删除组件
    deleteElement() {
      //在进行删除操作的时候，右键会将要删除的组件变为当前组件，故直接删除当前组件即可
      const index = this.pageData.elements.findIndex(
        (item) => item.uuid === this.curComponent.uuid
      )
      this.pageData.elements.splice(index, 1)
      //删除组件之后，将当前组件设为空
      this.cancelCurComponent()
    },
    //复制组件
    copyElement() {
      //在进行复制操作的时候，右键会将要复制的组件变为当前组件，故直接复制当前组件即可
      //深拷贝保证只复制当时的组件状态
      const element = deepClone(this.curComponent)
      this.clipBoardElement = element
    },
    handleActiveContextMenu() {
      const optionCopy = {
        text: '复制',
        handler: () => {
          this.copyElement()
        }
      }
      const optionPaste = {
        text: '粘贴',
        handler: (target, position) => {
          this.pasteElement(position)
        }
      }
      const optionDelete = {
        text: '删除',
        handler: () => {
          this.deleteElement()
        }
      }
      return [optionCopy, optionPaste, optionDelete]
    },
    handleContextMenu() {
      const optionPaste = {
        text: '粘贴',
        handler: (target, position) => {
          this.pasteElement(position)
        }
      }
      return [optionPaste]
    },
    // 背景图拖动相关方法
    handleBgMouseDown(e) {
      if (this.disableDragZoom) return
      this.isDraggingBg = true
      this.dragStartPos = { x: e.clientX, y: e.clientY }
      this.dragStartTransform = {
        left: this.bgTransform.left,
        top: this.bgTransform.top
      }
      document.addEventListener('mousemove', this.handleBgMouseMove)
      document.addEventListener('mouseup', this.handleBgMouseUp)
    },
    handleBgMouseMove(e) {
      if (!this.isDraggingBg) return
      // 取消之前的动画帧
      if (this.rafId) {
        cancelAnimationFrame(this.rafId)
      }
      // 使用 requestAnimationFrame 优化性能
      this.rafId = requestAnimationFrame(() => {
        const deltaX = Math.round(
          ((e.clientX - this.dragStartPos.x) / this.mainWidth) *
            this.dimensions.width
        )
        const deltaY = Math.round(
          ((e.clientY - this.dragStartPos.y) / this.mainHeight) *
            this.dimensions.height
        )
        this.bgTransform.left = this.dragStartTransform.left + deltaX
        this.bgTransform.top = this.dragStartTransform.top + deltaY
      })
    },
    handleBgMouseUp() {
      this.isDraggingBg = false
      // 清理动画帧
      if (this.rafId) {
        cancelAnimationFrame(this.rafId)
        this.rafId = null
      }
      document.removeEventListener('mousemove', this.handleBgMouseMove)
      document.removeEventListener('mouseup', this.handleBgMouseUp)
    },
    // 背景图缩放方法
    handleBgWheel(e) {
      if (this.disableDragZoom) return
      const { top, left } = document
        .querySelector('#main')
        .getBoundingClientRect()
      // 获取鼠标相对于容器的像素坐标
      const mouseX = e.clientX - left
      const mouseY = e.clientY - top

      // 将鼠标的屏幕像素坐标转换为设计稿坐标
      const designMouseX = (mouseX / this.mainWidth) * this.dimensions.width
      const designMouseY = (mouseY / this.mainHeight) * this.dimensions.height

      // 计算缩放前鼠标位置对应的背景图坐标（设计稿坐标系）
      const oldScale = this.bgTransform.scale
      const bgX = (designMouseX - this.bgTransform.left) / oldScale
      const bgY = (designMouseY - this.bgTransform.top) / oldScale

      // 向上滚动(deltaY < 0)放大，向下滚动(deltaY > 0)缩小
      const delta = e.deltaY > 0 ? -0.5 : 0.5
      const newScale = Math.max(1, Math.min(20, oldScale + delta))

      // 计算新的偏移量，使鼠标位置保持在背景图的同一点上
      this.bgTransform.left = designMouseX - bgX * newScale
      this.bgTransform.top = designMouseY - bgY * newScale
      this.bgTransform.scale = newScale
    }
  }
}
</script>
