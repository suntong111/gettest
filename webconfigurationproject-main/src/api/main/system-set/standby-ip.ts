import myRequest from '@/api'

export const list = () => {
  return myRequest.get<any>({
    url: '/webMims/device/standbyIp'
  })
}
