<template>
  <div class="play-1">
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
import { ref, reactive, onUnmounted } from 'vue'
import { safeVideoRequest } from '@/api/one-screen/one-screen'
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
})

//显示第一个视频-前护帮视频
const video1Ref = ref()
const video1Uuid = ref('')
const video1Msg = reactive({
  护帮位置: '',
  ip: '',
  煤机位置: '',
  牵引方向: '',
  煤机状态: ''
})
const handleFirstVideo = async (data: any) => {
  const {
    spragDeviceUuid,
    machinePosition,
    machineStatus,
    spragDeviceIp,
    spragPosition,
    direction
  } = data
  video1Msg['护帮位置'] = spragPosition
  video1Msg['ip'] = spragDeviceIp ? spragDeviceIp : '无'
  video1Msg['煤机位置'] = machinePosition
  video1Msg['牵引方向'] =
    direction === 1 ? '左' : direction === 2 ? '右' : '停机'
  video1Msg['煤机状态'] = machineStatus === 'normal' ? '启动' : '未启动'
  if (spragDeviceUuid && video1Uuid.value !== spragDeviceUuid) {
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
