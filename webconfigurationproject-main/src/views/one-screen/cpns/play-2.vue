<template>
  <div class="play-2">
    <div class="video-wrap">
      <video-player
        ref="video2Ref"
        background-color="#032155"
        background-text-color="#ffffff"
        background-text=""
        :close-icon="false"
        @error="play(video2Uuid, video2Ref)"
        v-model="areaData"
      />
    </div>
    <div class="video-message">
      <span v-for="(value, key, index) in video2Msg" :key="key"
        >{{ key + '：' + value
        }}<span v-if="index < Object.keys(video2Msg).length - 1">，</span></span
      >
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, onUnmounted } from 'vue'
import { alarmVideoRequest } from '@/api/one-screen/one-screen'
import { playRequest } from '@/api/video/video'
import { ruleListRequest } from '@/api/two-screen/two-screen'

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

const areaData = ref([])
const showVideoArea = (uuid: string) => {
  const params = {
    id: uuid
  }
  ruleListRequest(params).then(({ jobInfoList }) => {
    if (jobInfoList.length > 0) {
      areaData.value = JSON.parse(jobInfoList[0].areaCoordinate).region
    }
  })
}

//显示第二个视频-报警视频
const video2Ref = ref()
const video2Uuid = ref('')
const video2Msg = reactive({
  相机名称: '',
  相机IP: ''
})
const handleSecondVideo = async (data: any) => {
  video2Msg['相机名称'] = data.deviceName
  video2Msg['相机IP'] = data.deviceIp
  play(data.deviceUuid, video2Ref.value)
  showVideoArea(data.deviceUuid)
  video2Uuid.value = data.deviceUuid
}
const getSecondVideo = async () => {
  const res = await alarmVideoRequest()
  if (res.deviceUuid) {
    handleSecondVideo(res)
  }
}
getSecondVideo()

defineExpose({
  handleSecondVideo
})
</script>

<style lang="less" scoped>
.play-2 {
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
