<template>
  <div class="video-wrap" :style="{ backgroundColor: backgroundColor }">
    <video ref="videoRef" class="video" muted :controls="videoControls"></video>
    <!--视频默认显示-->
    <span
      class="video-default"
      v-show="state === 0"
      :style="{ color: backgroundTextColor }"
      >{{ backgroundText }}</span
    >
    <!--视频加载显示-->
    <div class="video-loading" v-show="state == 1">
      <img class="icon" src="../../image/loading.svg" />
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, onUnmounted, ref } from 'vue'
//import * as flvjs from '../../js/flv.js'
import * as flvjs from '../../js/mpegts.js'
import { useVideoFlush } from '../../hooks/use-video-flush'
import { useVideoFull } from '../../hooks/use-video-full'

export default defineComponent({
  props: {
    backgroundColor: {
      type: String,
      default: '#e2eaf7'
    },
    backgroundText: {
      type: String,
      default: '无视频'
    },
    backgroundTextColor: {
      type: String,
      default: '#C1CDE2'
    },
    mediaSource: {
      type: Object,
      default: () => {
        return {}
      }
    },
    mediaConfig: {
      type: Object,
      default: () => {
        return {}
      }
    },
    closeFlush: {
      type: Boolean,
      default: false
    },
    videoControls: {
      type: Boolean,
      default: false
    }
  },
  setup(props, { emit }) {
    const videoRef = ref()
    const flvPlayer = ref()
    //0:视频未播时，1：视频加载时，2:视频加载完成
    let state = ref(0)

    const { addVideoFlushWatch, removeVideoFlushWatch, videoFlush } =
      useVideoFlush(flvPlayer)

    let errorTimer: number | null
    const play = (videoUrl: string) => {
      //如果已有视频在播放，那么先进行销毁
      if (flvPlayer.value) {
        destroy()
      }
      state.value = 1
      if ((flvjs as any).isSupported()) {
        flvPlayer.value = (flvjs as any).createPlayer(
          {
            type: 'flv',
            url: videoUrl,
            isLive: true,
            ...props.mediaSource
          },
          {
            enableStashBuffer: false,
            stashInitialSize: 128,
            autoCleanupMaxBackwardDuration: 2,
            autoCleanupMinBackwardDuration: 2,
            ...props.mediaConfig
          }
        )
        flvPlayer.value.attachMediaElement(videoRef.value)
        flvPlayer.value.on('error', (e: any) => {
          console.log('video player error:', e)
          errorTimer = setTimeout(() => {
            console.log('视频出错，已重新拉流')
            emit('restartPlay')
            errorTimer = null
          }, 5000)
        })
        flvPlayer.value.on('loading_complete', () => {
          console.log('缓冲结束，已重新拉流')
          emit('restartPlay')
        })

        let prevDecodedFrames = 0
        let sameCount = 0
        flvPlayer.value.on('statistics_info', (e: any) => {
          //console.log('丢帧：', e.droppedFrames)
          //console.log('解码帧：', e.decodedFrames)
          if (e.droppedFrames > 0) {
            if (!props.closeFlush) {
              videoFlush()
            }
          }
          if (prevDecodedFrames === e.decodedFrames) {
            if (sameCount >= 10) {
              console.log('视频卡顿，已重新拉流')
              emit('restartPlay')
              sameCount = 0
            } else {
              sameCount++
              //console.log('视频卡顿次数', sameCount)
            }
          } else {
            sameCount = 0
          }
          prevDecodedFrames = e.decodedFrames
        })
        flvPlayer.value.load() //加载
        flvPlayer.value
          .play()
          .then(() => {
            state.value = 2
            if (!props.closeFlush) {
              addVideoFlushWatch()
            }
          })
          .catch((err: any) => {
            console.log('播放失败', err)
          })
      }
    }
    const destroy = () => {
      if (flvPlayer.value) {
        removeVideoFlushWatch()
        errorTimer && clearTimeout(errorTimer)
        flvPlayer.value.pause()
        flvPlayer.value.unload()
        flvPlayer.value.detachMediaElement()
        flvPlayer.value.destroy()
        flvPlayer.value = undefined
        state.value = 0
      }
    }
    onUnmounted(() => {
      if (flvPlayer.value) {
        destroy()
      }
    })

    //视频全屏
    const { openFullVideo } = useVideoFull(videoRef)
    const full = () => {
      openFullVideo()
    }

    return { videoRef, play, destroy, state, flvPlayer, full }
  }
})
</script>

<style scoped lang="less">
.video-wrap {
  //跳出文档流,铺满父级容器
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  .video {
    object-fit: fill;
    display: block;
    //跳出文档流,铺满父级容器
    //position: absolute;
    //top: 0;
    //left: 0;
    width: 100%;
    height: 100%;
  }
  .video-default {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: 24px;
    font-weight: 700;
  }
  .video-loading {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    .icon {
      animation: bounce 1.5s linear infinite;
    }
  }
}
@keyframes bounce {
  0% {
    transform: rotate(0deg);
  }
  100% {
    transform: rotate(360deg);
  }
}
</style>
