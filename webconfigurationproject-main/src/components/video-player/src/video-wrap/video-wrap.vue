<template>
  <div
    class="video-wrap"
    :style="{ backgroundColor: backgroundColor }"
    @contextmenu.prevent="copyVideoUrl"
  >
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
import { useVideoFull } from '../../hooks/use-video-full'
import mpegts from '../../js/mpegts.js'
import { ElMessage } from 'element-plus'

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
  setup(props) {
    const videoRef = ref()
    const flvPlayer = ref()
    const currentVideoUrl = ref('')
    //0:视频未播时，1：视频加载时，2:视频加载完成
    let state = ref(0)

    // 存储事件监听器引用，用于正确移除
    const errorHandler = (e: any) => {
      console.log('视频出错', e)
    }

    const loadingCompleteHandler = () => {
      console.log('缓冲结束')
    }

    const statisticsInfoHandler = () => {
      // 延迟检测和自动追帧
      if (videoRef.value && !videoRef.value.paused) {
        const buffered = videoRef.value.buffered
        if (buffered.length > 0) {
          const currentTime = videoRef.value.currentTime
          const bufferedEnd = buffered.end(buffered.length - 1)
          const delay = bufferedEnd - currentTime
          // 如果延迟超过3秒，主动跳转到最新位置
          if (delay > 3) {
            console.log(`检测到延迟 ${delay.toFixed(2)}s，执行追帧`)
            videoRef.value.currentTime = bufferedEnd - 0.5
          }
        }
      }
    }

    const play = (videoUrl: string) => {
      //如果已有视频在播放，那么先进行销毁
      if (flvPlayer.value) {
        destroy()
      }
      currentVideoUrl.value = videoUrl
      state.value = 1

      if (mpegts.isSupported()) {
        flvPlayer.value = mpegts.createPlayer(
          {
            type: 'flv',
            url: videoUrl,
            isLive: true,
            ...props.mediaSource
          },
          {
            // 禁用缓冲区以减少延迟
            enableStashBuffer: false,
            stashInitialSize: 128,

            // 更激进的缓冲区清理策略
            autoCleanupMaxBackwardDuration: 3,
            autoCleanupMinBackwardDuration: 2,

            // 禁用工作线程，避免 Worker 初始化失败
            enableWorker: false,

            // 延迟控制
            fixAudioTimestampGap: true,

            // 实时流优化
            lazyLoad: false,
            lazyLoadMaxDuration: 3 * 60,
            lazyLoadRecoverDuration: 30,

            ...props.mediaConfig
          }
        )
        flvPlayer.value.attachMediaElement(videoRef.value)

        // 使用命名函数引用注册事件监听器
        flvPlayer.value.on('error', errorHandler)
        flvPlayer.value.on('loading_complete', loadingCompleteHandler)
        flvPlayer.value.on('statistics_info', statisticsInfoHandler)

        flvPlayer.value.load() //加载
        flvPlayer.value
          .play()
          .then(() => {
            state.value = 2
          })
          .catch((err: any) => {
            console.log('播放异常', err)
          })
      }
    }
    const destroy = () => {
      if (flvPlayer.value) {
        // 正确移除事件监听器，传入函数引用
        flvPlayer.value.off('error', errorHandler)
        flvPlayer.value.off('loading_complete', loadingCompleteHandler)
        flvPlayer.value.off('statistics_info', statisticsInfoHandler)
        flvPlayer.value.pause()
        flvPlayer.value.unload()
        flvPlayer.value.detachMediaElement()
        flvPlayer.value.destroy()
        flvPlayer.value = undefined
        state.value = 0
      }

      // 清理 video 元素资源
      if (videoRef.value) {
        videoRef.value.pause()
        videoRef.value.removeAttribute('src')
        videoRef.value.load() // 重置 video 元素
      }
      currentVideoUrl.value = ''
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

    const copyVideoUrl = async () => {
      if (!currentVideoUrl.value) {
        ElMessage.warning('暂无视频流地址')
        return
      }
      try {
        await navigator.clipboard.writeText(currentVideoUrl.value)
        ElMessage.success(`视频流地址已复制：${currentVideoUrl.value}`)
      } catch {
        const textArea = document.createElement('textarea')
        textArea.value = currentVideoUrl.value
        textArea.style.position = 'fixed'
        textArea.style.opacity = '0'
        document.body.appendChild(textArea)
        textArea.focus()
        textArea.select()
        try {
          const copySuccess = document.execCommand('copy')
          if (copySuccess) {
            ElMessage.success(`视频流地址已复制：${currentVideoUrl.value}`)
          } else {
            ElMessage.error('复制失败')
          }
        } catch {
          ElMessage.error('复制失败')
        } finally {
          document.body.removeChild(textArea)
        }
      }
    }

    return {
      videoRef,
      play,
      destroy,
      state,
      flvPlayer,
      full,
      copyVideoUrl
    }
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
