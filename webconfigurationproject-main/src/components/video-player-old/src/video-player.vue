<template>
  <div class="video-player" :style="{ width: width, height: height }">
    <video-wrap
      ref="videoWrapRef"
      :backgroundColor="backgroundColor"
      :backgroundText="backgroundText"
      :backgroundTextColor="backgroundTextColor"
      @restartPlay="error"
    ></video-wrap>
    <div class="video-action">
      <!--控制栏-->
      <video-control
        class="video-control"
        v-if="controlVisible"
        :draw-icon="drawIcon"
        :close-icon="Boolean(url) && closeIcon"
        @drawClick="drawClick"
        @closeClick="closeClick"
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
import { defineComponent, ref, watch, onUnmounted } from 'vue'
import videoWrap from './video-wrap/video-wrap.vue'
import drawAreaWrap from './draw-area/draw-area-wrap.vue'
import videoControl from './video-control/video-control.vue'
import local from '@/utils/cache'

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
    fullIcon: {
      type: Boolean,
      default: false
    }
  },
  setup(props, { emit }) {
    const url = ref<null | string>(null)
    const videoWrapRef = ref()
    let playTimer: any = null

    const play = (videoUrl: string) => {
      if (url.value) {
        const delay = local.getCache('play-delay') ?? 2
        playTimer = setTimeout(() => {
          videoWrapRef.value.play(videoUrl)
          url.value = videoUrl
        }, delay * 1000)
      } else {
        videoWrapRef.value.play(videoUrl)
        url.value = videoUrl
      }
    }

    const destroy = () => {
      if (playTimer) {
        clearTimeout(playTimer)
        playTimer = null
      }
      closeClick()
    }

    const zIndex = ref([0, 2, 1])

    const closeClick = () => {
      videoWrapRef.value.destroy()
      url.value = null
      emit('update:modelValue', [])
      emit('close')
    }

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

    onUnmounted(() => {
      if (playTimer) {
        clearTimeout(playTimer)
        playTimer = null
      }
    })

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
      error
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
