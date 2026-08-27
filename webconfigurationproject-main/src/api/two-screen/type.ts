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

export interface IPreset {
  index: number
  name: string
  posX: number
  posY: number
  zoom: number
}

export interface IPresetResult {
  total: number
  presetsList: IPreset[]
}
