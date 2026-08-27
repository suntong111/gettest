<template>
  <div class="video-control">
    <div class="control-left">
      <!--绘制区域按钮-->
      <img
        class="icon icon-gap"
        title="区域绘制"
        v-if="drawIcon"
        :src="drawImg"
        @click.stop="drawClick"
      />
      <!--全屏按钮-->
      <img
        class="icon icon-gap"
        title="全屏"
        v-if="fullIcon"
        :src="fullImg"
        @click.stop="fullClick"
      />
    </div>
    <div class="control-right">
      <!--关闭按钮-->
      <img
        class="icon icon-close"
        title="关闭"
        v-if="closeIcon"
        :src="closeImg"
        @click.stop="closeClick"
      />
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'

export default defineComponent({
  emits: ['closeClick', 'drawClick', 'fullClick'],
  props: {
    drawIcon: {
      type: Boolean,
      default: false
    },
    closeIcon: {
      type: Boolean,
      default: false
    },
    fullIcon: {
      type: Boolean,
      default: false
    }
  },
  setup(props, { emit }) {
    // eslint-disable-next-line @typescript-eslint/no-var-requires
    const drawImg = require('../../image/shape.svg')
    // eslint-disable-next-line @typescript-eslint/no-var-requires
    //const drawActiveIcon = require('../../image/shape-active.svg')
    // eslint-disable-next-line @typescript-eslint/no-var-requires
    const closeImg = require('../../image/close.svg')
    // eslint-disable-next-line @typescript-eslint/no-var-requires
    const fullImg = require('../../image/full.svg')

    const closeClick = () => {
      emit('closeClick')
    }
    const drawClick = () => {
      emit('drawClick')
    }
    const fullClick = () => {
      emit('fullClick')
    }

    return { drawImg, closeImg, fullImg, closeClick, drawClick, fullClick }
  }
})
</script>

<style scoped lang="less">
.video-control {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  color: #ffffff;
  padding: 5px;
  .control-left,
  .control-right {
    padding: 6px;
    background-color: rgba(0, 0, 0, 0.5);
    border-radius: 20px 20px 20px 20px;
    display: flex;
    align-items: center;
  }
  .control-left:empty,
  .control-right:empty {
    display: none;
  }
  .control-left {
    float: left;
  }
  .control-right {
    float: right;
  }
  .icon {
    cursor: pointer;
  }
  .icon-gap {
    margin-left: 6px;
    margin-right: 6px;
  }
  .disable {
    //pointer-events: none;
    cursor: not-allowed;
  }
}
</style>
