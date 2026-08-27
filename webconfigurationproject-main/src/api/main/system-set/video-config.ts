import myRequest from '@/api'

export const videoConfigRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/screen/videoSplit'
  })
}

export const editVideoConfigRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/screen/videoSplit',
    data: queryInfo
  })
}
