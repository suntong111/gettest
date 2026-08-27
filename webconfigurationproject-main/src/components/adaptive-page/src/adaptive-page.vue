<template>
  <div
    class="autoResolution"
    :style="{
      width: autoWidth + 'px',
      height: autoHeight + 'px',
      transform: 'translate(-50%,-50%) scale(' + autoScale + ')'
    }"
  >
    <slot></slot>
  </div>
</template>

<script>
export default {
  name: 'AdaptivePage',
  props: {
    customWidth: {
      type: Number
    },
    customHeight: {
      type: Number
    }
  },
  data() {
    return {
      designWidth: 1920,
      designHeight: 1080,
      screenWidth: this.customWidth ?? window.innerWidth,
      screenHeight: this.customHeight ?? window.innerHeight
    }
  },
  computed: {
    autoWidth() {
      return this.designWidth
    },
    autoHeight() {
      return this.designHeight
    },
    autoScale() {
      return Math.min(
        this.screenWidth / this.designWidth,
        this.screenHeight / this.designHeight
      )
    }
  },
  watch: {
    customWidth() {
      if (this.customWidth) {
        this.screenWidth = this.customWidth
      }
    },
    customHeight() {
      if (this.customHeight) {
        this.screenHeight = this.customHeight
      }
    }
  },
  mounted() {
    window.addEventListener('resize', this.handleResize)
  },
  beforeUnmount() {
    window.removeEventListener('resize', this.handleResize)
  },
  methods: {
    handleResize() {
      if (this.customWidth && this.customHeight) {
        return
      }
      this.screenWidth = window.innerWidth
      this.screenHeight = window.innerHeight
    }
  }
}
</script>

<style lang="less" scoped>
.autoResolution {
  position: absolute;
  left: 50%;
  top: 50%;
}
</style>
