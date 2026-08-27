<template>
  <div class="video-player" :style="{ width: width, height: height }">
    <video-wrap
      ref="videoWrapRef"
      :backgroundColor="backgroundColor"
      :backgroundText="backgroundText"
      :backgroundTextColor="backgroundTextColor"
      :mediaSource="mediaSource"
      :mediaConfig="mediaConfig"
      :closeFlush="closeFlush"
      :videoControls="videoControls"
      @restartPlay="error"
    ></video-wrap>

    <!--控制栏-->
    <video-control
      class="video-control"
      v-if="controlVisible"
      :draw-icon="drawIcon"
      :close-icon="Boolean(url) && closeIcon"
      :full-icon="Boolean(url) && fullIcon"
      @drawClick="drawClick"
      @closeClick="closeClick"
      @fullClick="fullClick"
    ></video-control>
    <!--
      绘制区域
      当控制栏隐藏后，才可以绘制，以防止控制栏元素遮盖
    -->
    <draw-area-wrap
      v-if="drawIcon"
      :class="['draw-area', { 'draw-area-disabled': controlVisible }]"
      :modelValue="area"
      @change="handleAreaChange"
      :limit="drawLimit"
      @endDraw="endDraw"
    ></draw-area-wrap>
  </div>
</template>

<script lang="ts">
import { defineComponent, ref, watch } from 'vue'
import videoWrap from './video-wrap/video-wrap.vue'
import drawAreaWrap from './draw-area/draw-area-wrap.vue'
import videoControl from './video-control/video-control.vue'

export default defineComponent({
  name: 'VideoPlayer',
  components: { videoWrap, drawAreaWrap, videoControl },
  emits: ['close', 'update:modelValue', 'error'],
  props: {
    modelValue: {
      type: Array,
      default: () => {
        return []
      }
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
    closeIcon: {
      type: Boolean,
      default: true
    },
    fullIcon: {
      type: Boolean,
      default: false
    },
    drawLimit: {
      type: Number,
      default: 4
    },
    backgroundColor: {
      type: String
    },
    backgroundText: {
      type: String
    },
    backgroundTextColor: {
      type: String
    },
    //媒体源配置
    mediaSource: {
      type: Object
    },
    //媒体配置
    mediaConfig: {
      type: Object
    },
    //关闭视频进度刷新
    closeFlush: {
      type: Boolean
    },
    videoControls: {
      type: Boolean
    }
  },
  setup(props, { emit }) {
    const url = ref<null | string>(null)
    const videoWrapRef = ref()

    const play = (videoUrl: string) => {
      url.value = videoUrl
      videoWrapRef.value.play(videoUrl)
    }

    const destroy = () => {
      videoWrapRef.value.destroy()
    }

    const zIndex = ref([0, 2, 1])

    const closeClick = () => {
      videoWrapRef.value.destroy()
      url.value = null
      emit('close')
    }

    //控制层显示
    const controlVisible = ref(true)

    //开始绘制
    const drawClick = () => {
      controlVisible.value = false
    }
    //结束绘制
    const endDraw = () => {
      controlVisible.value = true
    }

    const fullClick = () => {
      videoWrapRef.value.full()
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
      play,
      destroy,
      videoWrapRef,
      zIndex,
      closeClick,
      drawClick,
      controlVisible,
      area,
      endDraw,
      handleAreaChange,
      error,
      fullClick
    }
  }
})
</script>

<style lang="less" scoped>
.video-player {
  position: relative;
  //background-color: #e2eaf7;
  .video-action {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    //height: 100%;
  }
  //控制层必须在绘制层之上
  .video-control {
    z-index: 2;
  }
  .draw-area {
    z-index: 1;
  }
  .draw-area-disabled {
    pointer-events: none;
  }
}
</style>
