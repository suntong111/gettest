export type videoType = {
  uuid: string
  cmd?: 'stop' | 'play'
  subType?: 'sub' | 'main'
  pushModel?: 'lan' | 'wan'
  analysis?: 'enable'
}

export type playResultType = {
  rtmp: string
  httpFlv: string
  hls: string
}
