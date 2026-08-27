import myRequest from '../index'

import { IAccount, ILoginResult, IRightResult } from './types'

/*
enum LoginAPI {
  AccountLogin = '/api/bss/login',
  LoginUserInfo = '/users/', //用法： /users/1
  UserMenus = '/role/' //用户： role/1/menu
}
*/

export function accountLoginRequest(account: IAccount) {
  return myRequest.get<ILoginResult>({
    url: '/webMims/login',
    auth: { username: account.name, password: account.password }
  })
}
export function allRightsRequest() {
  return myRequest.get<IRightResult>({
    url: '/bss/right?page=1&pageSize=100'
  })
}
/*
export function requestUserInfoById(id: number) {
  return myRequest.get<any>({
    url: LoginAPI.LoginUserInfo + id
  })
}

export function requestUserMenusByRoleId(id: number) {
  return myRequest.get<IDataType>({
    url: LoginAPI.UserMenus + id + '/menu'
  })
}
*/
