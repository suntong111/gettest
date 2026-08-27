import myRequest from '@/api'

export const positionSwitchRequest = () => {
  return myRequest.get<any>({
    url: '/webMims/position/autoPositionSwitch'
  })
}

export const editPositionSwitchRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/position/autoPositionSwitch',
    data: queryInfo
  })
}
