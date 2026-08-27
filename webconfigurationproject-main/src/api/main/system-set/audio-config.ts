import myRequest from '@/api'

const url = '/vdm/voicefile'

export const list = () => {
  return myRequest.get<any>({
    url
  })
}

export const remove = (queryInfo: any) => {
  return myRequest.delete({
    url,
    params: queryInfo
  })
}
