<style lang="less" scoped>
#ptz {
  padding: 0px 30px;
  background: url(@/assets/img/screen/features-middle.png) no-repeat;
  background-size: 100% 100%;
  //background-color: rgba(25, 45, 65, 0.85);
  background-color: rgba(25, 45, 65, 1);
  .mr {
    margin-right: 16px;
  }

  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 18px;
  .direction {
    width: 140px;
    height: 114px;
    position: relative;
    div {
      width: 32px;
      height: 32px;
      position: absolute;
      cursor: pointer;
    }

    .up {
      left: 50%;
      top: 0px;
      transform: translateX(-50%);
      background: url(@/assets/img/screen/up.png) no-repeat;
    }
    .up:hover {
      background: url(@/assets/img/screen/up_press.png) no-repeat;
    }

    .down {
      bottom: 0;
      left: 50%;
      transform: translateX(-50%);
      background: url(@/assets/img/screen/down.png) no-repeat;
    }
    .down:hover {
      background: url(@/assets/img/screen/down_press.png) no-repeat;
    }

    .left {
      transform: translateY(-50%);
      top: 50%;
      left: 0;
      background: url(@/assets/img/screen/left.png) no-repeat;
    }
    .left:hover {
      background: url(@/assets/img/screen/left_press.png) no-repeat;
    }

    .right {
      transform: translateY(-50%);
      top: 50%;
      right: 0;
      background: url(@/assets/img/screen/right.png) no-repeat;
    }
    .right:hover {
      background: url(@/assets/img/screen/right_press.png) no-repeat;
    }

    .center {
      position: absolute;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
    }
  }
  .zoom {
    height: 84px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    .sub {
      width: 32px;
      height: 32px;
      background: url(@/assets/img/screen/sub.png) no-repeat;
      margin-right: 15px;
      cursor: pointer;
    }
    .sub:hover {
      background: url(@/assets/img/screen/sub_press.png) no-repeat;
    }
    .add {
      width: 32px;
      height: 32px;
      background: url(@/assets/img/screen/add.png) no-repeat;
      margin-left: 15px;
      cursor: pointer;
    }
    .add:hover {
      background: url(@/assets/img/screen/add_press.png) no-repeat;
    }
    .zoom-1,
    .zoom-2 {
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
  }
  .preset {
    .label {
      width: 54px;
      margin-right: 4px;
    }
    .form {
      width: 100px;
    }
    .preset-1,
    .preset-2 {
      display: flex;
      align-items: center;
      margin-bottom: 10px;
    }
    .btn {
      width: 100%;
      height: 30px;
      line-height: 30px;
      text-align: center;
      font-size: 16px;
      background: url(@/assets/img/screen/features.png) no-repeat;
      background-size: 100% 100%;
      cursor: pointer;
      color: #ffffff;
    }
  }
  .intercom {
    .label {
      display: flex;
      justify-content: space-between;
    }
    .form {
      width: 100px;
      margin-left: 10px;
    }

    .intercom-1 {
      display: flex;
      align-items: center;
      .btn {
        display: inline-block;
        min-width: 100px;
        height: 30px;
        line-height: 30px;
        text-align: center;
        background: url(@/assets/img/screen/features.png) no-repeat;
        background-size: 100% 100%;
        cursor: pointer;
        margin-left: 10px;
        vertical-align: middle;
        font-size: 16px;
        color: #ffffff;
      }
      .btn-warning {
        color: var(--el-color-danger);
      }
    }
    .intercom-2 {
      display: flex;
      align-items: center;
      margin-top: 14px;
      .btn {
        display: inline-block;
        min-width: 100px;
        height: 30px;
        line-height: 30px;
        text-align: center;
        background: url(@/assets/img/screen/features.png) no-repeat;
        background-size: 100% 100%;
        cursor: pointer;
        margin-left: 10px;
        vertical-align: middle;
        font-size: 16px;
        color: #ffffff;
      }
      .btn-warning {
        color: var(--el-color-danger);
      }
      .mt {
        margin-top: 4px;
      }
    }
  }
}
</style>
<style>
.ptz-dropdown-item-active {
  color: var(--el-color-primary);
}
</style>

