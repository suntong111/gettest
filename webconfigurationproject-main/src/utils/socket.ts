type configType = {
  url: string
}

let _socketInstance: baseSocket | null = null // 单例实例

class baseSocket {
  public socket: WebSocket | null = null
  public url = ''
  public message_callbacks: ((data: any) => void)[] = []
  //是否重连（手动关闭无需重连）
  public isReconnect = true
  //是否正在连接（防止产生多个ws连接）
  public isConnecting = false
  public onopen: () => void = () => {
    console.log('open websocket')
  }
  public onmessage: (data: any) => void = (e) => {
    const data = JSON.parse(e.data)
    this.message_callbacks.forEach((cb) => cb(data))
  }
  public onerror: () => void = () => {
    console.log('websocket服务已出错，正在重连')
    this.reConnect()
  }
  public onclose: () => void = () => {
    if (this.isReconnect) {
      console.log('websocket服务已关闭，正在重连')
      this.reConnect()
    }
  }

  constructor(config: configType) {
    this.url = config.url
    if (!window.WebSocket) throw new Error('错误：浏览器不支持websocket')
    this.initWs()
  }

  public initWs(): void {
    console.log('初始化websocket连接')
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      this.socket.close() // 关闭旧的 WebSocket 连接
    }
    this.socket = new WebSocket(this.url)
    this.socket.onopen = () => {
      this.onopen()
      // 如果启用模拟消息，则启动计时器
      /*
      setInterval(() => {
        const simulatedData = {
          wst: 'border',
          data: {
            deviceUuid: '5df89bbd-c407-4a50-9f8c-67d42a2', //告警设备uuid
            deviceIp: '192.168.1.151', //告警设备ip
            deviceName: '门口半球图片', //告警设备名称
            jobName: '门口图片', //任务名称
            jobType: '区域入侵', //违规类型
            alarmTime: '2023-09-04 15:58:20', //告警时间
            alarmMsg: '警戒区内有人闯入！', //跟告警信息
            areaCoordinate: '{"region":[]}', //违规规则中绘制区域坐标
            total: 1, //告警数量
            image: '/9j/4AAQSkZJRgABAQAAAQABAAD/...', //告警图片base64字符串
            data: [
              //目标框信息
              {
                x: 0.48107535,
                y: 0.35136944,
                w: 0.03279413,
                h: 0.09932753,
                score: 0.99286014,
                class: 0
              }
            ]
          }
        }
        const simulatedData1 = {
          wst: 'machinePosition',
          data: {
            machinePosition: 2, //煤机位置
            direction: 0, //煤机方向 0是停止，1是向左、2是向右
            machineStatus: 'outTime', //煤机状态，outTime（连续5秒没收到煤机位置）, normal
            spragPosition: 3, //前护帮相机位置
            spragDeviceUuid: 'a1a92502-d896-4eb4-8593-9dd45c9', //前护帮相机uuid
            spragDeviceIp: '192.168.1.151', //前护帮相机ip
            spragDeviceStatus: 'online', //前护帮相机在线状态，offline
            backSpragPosition: 4,
            backSpragDeviceUuid: '5df89bbd-c407-4a50-9f8c-67d42a2',
            backSpragDeviceIp: '192.168.1.65',
            backSpragDeviceStatus: 'online',
            trace1DeviceUuid: '', //跟机相机1~4 uuid
            trace2DeviceUuid: '',
            trace3DeviceUuid: '',
            trace4DeviceUuid: '',
            chute1DeviceUuid: '', //顺槽支架相机1~4 uuid
            chute2DeviceUuid: '',
            chute3DeviceUuid: '',
            chute4DeviceUuid: ''
          }
        }
        console.log('模拟发送消息:', simulatedData)
        this.message_callbacks.forEach((cb) => cb(simulatedData))
      }, 10000) // 每 5 秒发送一次模拟消息
      */
    }

    this.socket.onclose = () => {
      this.onclose()
    }

    this.socket.onerror = () => {
      this.onerror()
    }
    this.socket.onmessage = (data) => {
      this.onmessage(data)
    }
  }
  public reConnect(): void {
    if (this.isConnecting === false) {
      this.isConnecting = true
      setTimeout(() => {
        this.initWs()
        this.isConnecting = false
      }, 10000)
    }
  }
  send(data: any) {
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify(data))
    } else {
      console.warn('WebSocket connection is not open. Message not sent:', data)
    }
  }
  receive(cb: (data: any) => void) {
    this.message_callbacks.push(cb)
  }

  removeReceiveCallback(cb: (data: any) => void) {
    this.message_callbacks = this.message_callbacks.filter(
      (callback) => callback !== cb
    )
  }

  close() {
    this.isReconnect = false
    if (this.socket) {
      this.socket.close()
    }
  }
}

//  ? protocol + '//192.168.1.186:81/ws'
const createSocket = () => {
  if (!_socketInstance) {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl =
      process.env.NODE_ENV == 'development'
        ? protocol + '//' + window.location.hostname + ':8092/ws'
        : protocol + '//' + window.location.host + '/ws'
    _socketInstance = new baseSocket({
      url: wsUrl
    })
  }
  return _socketInstance
}
const destroySocket = () => {
  if (_socketInstance) {
    _socketInstance.close()
    _socketInstance = null
  }
}
export { createSocket, destroySocket }
