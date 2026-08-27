export interface IAlarm {
  uuid: string
  jobId: string
  jobType: string
  createTime: string
  status: string
  deviceIp: string
  deviceName: string
  detBox: {
    x: number
    y: number
    w: number
    h: number
    score: number
    class: number
  }[]
  content: string
  md5: string
}

export interface IAlarmResult {
  total: number
  taskDataList: IAlarm[]
}
