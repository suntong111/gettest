export function useVideoFull(videoRef: any) {
  const openFullVideo = () => {
    const element = videoRef.value
    if (element.requestFullscreen) {
      element.requestFullscreen()
    } else if (element.mozRequestFullScreen) {
      element.mozRequestFullScreen()
    } else if (element.msRequestFullscreen) {
      element.msRequestFullscreen()
    } else if (element.oRequestFullscreen) {
      element.oRequestFullscreen()
    } else if (element.webkitRequestFullscreen) {
      element.webkitRequestFullScreen()
    } else {
      console.log("can't find full screen method")
    }
  }

  return { openFullVideo }
}
