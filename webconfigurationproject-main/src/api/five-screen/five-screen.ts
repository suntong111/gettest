import myRequest from '../index'
import { IVideoResult } from './type'

export const videoListRequest = (queryInfo: any) => {
  return myRequest.get<IVideoResult>({
    url: '/webMims/screen/video',
    params: {
      ...queryInfo,
      screenType: 'screen6'
    }
  })
}

export const addVideoRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/screen/video',
    data: {
      ...queryInfo,
      screenType: 'screen6'
    }
  })
}
export const editVideoRequest = (queryInfo: any) => {
  return myRequest.put({
    url: '/webMims/screen/video',
    data: {
      ...queryInfo,
      screenType: 'screen6'
    }
  })
}
