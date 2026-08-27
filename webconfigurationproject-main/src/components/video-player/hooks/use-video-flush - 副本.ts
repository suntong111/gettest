export function useVideoFlush(flvPlayer: any) {
  let flushTimer: any

  const browserSwitch = () => {
    if (document.visibilityState === 'visible' && flvPlayer.value) {
      //页面可见时，进度刷新
      //flvPlayer.value.flush()
      //父组件重复调用play()，加新定时前先关闭之前的定时,防止出现flush为null的错误
      //intervalClose()
      //定时刷新视频
      interval()
    } else {
      //页面不可见时，关闭定时刷新
      intervalClose()
    }
  }
  const interval = () => {
    flushTimer = setInterval(() => {
      flvPlayer.value.flush()
    }, 5000)
  }
  const intervalClose = () => {
    flushTimer && clearInterval(flushTimer)
  }

  const openVideoFlush = () => {
    browserSwitch()
    document.addEventListener('webkitvisibilitychange', browserSwitch)
  }
  const closeVideoFlush = () => {
    document.removeEventListener('webkitvisibilitychange', browserSwitch)
    intervalClose()
  }

  return { openVideoFlush, closeVideoFlush }
}
