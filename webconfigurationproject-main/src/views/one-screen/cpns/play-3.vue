<template>
  <div class="play-3">
    <div class="video-wrap">
      <video-player
        ref="video3Ref"
        background-color="#032155"
        background-text-color="#ffffff"
        background-text=""
        :close-icon="false"
        @error="play(video3Uuid, video3Ref)"
      />
    </div>
    <div class="video-message">
      <span v-for="(value, key, index) in video3Msg" :key="key"
        >{{ key + '：' + value
        }}<span v-if="index < Object.keys(video3Msg).length - 1">，</span></span
      >
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, onUnmounted, watch } from 'vue'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { videoConfigRequest } from '@/api/main/system-set/video-config'
import { playRequest } from '@/api/video/video'

let timer: number | null
const play = (uuid: string, ref: any) => {
  timer && clearTimeout(timer)
  const params = {
    uuid
  }
  playRequest(params)
    .then(({ httpFlv }) => {
      ref.play(httpFlv)
    })
    .catch(() => {
      console.log('拉流失败，1分钟后重新拉流')
      timer = setTimeout(() => {
        play(uuid, ref)
        timer = null
      }, 60000)
    })
}
onUnmounted(() => {
  timer && clearTimeout(timer)
  thirdTimer && clearInterval(thirdTimer)
})

//显示第三个视频-轮询视频
const video3Ref = ref()
const video3Uuid = ref('')
const video3Msg = reactive({
  摄像头名称: '',
  IP: '',
  切换时间: ''
})
let thirdTimer: number
const getThirdVideo = async () => {
  const params = {
    unitIp: 'yes'
  }
  //获取所有设备
  const { deviceInfoList } = await deviceListRequest(params)
  //获取轮播时间
  const { pollInterval } = await videoConfigRequest()
  //通过设备索引来播放视频
  const playVideoByIndex = async (index: number) => {
    video3Msg['摄像头名称'] = deviceInfoList[index].deviceName
    video3Msg['IP'] = deviceInfoList[index].ip
    video3Msg['切换时间'] = pollInterval + '秒'
    play(deviceInfoList[index].uuid, video3Ref.value)
    video3Uuid.value = deviceInfoList[index].uuid
  }
  //指定设备索引
  if (deviceInfoList.length > 0) {
    const currentIndex = ref(0)
    watch(
      currentIndex,
      () => {
        playVideoByIndex(currentIndex.value)
      },
      {
        immediate: true
      }
    )
    thirdTimer = setInterval(() => {
      currentIndex.value =
        currentIndex.value === deviceInfoList.length - 1
          ? 0
          : currentIndex.value + 1
    }, pollInterval * 1000)
  }
}
getThirdVideo()
</script>

<style lang="less" scoped>
.play-3 {
  height: 100%;
  .video-wrap {
    height: calc(100% - 40px);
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
