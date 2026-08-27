<!--自动跟机监控-->
<template>
  <adaptive-page>
    <div class="three-screen">
      <screen-title :title="title" :sub-title="subTitle"></screen-title>
      <main>
        <div class="video-region">
          <el-row class="region-row" :gutter="20">
            <el-col :span="12">
              <player ref="video1Ref"></player>
            </el-col>
            <el-col :span="12">
              <player ref="video2Ref"></player>
            </el-col>
          </el-row>
          <el-row class="region-row mt" :gutter="20">
            <el-col :span="12">
              <player ref="video3Ref"></player>
            </el-col>
            <el-col :span="12">
              <player ref="video4Ref"></player>
            </el-col>
          </el-row>
        </div>
      </main>
      <footer></footer>
    </div>
  </adaptive-page>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { createSocket } from '@/utils/socket'
import { safeVideoRequest } from '@/api/one-screen/one-screen'
import local from '@/utils/cache'
import ScreenTitle from '@/components/screen-title'
import Player from '@/components/player'
import { list as titleRequest } from '@/api/main/system-set/title-config'

//处理标题
const title = ref('')
const subTitle = ref('')
const getTitle = async () => {
  const { titleList } = await titleRequest()
  const val1 = titleList.find((i) => i.screenType === '标题')
  title.value = val1 ? val1.content : ''
  const val2 = titleList.find((i) => i.screenType === '自动跟机监控-副标题')
  subTitle.value = val2 ? val2.content : ''
}
getTitle()

//连接ws
const socket = createSocket()
socket.receive((data: any) => {
  if (data.wst === 'machinePosition') {
    //处理视频变化
    handleFirstVideo(data.data)
  }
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
    trace1DeviceUuid,
    trace2DeviceUuid,
    trace3DeviceUuid,
    trace4DeviceUuid
  } = data
  //获取设置的码流
  const genjiStream = local.getCache('genji-stream') ?? 'main'
  if (trace1DeviceUuid && oldData.trace1DeviceUuid !== trace1DeviceUuid) {
    video1Ref.value.play(trace1DeviceUuid, genjiStream)
  }
  if (trace2DeviceUuid && oldData.trace2DeviceUuid !== trace2DeviceUuid) {
    video2Ref.value.play(trace2DeviceUuid, genjiStream)
  }
  if (trace3DeviceUuid && oldData.trace3DeviceUuid !== trace3DeviceUuid) {
    video3Ref.value.play(trace3DeviceUuid, genjiStream)
  }
  if (trace4DeviceUuid && oldData.trace4DeviceUuid !== trace4DeviceUuid) {
    video4Ref.value.play(trace4DeviceUuid, genjiStream)
  }
  oldData = data
}
const getFirstVideo = async () => {
  const res = await safeVideoRequest()
  await handleFirstVideo(res)
}
getFirstVideo()
</script>

<style lang="less" scoped>
.three-screen {
  width: 100%;
  height: 100%;
  background: #040d32;
  color: #ffffff;
  display: flex;
  flex-direction: column;
  main {
    padding: 0 60px;
    flex: 1;
    display: flex;
    .video-region {
      width: 100%;
      .region-row {
        height: 50%;
      }
      .mt {
        margin-top: 20px;
      }
    }
  }
  footer {
    height: 105px;
    background: url(@/assets/img/screen/footer.png) no-repeat;
    background-position: center center;
  }
}
</style>