<template>
  <div id="ptz">
    <div class="direction">
      <div
        class="up"
        @mousedown.prevent="startChange($event, 'up')"
        @mouseup="stopChange"
      ></div>
      <div
        class="right"
        @mousedown.prevent="startChange($event, 'right')"
        @mouseup="stopChange"
      ></div>
      <div
        class="down"
        @mousedown.prevent="startChange($event, 'down')"
        @mouseup="stopChange"
      ></div>
      <div
        class="left"
        @mousedown.prevent="startChange($event, 'left')"
        @mouseup="stopChange"
      ></div>
      <span class="center"><span class="mr">云</span>台</span>
    </div>
    <div class="zoom">
      <div class="zoom-1">
        <div
          class="sub"
          @mousedown.prevent="startChange($event, 'zoomOut')"
          @mouseup="stopChange"
        ></div>
        <span><span class="mr">焦</span>距</span>
        <div
          class="add"
          @mousedown.prevent="startChange($event, 'zoomIn')"
          @mouseup="stopChange"
        ></div>
      </div>
      <div class="zoom-2">
        <div class="sub"></div>
        <span><span class="mr">聚</span>焦</span>
        <div class="add"></div>
      </div>
    </div>
    <div class="preset">
      <div class="preset-1">
        <div class="label">预置位</div>
        <el-select
          class="form"
          @visible-change="getPreset"
          v-model="preset"
          placement="top"
        >
          <el-option
            v-for="item in presetList"
            :key="item.index"
            :label="item.index + '-' + item.name"
            :value="item.index"
          ></el-option>
        </el-select>
      </div>
      <div class="preset-2">
        <div class="label">速&nbsp;&nbsp;&nbsp;度</div>
        <el-input-number
          class="form"
          controls-position="right"
          v-model="speed"
          :min="1"
          :max="7"
        />
      </div>
      <div class="btn" @click="goPreset">
        <span><span class="mr">转</span>到</span>
      </div>
    </div>
    <div class="intercom">
      <div class="intercom-1">
        <div class="label">
          <span>对</span>
          <span>讲</span>
        </div>
        <div
          class="btn"
          v-if="!isIntercomActive"
          @click.stop="recorderStart('talk')"
        >
          开始对讲
        </div>
        <div class="btn btn-warning" v-else @click.stop="recorderStop('talk')">
          停止对讲
        </div>
      </div>
      <div class="intercom-2">
        <div class="label">
          <span>广</span>
          <span>播</span>
        </div>
        <div>
          <div>
            <el-tree-select
              class="form"
              v-model="deviceVals"
              placement="top"
              placeholder="选择设备"
              :data="deviceTree"
              multiple
              show-checkbox
              collapse-tags
              collapse-tags-tooltip
            />
            <span
              class="btn"
              v-if="!isBroadcastActive"
              @click.stop="recorderStart('broadcast')"
              >语音广播</span
            >
            <span
              class="btn btn-warning"
              v-else
              @click.stop="recorderStop('broadcast')"
            >
              停止广播
            </span>
          </div>
          <div class="mt">
            <el-select
              class="form"
              v-model="audioVal"
              placement="top"
              placeholder="选择音频"
              @visible-change="getAudioList"
            >
              <el-option
                v-for="item in audioList"
                :key="item.fileName"
                :label="item.desc"
                :value="item.fileName"
              ></el-option>
            </el-select>
            <span class="btn" @click.stop="audioStart">文件广播</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import {
  ptzRequest,
  presetListRequest,
  goPresetRequest,
  auxiliaryRequest
} from '@/api/two-screen/two-screen'
import { intercomRequest } from '@/api/screen/screen'
import { ElMessage } from 'element-plus'
import Recorder from '@/utils/recorder'
import {
  createSocket,
  destroySocket,
  getSocketInstance
} from '@/utils/socket-intercom'
import { list as audioListRequest } from '@/api/main/system-set/audio-config'
import PCMPlayer from 'pcm-player'

