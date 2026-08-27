<style lang="less" scoped>
#componentWrap {
  position: absolute;
  border: 2px solid transparent;

  &:hover {
    border: 2px dashed red;
  }
  .icon {
    position: absolute;
    transform: translate(-50%, -50%);
    width: 40px;
    height: 40px;
    padding: 4px;
    border-radius: 50%;
    background-color: #ff6347;
    color: #ffffff;
    display: none;
  }
  .left {
    left: 0;
    top: 50%;
    cursor: ew-resize;
  }
  .right {
    left: 100%;
    top: 50%;
    cursor: ew-resize;
  }
  .top {
    left: 50%;
    top: 0;
    cursor: ns-resize;
  }
  .bottom {
    left: 50%;
    top: 100%;
    cursor: ns-resize;
  }
  .mask {
    position: absolute;
    width: 100%;
    height: 100%;
    left: 0;
    top: 0;
    cursor: move;
  }
  &.active {
    & {
      border: 2px solid red;
    }
    .icon {
      display: inline-block;
    }
  }
  .lock {
    transform: translate(0, 0);
    background-color: #666666;
    right: 0px;
    top: -50px;
    cursor: pointer;
  }
}
</style>
<template>
  <div id="componentWrap" :class="{ active: active }">
    <slot></slot>
    <div class="mask" @mousedown="handleMove" v-show="!hideMask"></div>
    <div class="icon top" @mousedown.stop="handleSize($event, 'top')">
      <ArrowUpBold />
    </div>
    <div class="icon right" @mousedown.stop="handleSize($event, 'right')">
      <ArrowRightBold />
    </div>
    <div class="icon bottom" @mousedown.stop="handleSize($event, 'bottom')">
      <ArrowDownBold />
    </div>
    <div class="icon left" @mousedown.stop="handleSize($event, 'left')">
      <ArrowLeftBold />
    </div>
    <div class="icon lock" v-if="isShowLock" @click.stop="changeHideMask">
      <Lock v-show="!hideMask" />
      <Unlock v-show="hideMask" />
    </div>
  </div>
</template>

<script>
import {
  ArrowUpBold,
  ArrowRightBold,
  ArrowDownBold,
  ArrowLeftBold,
  Unlock,
  Lock
} from '@element-plus/icons-vue'
export default {
  components: {
    ArrowUpBold,
    ArrowRightBold,
    ArrowDownBold,
    ArrowLeftBold
  },
  data() {
    return {
      startX: 0,
      startY: 0,
      hideMask: false
    }
  },
  props: {
    active: {
      type: Boolean,
      default: false
    },
    styleInfo: {
      type: Object
    },
    clipBoardElement: {
      type: Object
    },
    screenWidth: {
      type: Number
    },
    screenHeight: {
      type: Number
    },
    name: {
      type: String
    },
    designWidth: {
      type: Number,
      default: 1920
    },
    designHeight: {
      type: Number,
      default: 1080
    },
    bgTransform: {
      type: Object,
      required: true
    },
    move: {
      type: Boolean,
      required: true
    },
    scale: {
      type: Boolean,
      required: true
    }
  },
  computed: {
    isShowLock() {
      return ['MyArea', 'MyCamera', 'MyMonitorPlayer'].includes(this.name)
    },
    width() {
      return Number(this.styleInfo.width.slice(0, -2))
    },
    height() {
      return Number(this.styleInfo.height.slice(0, -2))
    },
    left() {
      return Number(this.styleInfo.left.slice(0, -2))
    },
    top() {
      return Number(this.styleInfo.top.slice(0, -2))
    },
    bgScale() {
      return this.bgTransform.scale
    }
  },
  watch: {
    /**
     * 监听组件是否跟随背景图移动的配置变化
     * 当配置切换时，需要进行坐标系转换以保持组件在视觉上的位置不变
     */
    move() {
      const { scale, left: bgLeft, top: bgTop } = this.bgTransform
      const currentLeft = this.left
      const currentTop = this.top

      if (this.move) {
        const newLeft = (currentLeft - bgLeft) / scale
        const newTop = (currentTop - bgTop) / scale
        this.styleInfo.left = newLeft + 'px'
        this.styleInfo.top = newTop + 'px'
      } else {
        const newLeft = currentLeft * scale + bgLeft
        const newTop = currentTop * scale + bgTop
        this.styleInfo.left = newLeft + 'px'
        this.styleInfo.top = newTop + 'px'
      }
    }
  },
  methods: {
    //处理组件移动
    handleMove($event) {
      const left = this.left
      const top = this.top
      const fun = ({ chaX, chaY }) => {
        this.styleInfo.left = left + chaX + 'px'
        this.styleInfo.top = top + chaY + 'px'
      }
      this.handleComponentDrag($event, fun)
    },
    //处理组件尺寸
    handleSize($event, type) {
      let fun = null
      const left = this.left
      const width = this.width
      const top = this.top
      const height = this.height
      if (type === 'left') {
        fun = ({ chaX }) => {
          //移动到左边界的时候，图形不再变化
          if (!(left + chaX < 0)) {
            this.styleInfo.left = left + chaX + 'px'
            this.styleInfo.width = width - chaX + 'px'
          }
        }
      }
      if (type === 'right') {
        fun = ({ chaX }) => {
          this.styleInfo.width = width + chaX + 'px'
        }
      }
      if (type === 'top') {
        fun = ({ chaY }) => {
          //移动到上边界的时候，图形不再变化
          if (!(top + chaY < 0)) {
            this.styleInfo.top = top + chaY + 'px'
            this.styleInfo.height = height - chaY + 'px'
          }
        }
      }
      if (type === 'bottom') {
        fun = ({ chaY }) => {
          this.styleInfo.height = height + chaY + 'px'
        }
      }
      this.handleComponentDrag($event, fun)
    },
    handleComponentDrag($event, fun) {
      const { width, height } = document
        .querySelector('#main')
        .getBoundingClientRect()

      const handleMouseMove = (e) => {
        // 根据组件的 scale 属性决定是否应用 bgScale
        const scaleValue = this.scale ? this.bgScale : 1
        const chaX = Math.round(
          (((e.clientX - $event.clientX) / width) * this.designWidth) /
            scaleValue
        )
        const chaY = Math.round(
          (((e.clientY - $event.clientY) / height) * this.designHeight) /
            scaleValue
        )
        fun({
          chaX,
          chaY
        })
      }
      const handleMouseUp = (e) => {
        this.styleInfo['z-index'] = original
        document.removeEventListener('mousemove', handleMouseMove)
        document.removeEventListener('mouseup', handleMouseUp)
      }

      document.addEventListener('mousemove', handleMouseMove)
      document.addEventListener('mouseup', handleMouseUp)

      //移动组件同时将组件层级调为高，结束再调为原值
      const original = this.styleInfo['z-index']
      this.styleInfo['z-index'] = '2'
    },
    changeHideMask() {
      this.hideMask = !this.hideMask
    }
  }
}
</script>
