export function useVideoRecord(videoRef: any) {
  let canvasContext: any
  let mediaRecorder: any
  let chunks: any
  let frameId: any

  const videoRecordStart = () => {
    const canvas = document.createElement('canvas')
    canvas.width = videoRef.clientWidth
    canvas.height = videoRef.clientHeight

    const frameRate = 60
    const encodeType = 'video/webm;codecs=vp8'

    //设置画布背景
    canvasContext = canvas.getContext('2d')
    canvasContext.fillStyle = 'deepskyblue'
    canvasContext.fillRect(0, 0, canvas.width, canvas.height)

    //canvas方式。创建MediaRecorder，设置媒体参数
    const stream = canvas.captureStream(frameRate)
    mediaRecorder = new MediaRecorder(stream, {
      mimeType: encodeType
    })

    //收集录制数据
    mediaRecorder.ondataavailable = (e: any) => {
      chunks.push(e.data)
      download()
    }
    mediaRecorder.start()
    drawFrame()
  }
  const drawFrame = () => {
    canvasContext.drawImage(
      videoRef,
      0,
      0,
      videoRef.clientWidth,
      videoRef.clientHeight
    )
    frameId = requestAnimationFrame(drawFrame)
  }
  const videoRecordStop = () => {
    mediaRecorder.stop()
    cancelAnimationFrame(frameId)
  }
  const download = () => {
    const blob = new Blob(chunks)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = getCurrentTime() + '.webm'
    link.style.display = 'none'
    document.body.appendChild(link)
    link.click()
    link.remove()
    chunks = []
  }
  const getCurrentTime = () => {
    const now = new Date()
    const year = now.getFullYear()
    const month = now.getMonth() + 1
    const day = now.getDate()
    const hour = now.getHours()
    const minute = now.getMinutes()
    const second = now.getSeconds()
    return `${year}_${month}_${day}_${hour}_${minute}_${second}`
  }
  return { videoRecordStart, videoRecordStop }
}
