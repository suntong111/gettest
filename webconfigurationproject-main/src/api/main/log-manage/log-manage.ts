import myRequest from '../../index'

const url = '/webMims/syslog'

export const list = (queryInfo: any) => {
  return myRequest.get<any>({
    url,
    params: queryInfo
  })
}

export const exportExcel = (queryInfo: any) => {
  return myRequest.get({
    url: '/webMims/syslogExport',
    params: queryInfo,
    responseType: 'blob'
  })
}
