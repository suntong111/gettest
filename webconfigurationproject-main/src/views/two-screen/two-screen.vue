<template>
  <adaptive-page>
    <div class="two-screen">
      <screen-title :title="title" :sub-title="subTitle"></screen-title>
      <main>
        <div class="main-top">
          <device @play="editVideo"></device>
          <player ref="playerRef" class="player"></player>
          <screen-alarm ref="screenAlarmRef" class="alarm"></screen-alarm>
        </div>
        <ptz
          class="main-bottom"
          :page="page"
          :pageCount="pageCount"
          :uuid="deviceUuid"
          @nextPage="nextPage"
          @prevPage="prevPage"
          @changeVideoSplit="changeVideoSplit"
          @batchPlay="batchPlay"
          @batchStop="batchStop"
        ></ptz>
      </main>
      <footer></footer>
    </div>
  </adaptive-page>
</template>

<script lang="ts" setup>
import { createSocket } from '@/utils/socket'
import ScreenTitle from '@/components/screen-title'
import ScreenAlarm from '@/components/screen-alarm'
import Device from './cpns/device.vue'
import Player from './cpns/player.vue'
import Ptz from './cpns/ptz.vue'
import { IDevice } from '@/api/main/device-manage/type'
import { ref, computed, onUnmounted, nextTick } from 'vue'
import {
  addVideoRequest,
  editVideoRequest,
  batchAddVideoRequest
} from '@/api/two-screen/two-screen'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { list as titleRequest } from '@/api/main/system-set/title-config'

//处理标题
const title = ref('')
const subTitle = ref('')
const getTitle = async () => {
  const { titleList } = await titleRequest()
  const val1 = titleList.find((i) => i.screenType === '标题')
  title.value = val1 ? val1.content : ''
  const val2 = titleList.find((i) => i.screenType === '无护帮监控-副标题')
  subTitle.value = val2 ? val2.content : ''
}
getTitle()

const playerRef = ref()
const screenAlarmRef = ref()

//连接ws
const socket = createSocket()
socket.receive((data: any) => {
  if (data.wst !== 'machinePosition') {
    //处理报警变化
    screenAlarmRef.value.getAlarmHistory()
  }
})
//关闭ws
onUnmounted(() => {
  socket.close()
})

const page = computed(() => {
  if (playerRef.value) {
    return playerRef.value.page
  } else {
    return 1
  }
})
const pageCount = computed(() => {
  if (playerRef.value) {
    return playerRef.value.pageCount
  } else {
    return 1
  }
})
const deviceUuid = computed(() => {
  if (playerRef.value && playerRef.value.plays.length > 0) {
    const plays = playerRef.value.plays
    const index = playerRef.value.activeIndex
    return plays[index].deviceUuid
  } else {
    return ''
  }
})

const editVideo = async (device: IDevice) => {
  const index = playerRef.value.activeIndex
  const channelId = playerRef.value.plays[index].channelId
  const subType = playerRef.value.plays[index].subType
  const uuid = playerRef.value.plays[index].uuid
  const params = {
    uuid,
    channelId,
    subType,
    deviceUuid: device.uuid
  }
  let newUuid
  if (uuid) {
    //修改
    const res: any = await editVideoRequest(params)
    newUuid = res.uuid
  } else {
    //新增
    const res: any = await addVideoRequest(params)
    newUuid = res.uuid
  }
  playerRef.value.plays[index] = {
    channelId,
    subType,
    deviceUuid: device.uuid,
    uuid: newUuid
  }
  nextTick(() => {
    playerRef.value.play(channelId, device.uuid)
  })
  await playerRef.value.getVideoList()
}

const nextPage = () => {
  if (page.value >= pageCount.value) {
    return
  }
  playerRef.value.page = playerRef.value.page + 1
  playerRef.value.handlePlays()
}
const prevPage = () => {
  if (page.value <= 1) {
    return
  }
  playerRef.value.page = playerRef.value.page - 1
  playerRef.value.handlePlays()
}
const changeVideoSplit = () => {
  playerRef.value.initVideo()
}

// 一键播放
const batchPlay = async () => {
  const [res1, res2] = await Promise.all([
    areaListRequest(),
    deviceListRequest()
  ])
  const areaList = res1.placeList ?? []
  const deviceList = res2.deviceInfoList ?? []

  // 提取IP地址的最后一段数字，用于设备排序
  const getIpLastSegment = (ip: string): number => {
    if (!ip) return 0
    const segments = ip.split('.')
    const lastSegment = segments[segments.length - 1]
    return parseInt(lastSegment) || 0
  }

  // 1. 为每个区域初始化children和devices数组
  const areaMap = new Map()
  areaList.forEach((area: any) => {
    areaMap.set(area.placeId, {
      ...area,
      children: [],
      devices: []
    })
  })

  // 2. 将设备添加到对应的区域上，并按IP最后一段排序
  deviceList.forEach((device: any) => {
    const area = areaMap.get(device.placeId)
    if (area) {
      area.devices.push(device)
    }
  })

  // 对每个区域内的设备按IP最后一段排序
  areaMap.forEach((area: any) => {
    area.devices.sort((a: any, b: any) => {
      return getIpLastSegment(a.ip) - getIpLastSegment(b.ip)
    })
  })

  // 3. 构建树结构（将子区域添加到父区域的children中）
  const rootAreas: any[] = []
  areaMap.forEach((area: any) => {
    if (!area.pid || area.pid === '' || area.pid === '0') {
      // 根节点
      rootAreas.push(area)
    } else {
      // 子节点，添加到父节点的children中
      const parentArea = areaMap.get(area.pid)
      if (parentArea) {
        parentArea.children.push(area)
      } else {
        // 如果找不到父节点，当作根节点处理
        rootAreas.push(area)
      }
    }
  })

  // 4. 递归遍历树，收集所有设备（父区域设备在前，子区域设备在后）
  const sortedDeviceList: any[] = []

  const collectDevices = (area: any) => {
    // 先添加当前区域的设备
    sortedDeviceList.push(...area.devices)

    // 再递归处理子区域
    area.children.forEach((childArea: any) => {
      collectDevices(childArea)
    })
  }

  // 从所有根节点开始遍历
  rootAreas.forEach((rootArea: any) => {
    collectDevices(rootArea)
  })

  const params = {
    screenVideoList: sortedDeviceList.map((device: any, index: number) => ({
      deviceUuid: device.uuid,
      channelId: index + 1
    })),
    subType: 'sub',
    screenType: ''
  }
  await batchAddVideoRequest(params)
  await playerRef.value.initVideo()
}

// 一键停止
const batchStop = async () => {
  const params = {
    screenVideoList: [],
    subType: 'sub',
    screenType: ''
  }
  await batchAddVideoRequest(params)
  await playerRef.value.initVideo()
}
</script>

<style lang="less" scoped>
.two-screen {
  width: 100%;
  height: 100%;
  background: url(@/assets/img/screen/bg.png) no-repeat;
  background-size: 100% 100%;
  color: #ffffff;
  display: flex;
  flex-direction: column;
  user-select: none;
  main {
    padding: 0 60px;

    .main-top {
      display: flex;
      justify-content: space-between;
      .player {
        width: 1172px;
        height: 673px;
      }
      .alarm {
        background: url(@/assets/img/screen/device-list.png);
        width: 273px;
        height: 673px;
      }
    }
    .main-bottom {
      margin-top: 30px;
    }
  }
  footer {
    flex: 1;
    background: url(@/assets/img/screen/footer.png) no-repeat;
    background-position: center center;
  }
}
</style>
