export function useVideoFlush(flvPlayer: any) {
  const delay = 5000

  const flush = () => {
    flvPlayer.value.flush()
    console.log('视频进度已更新')
  }

  //节流函数
  const throttle = (fn: () => void, interval: number) => {
    let lastTime = 0
    function _throttle() {
      const nowTime = new Date().getTime()
      const restTime = interval - (nowTime - lastTime)
      if (restTime < 0 && document.visibilityState === 'visible') {
        fn()
        lastTime = nowTime
      }
    }
    return _throttle
  }

  let videoFlush: null | (() => void) = throttle(flush, delay)

  const browserSwitch = () => {
    if (document.visibilityState === 'visible' && flvPlayer.value) {
      //页面可见时，进度刷新
      flush()
    }
  }

  const addVideoFlushWatch = () => {
    document.addEventListener('webkitvisibilitychange', browserSwitch)
  }
  const removeVideoFlushWatch = () => {
    document.removeEventListener('webkitvisibilitychange', browserSwitch)
    //销毁闭包
    videoFlush = null
  }

  return { addVideoFlushWatch, removeVideoFlushWatch, videoFlush }
}
