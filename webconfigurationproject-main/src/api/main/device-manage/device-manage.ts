import myRequest from '../../index'
import { IDeviceResult, IVmsResult } from './type'

const url = '/webMims/device'

export const list = (queryInfo?: any) => {
  return myRequest.get<IDeviceResult>({
    url,
    params: queryInfo
  })
}

export const add = (queryInfo: any) => {
  return myRequest.post({
    url,
    data: queryInfo
  })
}
export const edit = (queryInfo: any) => {
  return myRequest.put({
    url,
    data: queryInfo
  })
}
export const remove = (queryInfo: any) => {
  return myRequest.delete({
    url,
    params: queryInfo
  })
}
export const vmsListRequest = (queryInfo: any) => {
  return myRequest.get<IVmsResult>({
    url: '/webMims/vms',
    params: queryInfo
  })
}

//电池状态
export const batteryDetailRequest = (queryInfo?: any) => {
  return myRequest.get<any>({
    url: '/webMims/battery/status',
    params: queryInfo
  })
}

//电池配置
export const batteryConfigRequest = (queryInfo?: any) => {
  return myRequest.get<any>({
    url: '/webMims/battery',
    params: queryInfo
  })
}
export const editBatteryConfigRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/battery',
    data: queryInfo
  })
}
export const removeBatteryConfigRequest = (queryInfo: any) => {
  return myRequest.delete({
    url: '/webMims/battery',
    params: queryInfo
  })
}
export const maintenanceDischargeRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/battery/fangDian',
    params: queryInfo
  })
}