export default {
  name: 'PTZ',
  props: {
    uuid: {
      type: String,
      default: ''
    },
    deviceTree: {
      type: Array,
      default: () => []
    },
    deviceList: {
      type: Array,
      default: () => []
    }
  },
  data() {
    return {
      speed: 4,
      cmd: '',
      preset: '',
      presetList: [],
      audioList: [],
      wiperStatus: false,
      lightStatus: false,
      deviceVals: [],
      audioVal: '',
      recorder: null,
      isIntercomActive: false,
      isBroadcastActive: false,
      player: null
    }
  },
  unmounted() {
    if (this.recorder) {
      this.recorder.stop()
    }
    destroySocket()
    this.destroyPCMPlayer()
  },
  methods: {
    createPCMPlayer() {
      this.player = new PCMPlayer({
        encoding: '16bitInt',
        channels: 1,
        sampleRate: 8000,
        flushingTime: 1000
      })
    },
    destroyPCMPlayer() {
      if (this.player) {
        this.player.destroy()
        this.player = null
      }
    },
    playVoice(data) {
      if (this.player) {
        this.player.feed(new Uint16Array(data))
      }
    },
    recorderStart(method) {
      if (method === 'talk' && !this.uuid) {
        ElMessage.warning('设备无效')
        return
      }
      if (method === 'broadcast' && this.deviceVals.length === 0) {
        ElMessage.warning('请选择设备')
        return
      }
      if (getSocketInstance()) {
        ElMessage.warning('正在对讲或广播中，请先停止')
        return
      }
      Recorder.get(async (rec) => {
        if (rec.error) {
          ElMessage.warning(rec.error)
          return
        }
        let device
        if (method === 'talk') {
          device = this.deviceList
            .filter((i) => i.uuid === this.uuid)
            .map((i) => ({
              ip: i.ip,
              port: i.port,
              username: i.userName,
              password: i.password,
              manufactor: i.manufacturer,
              chn: i.channelNum
            }))
        } else {
          device = this.deviceList
            .filter((i) => this.deviceVals.includes(i.uuid))
            .map((i) => ({
              ip: i.ip,
              port: i.port,
              username: i.userName,
              password: i.password,
              manufactor: i.manufacturer,
              chn: i.channelNum
            }))
        }
        await intercomRequest({
          method,
          device
        })
          .then(async () => {
            const socket = await createSocket()
            this.recorder = rec
            this.recorder.start()
            console.log('开始对话')
            if (method === 'talk') {
              this.isIntercomActive = true
              this.createPCMPlayer()
              this.player.continue()
            } else {
              this.isBroadcastActive = true
            }
            socket.receive(this.playVoice)
          })
          .catch(() => {
            destroySocket()
            if (method === 'talk') {
              this.isIntercomActive = false
              this.destroyPCMPlayer()
            } else {
              this.isBroadcastActive = false
            }
          })
      })
    },
    recorderStop(method) {
      if (method === 'talk') {
        this.isIntercomActive = false
      } else {
        this.isBroadcastActive = false
      }
      this.recorder.stop()
      destroySocket()
      this.destroyPCMPlayer()
    },
    getAudioList(val) {
      if (!val) return
      audioListRequest().then(({ voiceFileList }) => {
        this.audioList = voiceFileList ?? []
      })
    },
    audioStart() {
      if (this.deviceVals.length === 0) {
        ElMessage.warning('请选择设备')
        return
      }
      if (!this.audioVal) {
        ElMessage.warning('请选择音频')
        return
      }
      const device = this.deviceList
        .filter((i) => this.deviceVals.includes(i.uuid))
        .map((i) => ({
          ip: i.ip,
          port: i.port,
          username: i.userName,
          password: i.password,
          manufactor: i.manufacturer,
          chn: i.channelNum
        }))
      intercomRequest({
        method: 'filecast',
        device,
        fileName: this.audioVal,
        loop: 5
      }).then(() => {
        ElMessage.success('播放成功')
      })
    },
    //预置位获取
    getPreset(val) {
      if (!val) return
      const params = {
        id: this.uuid,
        channel: 1
      }
      presetListRequest(params)
        .then(({ presetsList }) => {
          this.presetList = presetsList.filter((i) => i.zoom === 1)
        })
        .catch(() => {
          this.presetList = []
        })
    },
    //预置位转到
    goPreset() {
      if (!this.uuid) {
        ElMessage.warning('该区域未绑定设备')
        return
      }
      const params = {
        channel: 1,
        uuid: this.uuid,
        cmd: 'move',
        index: this.preset,
        name: this.presetList.find((i) => i.index === this.preset).name
      }
      goPresetRequest(params).then(() => {
        ElMessage.success('操作成功')
      })
    },
    //雨刷
    setWiper() {
      if (!this.uuid) {
        ElMessage.warning('该区域未绑定设备')
        return
      }
      const params = {
        cmd: this.wiperStatus ? 'tt:Wiper|off' : 'tt:Wiper|on',
        uuid: this.uuid
      }
      auxiliaryRequest(params).then(() => {
        this.wiperStatus = !this.wiperStatus
        this.wiperStatus
          ? ElMessage.success('已打开')
          : ElMessage.success('已关闭')
      })
    },
    //灯光
    setLight() {
      if (!this.uuid) {
        ElMessage.warning('该区域未绑定设备')
        return
      }
      const params = {
        cmd: this.lightStatus ? 'tt:IRLamper|off' : 'tt:IRLamper|on',
        uuid: this.uuid
      }
      auxiliaryRequest(params).then(() => {
        this.lightStatus = !this.lightStatus
        this.lightStatus
          ? ElMessage.success('已打开')
          : ElMessage.success('已关闭')
      })
    },
    //开始改变
    startChange(e, data) {
      if (!this.uuid) {
        ElMessage.warning('该区域未绑定设备')
        return
      }
      this.cmd = data
      const params = {
        uuid: this.uuid,
        cmd: data,
        step: false,
        speed: this.speed,
        stop: false
      }
      ptzRequest(params).then(() => {
        this.targetEle = e.target
        this.mouseFun = () => {
          // 移除未使用的event参数
          this.stopChange()
        }
        this.targetEle.addEventListener('mouseleave', this.mouseFun)
      })
    },
    //停止改变
    stopChange() {
      if (!this.uuid) {
        return
      }
      const params = {
        cmd: this.cmd,
        step: false,
        speed: this.speed,
        uuid: this.uuid,
        stop: true
      }
      ptzRequest(params).then(() => {
        ElMessage.success('操作成功')
        this.targetEle.removeEventListener('mouseleave', this.mouseFun)
      })
    }
  }
}
</script>
