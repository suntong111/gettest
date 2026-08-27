export interface IDevice {
  uuid: string
  deviceId: string
  channelNum: number
  protocolType: string
  ip: string
  port: number
  userName: string
  password: string
  deviceName: string
  deviceType: string
  manufacturer: string
  vmsUrl: string
  analysisType: string
  status: string
  createTime: string
  modifyTime: string
  jobUuId: string
}

export interface IDeviceResult {
  total: number
  deviceInfoList: IDevice[]
}

export interface IJobTypesResult {
  total: number
  list: string[]
}

export interface IImg {
  url: string
}

export interface IVmsResult {
  total: number
  vmsUrlList: string[]
}
