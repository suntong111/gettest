export const deviceBrands = [
  { value: 'hk', label: '海康' },
  { value: 'dh', label: '大华' },
  { value: 'zn', label: '佐安' },
  { value: 'rtsp', label: 'rtsp' },
  { value: 'other', label: '第三方' }
]

export const deviceTypes = [
  {
    label: '摄像机',
    value: 'ipc'
  },
  {
    label: '门禁',
    value: 'faceIpc'
  },
  {
    label: 'NVR',
    value: 'NVR'
  }
]

export const deviceStatus = [
  {
    label: '在线',
    value: 'online'
  },
  {
    label: '离线',
    value: 'offline'
  }
]

export const protocolTypes = [
  {
    label: 'onvif',
    value: 'onvif'
  }
]

export const analysisTypes = [
  {
    label: '不分析',
    value: 0
  },
  {
    label: '前端分析',
    value: 1
  },
  {
    label: '后端视频分析',
    value: 2
  },
  {
    label: '后端图片分析',
    value: 3
  }
]

//日志状态
export const logStatus = [
  {
    label: '正常',
    value: 'success'
  },
  {
    label: '异常',
    value: 'fail'
  }
]

//违规处理情况
export const confirmStatus = [
  { value: 'yes', label: '已处理' },
  { value: 'no', label: '未处理' }
]

//周
export const weeks = [
  { value: '2', label: '星期一' },
  { value: '3', label: '星期二' },
  { value: '4', label: '星期三' },
  { value: '5', label: '星期四' },
  { value: '6', label: '星期五' },
  { value: '7', label: '星期六' },
  { value: '1', label: '星期日' }
]

//波特率
export const bauds = [
  { value: 2400, label: '2400' },
  { value: 4800, label: '4800' },
  { value: 9600, label: '9600' },
  { value: 14400, label: '14400' },
  { value: 19200, label: '19200' }
]

//数据位
export const datas = [
  { value: 6, label: '6' },
  { value: 7, label: '7' },
  { value: 8, label: '8' }
]

//停止位
export const stops = [
  { value: 2, label: '1' },
  { value: 3, label: '1.5' },
  { value: 4, label: '2' }
]

//奇偶校验
export const paritys = [
  { value: 'N', label: 'N' },
  { value: 'O', label: 'O' },
  { value: 'E', label: 'E' }
]

//传感器类型
export const detectorTypes = [
  { value: 1, label: '温度' },
  { value: 2, label: '湿度' },
  { value: 3, label: '空开' },
  { value: 4, label: '水浸' },
  { value: 5, label: '烟感' },
  { value: 6, label: '水表' },
  { value: 7, label: '电表' },
  { value: 8, label: '一氧化碳' },
  { value: 9, label: '气表' },
  { value: 15, label: 'PM2.5' },
  { value: 16, label: '甲烷' },
  { value: 30, label: '紫外线空开' },
  { value: 31, label: '筷子消毒机空开' },
  { value: 32, label: '消毒柜空开' }
]

// 报警等级
export const alarmLevels = [
  { value: 1, label: '重大风险' },
  { value: 2, label: '高风险' },
  { value: 3, label: '中风险' },
  { value: 4, label: '低风险' }
]
