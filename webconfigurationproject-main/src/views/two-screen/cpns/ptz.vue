<style lang="less" scoped>
#ptz {
  width: 100%;
  display: flex;
  justify-content: space-between;
  .mr {
    margin-right: 16px;
  }
  .btn {
    width: 130px;
    height: 40px;
    line-height: 40px;
    text-align: center;
    font-size: 16px;
    background: url(@/assets/img/screen/features.png) no-repeat;
    cursor: pointer;
    color: #ffffff;
  }
  .btn-open {
    background: url(@/assets/img/screen/features_press.png) no-repeat;
  }
  .features-left {
    width: 400px;
    height: 160px;
    padding: 30px 55px;
    display: flex;
    flex-wrap: wrap;
    align-content: space-between;
    justify-content: space-between;
    background: url(@/assets/img/screen/features-bg.png) no-repeat;
  }
  .features-middle {
    width: 890px;
    height: 160px;
    padding: 0 50px;
    display: flex;
    align-content: center;
    justify-content: space-between;
    align-items: center;
    background: url(@/assets/img/screen/features-middle.png) no-repeat;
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
      display: flex;
      flex-direction: column;
      gap: 10px;
      .preset-1,
      .preset-2 {
        display: flex;
        align-items: center;

        .label {
          width: 54px;
          margin-right: 4px;
        }
        .form {
          width: 100px;
        }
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
        .intercom-btn {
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
        .intercom-btn-warning {
          color: var(--el-color-danger);
        }
      }
      .intercom-2 {
        display: flex;
        align-items: center;
        margin-top: 14px;
        .intercom-btn {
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
        .intercom-btn-warning {
          color: var(--el-color-danger);
        }
        .mt {
          margin-top: 4px;
        }
      }
    }
  }
  .features-right {
    width: 400px;
    height: 160px;
    padding: 30px 55px;
    //padding: 30px 25px;
    background: url(@/assets/img/screen/features-bg.png) no-repeat;
    .right-top {
      display: flex;
      justify-content: space-between;
    }
    .right-bottom {
      margin-top: 20px;
      display: flex;
      justify-content: space-between;
      align-items: center;
      .right-1 {
        width: 130px;
        display: flex;
        align-items: center;
        justify-content: space-between;
        font-size: 18px;
        .left {
          width: 32px;
          height: 32px;
          background: url(@/assets/img/screen/left.png) no-repeat;
          cursor: pointer;
        }
        .right {
          width: 32px;
          height: 32px;
          background: url(@/assets/img/screen/right.png) no-repeat;
          cursor: pointer;
        }
      }
      .right-2 {
        display: flex;
        align-items: center;
        font-size: 16px;
        gap: 10px;
      }
    }
  }
}
</style>
<style lang="less" scoped>
.screen-ptz-split-config {
  .split-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .split-input {
    width: 70px;
  }
  .split-separator {
    font-size: 18px;
    line-height: 1;
  }
  .split-actions {
    margin-top: 10px;
    display: flex;
    justify-content: flex-end;
  }
}
</style>

<template>
  <div id="ptz">
    <div class="features-left">
      <div :class="['btn', { 'btn-open': wiperStatus }]" @click="setWiper()">
        <span class="mr">雨</span>刷
      </div>
      <div class="btn"><span class="mr">加</span>热</div>
      <div class="btn"><span class="mr">风</span>扇</div>
      <div :class="['btn', { 'btn-open': lightStatus }]" @click="setLight()">
        <span class="mr">灯</span>光
      </div>
    </div>
    <div class="features-middle">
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
            class="intercom-btn"
            v-if="!isIntercomActive"
            @click.stop="recorderStart('talk')"
          >
            开始对讲
          </div>
          <div
            class="intercom-btn intercom-btn-warning"
            v-else
            @click.stop="recorderStop('talk')"
          >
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
                class="intercom-btn"
                v-if="!isBroadcastActive"
                @click.stop="recorderStart('broadcast')"
                >语音广播</span
              >
              <span
                class="intercom-btn intercom-btn-warning"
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
              <span class="intercom-btn" @click.stop="audioStart"
                >文件广播</span
              >
            </div>
          </div>
        </div>
      </div>
    </div>
    <div class="features-right">
      <div class="right-top">
        <div class="btn" @click="$emit('batchPlay')">一键播放</div>
        <div class="btn" @click="$emit('batchStop')">一键停止</div>
      </div>
      <div class="right-bottom">
        <div class="right-1">
          <div class="left" @click="prevPage"></div>
          <span>{{ page }}/{{ pageCount }}</span>
          <div class="right" @click="nextPage"></div>
        </div>
        <div class="right-2">
          <el-popover
            v-model:visible="splitPopoverVisible"
            :width="200"
            trigger="click"
          >
            <template #reference>
              <div class="btn" title="点击修改分屏">
                <span class="mr">分</span>屏
              </div>
            </template>
            <div class="screen-ptz-split-config">
              <div class="split-row">
                <el-input-number
                  class="split-input"
                  v-model="splitRows"
                  controls-position="right"
                  :min="1"
                  :max="9"
                />
                <span class="split-separator">×</span>
                <el-input-number
                  class="split-input"
                  v-model="splitCols"
                  controls-position="right"
                  :min="1"
                  :max="9"
                />
              </div>
              <div class="split-actions">
                <el-button size="small" @click="cancelVideoSplit">
                  取消
                </el-button>
                <el-button
                  type="primary"
                  size="small"
                  @click="changeVideoSplit"
                >
                  确认
                </el-button>
              </div>
            </div>
          </el-popover>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import PCMPlayer from 'pcm-player'
