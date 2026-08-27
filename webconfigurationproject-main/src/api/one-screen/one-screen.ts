import myRequest from '../index'

//初次启动，获取前护帮视频
export const safeVideoRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/position/machinePosition'
  })
}

//初次启动，获取报警视频
export const alarmVideoRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/screen/lastAlarmVideo'
  })
}
