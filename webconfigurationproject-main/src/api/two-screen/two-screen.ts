import myRequest from '../index'
import { IPresetResult, IVideoResult } from './type'

//云台控制
export const ptzRequest = (queryInfo: any) => {
  return myRequest.post<any>({
    url: '/webMims/ptz',
    data: queryInfo
  })
}

//预置位列表获取
export const presetListRequest = (queryInfo: any) => {
  return myRequest.get<IPresetResult>({
    url: '/webMims/preset',
    params: queryInfo
  })
}

//预置位转到
export const goPresetRequest = (queryInfo: any) => {
  return myRequest.post<any>({
    url: '/webMims/preset',
    data: queryInfo
  })
}

//雨刷，灯光
export const auxiliaryRequest = (queryInfo: any) => {
  return myRequest.post<any>({
    url: '/webMims/auxiliary',
    data: queryInfo
  })
}

export const videoListRequest = (queryInfo: any) => {
  return myRequest.get<IVideoResult>({
    url: '/webMims/screen/video',
    params: queryInfo
  })
}

export const addVideoRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/screen/video',
    data: queryInfo
  })
}
export const editVideoRequest = (queryInfo: any) => {
  return myRequest.put({
    url: '/webMims/screen/video',
    data: queryInfo
  })
}
export const removeVideoRequest = (queryInfo: any) => {
  return myRequest.delete({
    url: '/webMims/screen/video',
    params: queryInfo
  })
}

export const ruleListRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/behaviorJobDevice',
    params: queryInfo
  })
}

// 一键配置视频
export const batchAddVideoRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/screen/videoList',
    data: queryInfo
  })
}

// 设置用户的分屏数量
export const editUserVideoConfigRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/screen/userSplit',
    data: queryInfo
  })
}

// 获取用户的分屏数量
export const userVideoConfigListRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/screen/userSplit',
    params: queryInfo
  })
}
