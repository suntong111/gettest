import myRequest from '../../index'
import { IAlarmResult } from './type'

const url = '/webMims/taskData'

export const list = (queryInfo: any) => {
  return myRequest.get<IAlarmResult>({
    url,
    params: queryInfo
  })
}

// 报警处理
export const edit = (data: any) => {
  return myRequest.put<any>({
    url,
    data
  })
}

export const download = (queryInfo: any) => {
  return myRequest.get({
    url: '/webMims/taskDataExport',
    params: queryInfo,
    responseType: 'blob'
  })
}

// 大数据分析
export const bigDataAnalysisRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/taskData/bigDataAnalysis',
    params: queryInfo
  })
}

// 报警统计图表
export const chartShowsRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/taskData/chartShows',
    params: queryInfo
  })
}

// 当日报警统计
export const todayAlarmLevelRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/taskData/todayAlarmLevel'
  })
}