import {
  ptzRequest,
  presetListRequest,
  goPresetRequest,
  auxiliaryRequest,
  userVideoConfigListRequest
} from '@/api/two-screen/two-screen'
import { editUserVideoConfigRequest } from '@/api/two-screen/two-screen'
import { intercomRequest } from '@/api/screen/screen'
import {
  createSocket,
  destroySocket,
  getSocketInstance
} from '@/utils/socket-intercom'
import { list as audioListRequest } from '@/api/main/system-set/audio-config'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { twoListToTreeSelect } from '@/utils/map-menus'
import localCache from '@/utils/cache'
import Recorder from '@/utils/recorder'
import { ElMessage } from 'element-plus'

export default {
  name: 'PTZ',
  emits: ['nextPage', 'prevPage', 'changeVideoSplit', 'batchPlay', 'batchStop'],
  props: {
    uuid: {
      type: String
    },
    page: {
      type: Number,
      default: 1
    },
    pageCount: {
      type: Number,
      default: 1
    }
  },
  data() {
    return {
      speed: 4,
      cmd: '',
      preset: '',
      presetList: [],
      splitRows: 2,
      splitCols: 2,
      splitPopoverVisible: false,
      wiperStatus: false,
      lightStatus: false,
      audioList: [],
      deviceVals: [],
      audioVal: '',
      recorder: null,
      isIntercomActive: false,
      isBroadcastActive: false,
      player: null,
      deviceTree: [],
      deviceList: [],
      targetEle: null,
      mouseFun: null
    }
  },
  created() {
    this.getDeviceTree()
    this.getVideoSplitConfig()
  },
  unmounted() {
    if (this.recorder) {
      this.recorder.stop()
    }
    destroySocket()
    this.destroyPCMPlayer()
    // 清理事件监听器
    if (this.targetEle && this.mouseFun) {
      this.targetEle.removeEventListener('mouseleave', this.mouseFun)
      this.targetEle = null
      this.mouseFun = null
    }
  },
  methods: {
    parseVideoSplitType(value) {
      const splitValue = String(value ?? '')
      if (splitValue === '4') return { rows: 2, cols: 2 }
      if (splitValue === '6') return { rows: 3, cols: 2 }
      if (splitValue === '12') return { rows: 4, cols: 3 }

      const [row = '2', col = '2'] = splitValue.split('')
      const rows = Number(row)
      const cols = Number(col)
      if (rows >= 1 && rows <= 9 && cols >= 1 && cols <= 9) {
        return { rows, cols }
      }
      return { rows: 2, cols: 2 }
    },
    async getVideoSplitConfig() {
      const username = localCache.getCache('userInfo')?.username ?? ''
      if (!username) return
      const { userSplitList } = await userVideoConfigListRequest({ username })
      const splitLayout = this.parseVideoSplitType(
        userSplitList?.[0]?.splitType
      )
      this.splitRows = splitLayout.rows
      this.splitCols = splitLayout.cols
    },
    cancelVideoSplit() {
      this.splitPopoverVisible = false
      this.getVideoSplitConfig()
    },
    //预置位获取
    getPreset() {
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
      if (!this.preset) {
        ElMessage.warning('请选择预置位')
        return
      }
      const params = {
        channel: 1,
        uuid: this.uuid,
        cmd: 'move',
        index: this.preset,
        name: this.presetList.find((i) => i.index === this.preset)?.name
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
      ptzRequest(params)
        .then(() => {
          this.targetEle = e.target
          this.mouseFun = (e) => {
            this.stopChange()
          }
          this.targetEle.addEventListener('mouseleave', this.mouseFun)
        })
        .catch(() => {
          // 请求失败时清理引用
          this.targetEle = null
          this.mouseFun = null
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
        if (this.targetEle && this.mouseFun) {
          this.targetEle.removeEventListener('mouseleave', this.mouseFun)
          this.targetEle = null
          this.mouseFun = null
        }
      })
    },
    //下一页
    nextPage() {
      this.$emit('nextPage')
    },
    //上一页
    prevPage() {
      this.$emit('prevPage')
    },
    //改变分屏
    changeVideoSplit() {
      const username = localCache.getCache('userInfo')?.username ?? ''
      const params = {
        username,
        splitType: Number(`${this.splitRows}${this.splitCols}`)
      }
      editUserVideoConfigRequest(params).then(() => {
        this.splitPopoverVisible = false
        this.$emit('changeVideoSplit')
      })
    },
    async getDeviceTree() {
      const [res1, res2] = await Promise.all([
        areaListRequest(),
        deviceListRequest()
      ])
      this.deviceList = res2.deviceInfoList ?? []
      this.deviceTree = twoListToTreeSelect(
        res1.placeList ?? [],
        res2.deviceInfoList ?? [],
        'pid',
        'name',
        'placeId',
        'deviceName',
        'uuid',
        'placeId'
      )
    },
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
      if (this.recorder) {
        this.recorder.stop()
      }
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
    }
  }
}
</script>
