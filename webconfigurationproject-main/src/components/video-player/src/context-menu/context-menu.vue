<template>
  <div
    class="context-menu"
    @contextmenu.prevent="show"
    title="右键查看更多操作"
  >
    <div v-show="visible" class="menu-wrap" @click.stop="close">
      <div class="menu-list" :style="style">
        <div
          v-for="(item, index) in options"
          :key="index"
          class="context-menu-item"
          @click.stop="clickHandler(item.onClick)"
        >
          {{ item.text }}
        </div>
      </div>
    </div>
    <slot></slot>
  </div>
</template>

<script>
export default {
  name: 'ContextMenu',
  data() {
    return {
      visible: false,
      style: {},
      e: null
    }
  },
  props: {
    options: {
      type: Array,
      default: () => {
        return []
      }
    }
  },
  emits: ['menu-show'],
  methods: {
    close() {
      this.visible = false
    },
    clickHandler(onClick) {
      if (typeof onClick === 'function') {
        onClick(this.e)
      }
      this.close()
    },
    show(e) {
      this.$emit('menu-show', e)
      this.e = e
      this.style = {
        left: e.offsetX + 'px',
        top: e.offsetY + 'px'
      }
      this.visible = true
    }
  }
}
</script>

<style scoped lang="less">
.context-menu {
  position: absolute;
  width: 100%;
  height: 100%;
  .menu-wrap {
    position: absolute;
    width: 100%;
    height: 100%;
    z-index: 998;
    .menu-list {
      position: absolute;
      background-color: #ffffff;
      border-radius: 1px;
      box-shadow: 0 0.5em 1em 0 rgba(0, 0, 0, 0.1);
      z-index: 999;

      .context-menu-item {
        width: 110px;
        height: 32px;
        line-height: 32px;
        font-size: 14px;
        padding-left: 10px;
        &:hover {
          background-color: #007aff;
          color: #fff;
          cursor: pointer;
        }
      }
    }
  }
}
</style>
