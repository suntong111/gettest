<template>
  <div class="play-1">
    <div class="video-title">前护帮画面</div>
    <div class="video-wrap">
      <video-player
        ref="video1Ref"
        background-color="#032155"
        background-text-color="#ffffff"
        background-text=""
        :close-icon="false"
        @error="play(video1Uuid, video1Ref)"
      />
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
import { ref, onUnmounted } from 'vue'
import { safeVideoRequest } from '@/api/one-screen/one-screen'
import { playRequest } from '@/api/video/video'

let timer: any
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
})

//显示第一个视频-前护帮视频
const video1Ref = ref()
const video1Uuid = ref('')
const video1Msg = ref({
  护帮位置: '',
  ip: '',
  状态: ''
})
const handleFirstVideo = async (data: any) => {
  const {
    spragDeviceUuid,
    machinePosition,
    machineStatus,
    spragDeviceIp,
    spragPosition,
    spragDeviceStatus
  } = data
  video1Msg.value['护帮位置'] = spragPosition
  video1Msg.value['ip'] = spragDeviceIp ? spragDeviceIp : '无'
  //video1Msg['煤机位置'] = machinePosition
  //video1Msg['牵引方向'] =direction === 1 ? '左' : direction === 2 ? '右' : '停机'
  video1Msg.value['状态'] = spragDeviceStatus === 'online' ? '在线' : '离线'
  if (spragDeviceUuid) {
    play(spragDeviceUuid, video1Ref.value)
    video1Uuid.value = spragDeviceUuid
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
.play-1 {
  height: 100%;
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
