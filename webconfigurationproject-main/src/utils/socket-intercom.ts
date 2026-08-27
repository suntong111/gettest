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
    this.message_callbacks.forEach((cb) => cb(e.data))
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
    // 不需要 await initWs()，因为我们希望 createSocket 函数处理这个 Promise
    // this.initWs()
  }

  public initWs(): Promise<void> {
    return new Promise((resolve, reject) => {
      console.log('初始化websocket连接')
      if (this.socket && this.socket.readyState === WebSocket.OPEN) {
        resolve() // 如果已经打开，直接解析
        return
      }
      this.socket = new WebSocket(this.url)
      this.socket.binaryType = 'arraybuffer'
      this.socket.onopen = () => {
        this.onopen()
        resolve()
      }

      this.socket.onclose = () => {
        this.onclose()
      }

      this.socket.onerror = (event) => {
        this.onerror()
        reject(event)
      }
      this.socket.onmessage = (data) => {
        this.onmessage(data)
      }
    })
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
      this.socket.send(data)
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

// 127.0.0.1:16662
// : protocol + '//' + window.location.host + '/voice/ws'
const createSocket = async () => {
  if (_socketInstance) {
    return _socketInstance
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl =
    process.env.NODE_ENV == 'development'
      ? protocol + '//127.0.0.1:16662/ws'
      : protocol + '//' + window.location.host + '/voice/ws'
  _socketInstance = new baseSocket({
    url: wsUrl
  })
  await _socketInstance.initWs()
  return _socketInstance
}
const destroySocket = () => {
  if (_socketInstance) {
    _socketInstance.close()
    _socketInstance = null
  }
}

const getSocketInstance = (): baseSocket | null => {
  return _socketInstance
}

export { createSocket, destroySocket, getSocketInstance }
