export interface ITitle {
  uuid: string
  screenType: string
  content: string
}

export interface ITitleResult {
  total: number
  titleList: ITitle[]
}
