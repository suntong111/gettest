<!--顺槽支架监控-->
<template>
  <div class="follow">
    <div class="video-title">跟机画面</div>
    <div class="video-wrap">
      <el-row class="region-row" :gutter="10">
        <el-col :span="12">
          <player ref="video1Ref" />
        </el-col>
        <el-col :span="12">
          <player ref="video2Ref" />
        </el-col>
      </el-row>
      <el-row class="region-row mt" :gutter="10">
        <el-col :span="12">
          <player ref="video3Ref" />
        </el-col>
        <el-col :span="12">
          <player ref="video4Ref" />
        </el-col>
      </el-row>
    </div>
    <div class="video-message">
      <span v-for="(value, key, index) in video1Msg" :key="key">
        {{ key + '：' + value }}
        <span v-if="index < Object.keys(video1Msg).length - 1">，</span>
      </span>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { safeVideoRequest } from '@/api/one-screen/one-screen'
import Player from '@/components/player'

const video1Msg = ref({
  煤机位置: '',
  牵引方向: '',
  煤机状态: ''
})

const video1Ref = ref()
const video2Ref = ref()
const video3Ref = ref()
const video4Ref = ref()
let oldData = {
  trace1DeviceUuid: '',
  trace2DeviceUuid: '',
  trace3DeviceUuid: '',
  trace4DeviceUuid: ''
}
const handleFirstVideo = async (data: any) => {
  const {
    machinePosition,
    machineStatus,
    direction,
    trace1DeviceUuid,
    trace2DeviceUuid,
    trace3DeviceUuid,
    trace4DeviceUuid
  } = data
  video1Msg.value['煤机位置'] = machinePosition
  video1Msg.value['牵引方向'] =
    direction === 1 ? '左' : direction === 2 ? '右' : '停机'
  video1Msg.value['煤机状态'] = machineStatus === 'normal' ? '启动' : '未启动'
  if (trace1DeviceUuid && oldData.trace1DeviceUuid !== trace1DeviceUuid) {
    video1Ref.value.play(trace1DeviceUuid)
  }
  if (trace2DeviceUuid && oldData.trace2DeviceUuid !== trace2DeviceUuid) {
    video2Ref.value.play(trace2DeviceUuid)
  }
  if (trace3DeviceUuid && oldData.trace3DeviceUuid !== trace3DeviceUuid) {
    video3Ref.value.play(trace3DeviceUuid)
  }
  if (trace4DeviceUuid && oldData.trace4DeviceUuid !== trace4DeviceUuid) {
    video4Ref.value.play(trace4DeviceUuid)
  }
  oldData = {
    trace1DeviceUuid,
    trace2DeviceUuid,
    trace3DeviceUuid,
    trace4DeviceUuid
  }
}
const getFirstVideo = async () => {
  const res = await safeVideoRequest()
  await handleFirstVideo(res)
}
getFirstVideo()

defineExpose({
  handleFirstVideo
})
</script>

<style lang="less" scoped>
.follow {
  width: 100%;
  .video-title {
    height: 70px;
    line-height: 70px;
    font-size: 24px;
    font-weight: 700;
    text-align: center;
    background-color: #000;
  }
  .video-wrap {
    height: calc(100% - 70px - 40px);
    .region-row {
      height: calc(50% - 5px);
    }
    .mt {
      margin-top: 10px;
    }
  }

  .video-message {
    height: 40px;
    line-height: 36px;
    font-size: 16px;
    box-shadow: inset 0px 0px 100px 0px rgba(1, 194, 255, 0.1);
    border: 2px solid rgba(2, 207, 215, 0.8);
    color: #02cfd7;
  }
}
</style>
