import myRequest from '../index'

//报警统计
export const warningStatisticRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/taskData/todayDataByJobType',
    params: queryInfo
  })
}

//报警统计图表
export const warningStatisticChartRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/taskData/last7DaysCount',
    params: queryInfo
  })
}

//设备统计-设备类型
export const deviceTypesRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/deviceClass'
  })
}

//设备在线统计图表
export const deviceStatisticRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/device/count',
    params: queryInfo
  })
}

//区域设备统计图表
export const placeDevCountRequest = (queryInfo?: any) => {
  return myRequest.get<any>({
    url: '/webMims/device/placeDevCount',
    params: queryInfo
  })
}

//信息显示-启停通知
export const machineStatusRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/position/machineStatusRecord',
    params: queryInfo
  })
}

//组态文件上传
export const uploadScreenFileRequest = (params: any, data: any) => {
  return myRequest.post({
    url: '/webMims/screenConfigFile',
    params,
    data
  })
}

//组态文件获取
export const screenFileRequest = (params: any) => {
  return myRequest.get<any>({
    url: '/webMims/screenConfigFile',
    params
  })
}

//对讲参数设置
export const intercomRequest = (data: any) => {
  return myRequest.post<any>({
    url: '/vdm/playvoice',
    data
  })
}

//状态显示-煤机状态
export const machinePositionRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/position/machinePosition'
  })
}

//传感器列表获取
export const sensorListRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/detectorList'
  })
}

//传感器数据获取
export const sensorDataRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/detector',
    params: queryInfo
  })
}
