<!--顺槽支架监控-->
<template>
  <adaptive-page>
    <div class="four-screen">
      <screen-title :title="title" :sub-title="subTitle"></screen-title>
      <main>
        <div class="video-region">
          <el-row class="region-row" :gutter="20">
            <el-col :span="12">
              <player ref="video1Ref" />
            </el-col>
            <el-col :span="12">
              <player ref="video2Ref" />
            </el-col>
          </el-row>
          <el-row class="region-row mt" :gutter="20">
            <el-col :span="12">
              <player ref="video3Ref" />
            </el-col>
            <el-col :span="12">
              <player ref="video4Ref" />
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
import Player from '@/components/player'
import ScreenTitle from '@/components/screen-title'
import { list as titleRequest } from '@/api/main/system-set/title-config'

//处理标题
const title = ref('')
const subTitle = ref('')
const getTitle = async () => {
  const { titleList } = await titleRequest()
  const val1 = titleList.find((i) => i.screenType === '标题')
  title.value = val1 ? val1.content : ''
  const val2 = titleList.find((i) => i.screenType === '顺槽支架监控-副标题')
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
const handleFirstVideo = async (data: any) => {
  const {
    chute1DeviceUuid,
    chute2DeviceUuid,
    chute3DeviceUuid,
    chute4DeviceUuid
  } = data
  if (chute1DeviceUuid) {
    video1Ref.value.play(chute1DeviceUuid)
  }
  if (chute2DeviceUuid) {
    video2Ref.value.play(chute2DeviceUuid)
  }
  if (chute3DeviceUuid) {
    video3Ref.value.play(chute3DeviceUuid)
  }
  if (chute4DeviceUuid) {
    video4Ref.value.play(chute4DeviceUuid)
  }
}
const getFirstVideo = async () => {
  const res = await safeVideoRequest()
  await handleFirstVideo(res)
}
getFirstVideo()
</script>

<style lang="less" scoped>
.four-screen {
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
