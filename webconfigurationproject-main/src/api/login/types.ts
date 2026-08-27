export interface IAccount {
  name: string
  password: string
}

export interface IShop {
  shopId: string
  shopname: string
}

export interface ILoginResult {
  rightId: string[]
  roleId: string
  rolename: string
  token: string
  userId: string
  username: string
  shopList: IShop[]
}

export interface IRight {
  createTime: string
  modifyTime: string
  parentId: string
  rightId: string
  rightname: string
  url: string
}

export interface IRightResult {
  total: number
  rightList: IRight[]
}
