import myRequest from '../../index'

const url = '/webMims/place'

export const list = (queryInfo?: any) => {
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
