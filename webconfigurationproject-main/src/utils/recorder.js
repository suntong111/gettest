import { getSocketInstance } from '@/utils/socket-intercom'
export default class Recorder {
  constructor(stream, config) {
    this.stream = stream // 保存媒体流实例
    //兼容
    window.URL = window.URL || window.webkitURL
    navigator.getUserMedia =
      navigator.getUserMedia ||
      navigator.webkitGetUserMedia ||
      navigator.mozGetUserMedia ||
      navigator.msGetUserMedia

    config = config || {}
    config.sampleBits = config.sampleBits || 16 //采样数位 8, 16
    config.sampleRate = config.sampleRate || 8000 //采样率(1/6 44100)

    this.context = new (window.webkitAudioContext || window.AudioContext)()
    this.audioInput = this.context.createMediaStreamSource(stream)
    this.createScript =
      this.context.createScriptProcessor || this.context.createJavaScriptNode
    this.recorder = this.createScript.apply(this.context, [4096, 1, 1])

    this.audioData = {
      size: 0, //录音文件长度
      buffer: [], //录音缓存
      inputSampleRate: this.context.sampleRate, //输入采样率
      inputSampleBits: 16, //输入采样数位 8, 16
      outputSampleRate: config.sampleRate, //输出采样率
      oututSampleBits: config.sampleBits, //输出采样数位 8, 16
      input: function (data) {
        this.buffer.push(new Float32Array(data))
        this.size += data.length
      },
      compress: function () {
        //合并压缩
        //合并
        let data = new Float32Array(this.size)
        let offset = 0
        for (let i = 0; i < this.buffer.length; i++) {
          data.set(this.buffer[i], offset)
          offset += this.buffer[i].length
        }
        //压缩
        let compression = parseInt(this.inputSampleRate / this.outputSampleRate)
        let length = data.length / compression
        let result = new Float32Array(length)
        let index = 0,
          j = 0
        while (index < length) {
          result[index] = data[j]
          j += compression
          index++
        }
        return result
      },
      encodePCM: function () {
        var sampleRate = Math.min(this.inputSampleRate, this.outputSampleRate) // eslint-disable-line no-unused-vars
        var sampleBits = Math.min(this.inputSampleBits, this.oututSampleBits)
        var bytes = this.compress()
        var dataLength = bytes.length * (sampleBits / 8)
        var buffer = new ArrayBuffer(dataLength)
        var data = new DataView(buffer)
        var offset = 0
        for (var i = 0; i < bytes.length; i++, offset += 2) {
          var s = Math.max(-1, Math.min(1, bytes[i]))
          data.setInt16(offset, s < 0 ? s * 0x8000 : s * 0x7fff, true)
        }
        return new Blob([data])
      }
    }
  }

  //开始录音
  start() {
    this.audioInput.connect(this.recorder)
    this.recorder.connect(this.context.destination)

    //音频采集
    // eslint-disable-next-line @typescript-eslint/no-this-alias
    let self = this
    this.recorder.onaudioprocess = function (e) {
      self.audioData.input(e.inputBuffer.getChannelData(0))
      self.sendData()
    }
  }

  //停止
  stop() {
    this.recorder.disconnect()
    if (this.stream) {
      this.stream.getTracks().forEach((track) => track.stop())
    }
  }

  //获取音频文件
  getBlob() {
    this.stop()
    return this.audioData.encodePCM()
  }
  sendData() {
    //对以获取的数据进行处理(分包)
    var reader = new FileReader()
    reader.onload = (e) => {
      var outbuffer = e.target.result
      var arr = new Int8Array(outbuffer)
      const socket = getSocketInstance()
      if (socket) {
        socket.send(arr)
      }
      /*
      var arr = new Uint8Array(outbuffer)
      const chunkSize = 1024
      for (let i = 0; i < arr.byteLength; i += chunkSize) {
        const chunk = arr.slice(i, i + chunkSize)
        const socket = getSocketInstance()
        if (socket) {
          socket.send(chunk)
        }
      }
      */
    }
    reader.readAsArrayBuffer(this.audioData.encodePCM())
    this.clear() //每次发送完成则清理掉旧数据
  }
  //回放
  play(audio) {
    audio.src = window.URL.createObjectURL(this.getBlob())
  }

  //清理缓存的录音数据
  clear() {
    this.audioData.buffer = []
    this.audioData.size = 0
    //audio.src = ''
  }

  static checkError(e) {
    const { name } = e
    let errorMsg = ''
    switch (name) {
      case 'AbortError':
        errorMsg = '录音设备无法被使用'
        break
      case 'NotAllowedError':
        errorMsg = '用户已禁止网页调用录音设备'
        break // 用户拒绝
      case 'PermissionDeniedError':
        errorMsg = '用户已禁止网页调用录音设备'
        break
      case 'NotFoundError':
        errorMsg = '录音设备未找到'
        break
      case 'DevicesNotFoundError':
        errorMsg = '录音设备未找到'
        break
      case 'NotReadableError':
        errorMsg = '录音设备无法使用'
        break
      case 'NotSupportedError':
        errorMsg = '不支持录音功能'
        break
      case 'MandatoryUnsatisfiedError':
        errorMsg = '无法发现指定的硬件设备'
        break
      default:
        errorMsg = '录音调用错误'
        break
    }
    return { error: errorMsg }
  }

  static get(callback, config) {
    if (callback) {
      if (navigator.mediaDevices && navigator.mediaDevices.getUserMedia) {
        navigator.mediaDevices
          .getUserMedia({ audio: true, video: false })
          .then((stream) => {
            let rec = new Recorder(stream, config)
            callback(rec)
          })
          .catch((e) => {
            callback(Recorder.checkError(e))
          })
      } else {
        navigator
          .getUserMedia({ audio: true, video: false })
          .then((stream) => {
            let rec = new Recorder(stream, config)
            callback(rec)
          })
          .catch((e) => {
            // Recorder.checkError(e)
            callback(Recorder.checkError(e))
          })
      }
    }
  }
}
