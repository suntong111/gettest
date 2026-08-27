export interface IVideo {
  uuid: string
  deviceUuid: string
  channelId: number
  subType: string
}

export interface IVideoResult {
  total: number
  screenVideoList: IVideo[]
}
