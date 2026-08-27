<template>
  <div class="play-4">
    <div class="video-wrap">
      <video-player
        ref="video4Ref"
        background-color="#032155"
        background-text-color="#ffffff"
        background-text=""
        :close-icon="false"
        @error="play(video4Uuid, video4Ref)"
      />
    </div>
    <div class="video-message">
      <span v-for="(value, key, index) in video4Msg" :key="key"
        >{{ key + '：' + value
        }}<span v-if="index < Object.keys(video4Msg).length - 1">，</span></span
      >
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, onUnmounted, watch } from 'vue'
import { headTailVideoRequest } from '@/api/main/system-set/head-tail'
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
  fourthTimer && clearInterval(fourthTimer)
})

//显示第四个视频-机头机尾视频
const video4Ref = ref()
const video4Uuid = ref('')
const video4Msg = reactive({
  位置: '',
  IP: '',
  切换时间: ''
})
let fourthTimer: number
const getFourthVideo = async () => {
  //获取机头机尾视频
  const {
    headDeviceUuid,
    headDeviceIp,
    tailDeviceUuid,
    tailDeviceIp,
    pollInterval
  } = await headTailVideoRequest()
  const deviceInfoList = [
    {
      uuid: headDeviceUuid,
      ip: headDeviceIp,
      position: '机头'
    },
    {
      uuid: tailDeviceUuid,
      ip: tailDeviceIp,
      position: '机尾'
    }
  ]
  //通过设备索引来播放视频
  const playVideoByIndex = async (index: number) => {
    video4Msg['位置'] = deviceInfoList[index].position
    video4Msg['IP'] = deviceInfoList[index].ip
    video4Msg['切换时间'] = pollInterval + '秒'
    play(deviceInfoList[index].uuid, video4Ref.value)
    video4Uuid.value = deviceInfoList[index].uuid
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
    fourthTimer = setInterval(() => {
      currentIndex.value =
        currentIndex.value === deviceInfoList.length - 1
          ? 0
          : currentIndex.value + 1
    }, pollInterval * 1000)
  }
}
getFourthVideo()
</script>

<style lang="less" scoped>
.play-4 {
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
