import myRequest from '../../index'
import { IImg, IJobTypesResult } from './type'

const url = '/webMims/behaviorJob'

export const list = (queryInfo: any) => {
  return myRequest.get<any>({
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
export const jobTypesRequest = () => {
  return myRequest.get<IJobTypesResult>({
    url: '/webMims/algorithm'
  })
}
export const imgRequest = (queryInfo: any) => {
  return myRequest.post<IImg>({
    url: '/webMims/photo',
    data: queryInfo
  })
}
