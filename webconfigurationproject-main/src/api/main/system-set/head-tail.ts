import myRequest from '@/api'

export const headTailVideoRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/screen/headTailVideo'
  })
}

export const editHeadTailVideoRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/screen/headTailVideo',
    data: queryInfo
  })
}
