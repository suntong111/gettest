<template>
  <div class="img-draw-area" :style="{ width: width, height: height }">
    <img class="img" :src="src" />
    <div class="video-action">
      <!--控制栏-->
      <video-control
        class="video-control"
        v-if="controlVisible"
        :draw-icon="drawIcon"
        @drawClick="drawClick"
      ></video-control>
      <!--绘制区域-->
      <draw-area-wrap
        class="draw-area"
        :modelValue="area"
        @change="handleAreaChange"
        :limit="drawLimit"
        @endDraw="endDraw"
      ></draw-area-wrap>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, ref, watch } from 'vue'
import drawAreaWrap from './draw-area/draw-area-wrap.vue'
import videoControl from './video-control/video-control.vue'

export default defineComponent({
  name: 'ImgDrawArea',
  components: { drawAreaWrap, videoControl },
  emits: ['close', 'update:modelValue', 'error'],
  props: {
    modelValue: {
      type: Array,
      default: () => {
        return []
      }
    },
    src: {
      type: String,
      default: ''
    },
    width: {
      type: String,
      default: '100%'
    },
    height: {
      type: String,
      default: '100%'
    },
    drawIcon: {
      type: Boolean,
      default: false
    },
    drawLimit: {
      type: Number,
      default: 4
    }
  },
  setup(props, { emit }) {
    const url = ref<null | string>(null)

    const zIndex = ref([0, 2, 1])

    const controlVisible = ref(true)

    const drawClick = () => {
      controlVisible.value = false
    }
    const endDraw = () => {
      controlVisible.value = true
    }

    const area = ref()
    watch(
      () => props.modelValue,
      (newVal) => {
        if (newVal) {
          area.value = newVal
        } else {
          area.value = []
        }
      },
      {
        immediate: true
      }
    )
    const handleAreaChange = (val: any) => {
      emit('update:modelValue', val)
    }

    const error = () => {
      emit('error')
    }

    return {
      url,
      zIndex,
      drawClick,
      controlVisible,
      area,
      endDraw,
      handleAreaChange,
      error
    }
  }
})
</script>

<style lang="less" scoped>
.img-draw-area {
  position: relative;
  background-color: #e2eaf7;
  .img {
    width: 100%;
    height: 100%;
    display: block;
  }
  .video-action {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
  }
  //控制层必须在绘制层之上
  .video-control {
    z-index: 2;
  }
  .draw-area {
    z-index: 1;
  }
}
</style>
