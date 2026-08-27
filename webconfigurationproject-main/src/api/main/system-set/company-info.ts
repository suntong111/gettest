import myRequest from '@/api'

const url = '/webMims/screen/companyInfo'

export const getCompanyInfo = () => {
  return myRequest.get<any>({
    url
  })
}

export const saveCompanyInfo = (data: any) => {
  return myRequest.post({
    url,
    data
  })
}
