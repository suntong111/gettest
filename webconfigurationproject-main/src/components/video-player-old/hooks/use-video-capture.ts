export function useVideoCapture(videoRef: any) {
  //抓拍
  const capture = () => {
    const canvas: any = document.createElement('canvas')
    canvas.width = videoRef.clientWidth
    canvas.height = videoRef.clientHeight
    canvas
      .getContext('2d')
      .drawImage(videoRef, 0, 0, canvas.width, canvas.height)
    const img = canvas.toDataURL('image/jpg')
    const a = document.createElement('a')
    const event = new MouseEvent('click')
    a.download = getCurrentTime() + '.jpg'
    a.href = img
    a.dispatchEvent(event)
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
  return { capture }
}
