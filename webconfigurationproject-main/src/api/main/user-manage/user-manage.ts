import myRequest from '../../index'

const url = '/webMims/user'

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

export const roleListRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/role',
    params: queryInfo
  })
}
export const addRoleRequest = (queryInfo: any) => {
  return myRequest.post({
    url: '/webMims/role',
    data: queryInfo
  })
}

export const editRoleRequest = (queryInfo: any) => {
  return myRequest.put({
    url: '/webMims/role',
    data: queryInfo
  })
}

export const removeRoleRequest = (queryInfo: any) => {
  return myRequest.delete({
    url: '/webMims/role',
    params: queryInfo
  })
}

export const rightListRequest = (queryInfo: any) => {
  return myRequest.get<any>({
    url: '/webMims/right',
    params: queryInfo
  })
}
