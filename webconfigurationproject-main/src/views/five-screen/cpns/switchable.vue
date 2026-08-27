<template>
  <div class="switchable">
    <div class="video-title">视频</div>
    <div class="video-wrap">
      <player ref="video1Ref" />
    </div>
    <div class="video-message">
      <el-select v-model="deviceValue">
        <el-option
          v-for="item in deviceList"
          :key="item.uuid"
          :label="item.deviceName"
          :value="item.uuid"
        />
      </el-select>
      <el-button @click="change">切换</el-button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { nextTick, ref } from 'vue'
import Player from '@/components/player'
import { list } from '@/api/main/device-manage/device-manage'
import { IDevice } from '@/api/main/device-manage/type'
import {
  videoListRequest,
  addVideoRequest,
  editVideoRequest
} from '@/api/five-screen/five-screen'
import { IVideo } from '@/api/five-screen/type'
import { ElMessage } from 'element-plus'
import { ruleListRequest } from '@/api/two-screen/two-screen'

const props = defineProps({
  channelId: {
    type: Number,
    required: true
  }
})

const deviceValue = ref('')
const deviceList = ref<IDevice[]>([])
const getDeviceList = async () => {
  const { deviceInfoList } = await list()
  deviceList.value = deviceInfoList
}
getDeviceList()

const showVideoArea = (uuid: string, ref: any) => {
  const params = {
    id: uuid
  }
  ruleListRequest(params).then(({ jobInfoList }) => {
    if (jobInfoList.length > 0) {
      const areaData = JSON.parse(jobInfoList[0].areaCoordinate).region
      ref.areaData = areaData
    }
  })
}

const video1Ref = ref()
const handlePlay = (uuid: string) => {
  video1Ref.value.play(uuid)
}

const videoConfig = ref<IVideo>()
const getVideo = async () => {
  const params = {
    page: 1,
    pageSize: 3
  }
  const { screenVideoList } = await videoListRequest(params)
  const val = screenVideoList.find(
    (i: IVideo) => i.channelId === props.channelId
  )
  if (val) {
    videoConfig.value = val
    deviceValue.value = val.deviceUuid
    nextTick(() => {
      handlePlay(videoConfig.value!.deviceUuid)
      showVideoArea(videoConfig.value!.deviceUuid, video1Ref.value)
    })
  } else {
    videoConfig.value = {
      uuid: '',
      channelId: props.channelId,
      subType: 'sub',
      deviceUuid: ''
    }
  }
}
getVideo()

const setVideo = () => {
  const params = {
    ...videoConfig.value,
    deviceUuid: deviceValue.value
  }
  if (videoConfig.value!.uuid) {
    //修改
    editVideoRequest(params).then(() => {
      getVideo()
    })
  } else {
    //新增
    addVideoRequest(params).then(() => {
      getVideo()
    })
  }
}

const change = () => {
  if (deviceValue.value) {
    setVideo()
  } else {
    ElMessage.warning('请选择设备')
  }
}
</script>

<style lang="less" scoped>
.switchable {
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
    box-shadow: inset 0px 0px 100px 0px rgba(1, 194, 255, 0.1);
    border: 2px solid rgba(2, 207, 215, 0.8);
    //color: #02cfd7;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
