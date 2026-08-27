<style lang="less" scoped>
.component-wrap {
  position: absolute;
}
</style>

<template>
  <!-- 
    <div class="component-wrap" @mousedown.stop="handleMove">
    <slot></slot>
  </div>
  -->
  <div class="component-wrap">
    <slot></slot>
  </div>
</template>

<script>
export default {
  props: {
    styleInfo: {
      type: Object,
      required: true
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
    scale: {
      type: Boolean,
      required: true
    }
  },
  computed: {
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
  methods: {
    // 处理组件移动
    handleMove($event) {
      const left = this.left
      const top = this.top
      const fun = ({ chaX, chaY }) => {
        // eslint-disable-next-line vue/no-mutating-props
        this.styleInfo.left = left + chaX + 'px'
        // eslint-disable-next-line vue/no-mutating-props
        this.styleInfo.top = top + chaY + 'px'
      }
      this.handleComponentDrag($event, fun)
    },
    handleComponentDrag($event, fun) {
      const { width, height } = document
        .querySelector('.screen')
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
        document.removeEventListener('mousemove', handleMouseMove)
        document.removeEventListener('mouseup', handleMouseUp)
      }
      document.addEventListener('mousemove', handleMouseMove)
      document.addEventListener('mouseup', handleMouseUp)
    }
  }
}
</script>
