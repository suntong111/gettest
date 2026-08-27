import myRequest from '../index'
import { videoType } from './type'

const url = '/webMims/video'

export const playRequest = (queryInfo?: videoType) => {
  return myRequest.post<any>({
    url,
    data: {
      cmd: 'play',
      subType: 'sub',
      pushModel: 'lan',
      ...queryInfo
    }
  })
}
