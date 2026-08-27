export function useTime() {
  const getCurrentTime = () => {
    const nowDate = new Date()
    const nowYear = nowDate.getFullYear()
    const nowMonth = nowDate.getMonth() + 1
    const nowDay = nowDate.getDate()
    const nowHours = nowDate.getHours()
    const nowMinutes = nowDate.getMinutes()
    const nowSeconds = nowDate.getSeconds()

    const year = nowYear
    const month = nowMonth < 10 ? '0' + nowMonth : nowMonth
    const day = nowDay < 10 ? '0' + nowDay : nowDay
    const hours = nowHours < 10 ? '0' + nowHours : nowHours
    const minutes = nowMinutes < 10 ? '0' + nowMinutes : nowMinutes
    const seconds = nowSeconds < 10 ? '0' + nowSeconds : nowSeconds

    return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
  }
  return { getCurrentTime }
}
