export function getYear(date: Date) {
  return date.getFullYear()
}
export function getMonth(date: Date) {
  let month: string | number = date.getMonth() + 1
  month = month < 10 ? '0' + month : month
  return month
}
export function getDay(date: Date) {
  let day: string | number = date.getDate()
  day = day < 10 ? '0' + day : day
  return day
}
export function getHours(date: Date) {
  let day: string | number = date.getHours()
  day = day < 10 ? '0' + day : day
  return day
}
export function getMinutes(date: Date) {
  let day: string | number = date.getMinutes()
  day = day < 10 ? '0' + day : day
  return day
}
export function getSeconds(date: Date) {
  let day: string | number = date.getSeconds()
  day = day < 10 ? '0' + day : day
  return day
}

export function getDateTime() {
  const nowDays = new Date()
  return `${getYear(nowDays)}/${getMonth(nowDays)}/${getDay(
    nowDays
  )} ${getHours(nowDays)}:${getMinutes(nowDays)}:${getSeconds(nowDays)}`
}
