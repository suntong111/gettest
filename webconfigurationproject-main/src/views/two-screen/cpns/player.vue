<template>
  <div ref="playerRef" class="player" @dblclick="toggleFullscreen">
    <div
      class="video-player-wrap"
      v-for="(item, index) in plays"
      :key="item.channelId + item.uuid"
      :style="videoWindowStyle"
      @click="changeActiveIndex(index)"
    >
      <div
        :class="[
          'video-player-border',
          { 'video-player-border-active': activeIndex === index }
        ]"
      >
        <player-box
          :ref="'playerBoxRef' + item.channelId"
          :close-icon="true"
          @close="closePlayer(item)"
        ></player-box>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, nextTick, ref } from 'vue'
import { videoConfigRequest } from '@/api/main/system-set/video-config'
import {
  videoListRequest,
  ruleListRequest,
  removeVideoRequest,
  userVideoConfigListRequest
} from '@/api/two-screen/two-screen'
import { IVideo } from '@/api/two-screen/type'
import playerBox from '@/components/player'
import { getCurrentInstance } from 'vue'
import localCache from '@/utils/cache'

const plays: any = ref([])
const playerRef = ref<HTMLElement>()

const instance: any = getCurrentInstance()

const pageTotal = ref(0)
const page = ref(1)
const pageSize = ref(1)
const splitRows = ref(2)
const splitCols = ref(2)
const pageCount = computed(() => {
  return Math.ceil(pageTotal.value / pageSize.value)
})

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

const play = (channelId: string, uuid: string) => {
  //播放视频
  const ref = 'playerBoxRef' + channelId
  instance.proxy.$refs[ref][0].play(uuid)
  //显示规则框
  const videoRef = instance.proxy.$refs[ref][0]
  showVideoArea(uuid, videoRef)
}

const handlePlays = () => {
  activeIndex.value = 0
  const lastPageNum = pageTotal.value - (pageCount.value - 1) * pageSize.value
  const length = page.value === pageCount.value ? lastPageNum : pageSize.value
  plays.value = Array.from({ length }, (item, index) => {
    const num = (page.value - 1) * pageSize.value + (index + 1)
    const val = videoList.value.find((i) => i.channelId === num)
    if (val) {
      return {
        ...val
      }
    } else {
      return {
        channelId: num,
        deviceUuid: '',
        subType: 'sub',
        uuid: ''
      }
    }
  })
  //播放视频
  nextTick(() => {
    for (const item of plays.value) {
      if (item.uuid) {
        play(item.channelId, item.deviceUuid)
      }
    }
  })
}

const videoList = ref<IVideo[]>([])
const parseVideoSplitType = (value: number | string | undefined | null) => {
  const splitValue = String(value ?? '')
  if (splitValue === '4') return { rows: 2, cols: 2 }
  if (splitValue === '6') return { rows: 3, cols: 2 }
  if (splitValue === '12') return { rows: 4, cols: 3 }

  const [row = '2', col = '2'] = splitValue.split('')
  const rows = Number(row)
  const cols = Number(col)
  if (rows >= 1 && rows <= 9 && cols >= 1 && cols <= 9) {
    return { rows, cols }
  }
  return { rows: 2, cols: 2 }
}

const getVideoList = async () => {
  const params = {
    page: 1,
    pageSize: pageTotal.value
  }
  const { screenVideoList } = await videoListRequest(params)
  videoList.value = screenVideoList
}
const initVideo = async () => {
  const { maxVideoNum, videoSplitType } = await videoConfigRequest()
  pageTotal.value = maxVideoNum ?? 100
  await getVideoList()
  const { userSplitList } = await userVideoConfigListRequest({
    username: localCache.getCache('userInfo')?.username ?? ''
  })
  const splitLayout = parseVideoSplitType(
    userSplitList[0]?.splitType ?? videoSplitType ?? 22
  )
  page.value = 1
  pageSize.value = splitLayout.rows * splitLayout.cols
  splitRows.value = splitLayout.rows
  splitCols.value = splitLayout.cols
  await handlePlays()
}
initVideo()

const activeIndex = ref(0)
const changeActiveIndex = (index: string | number) => {
  activeIndex.value = Number(index)
}
changeActiveIndex(0)

const videoWindowStyle = computed(() => {
  return {
    width: 100 / splitCols.value + '%',
    height: 100 / splitRows.value + '%'
  }
})

const closePlayer = (player: any) => {
  const params = {
    id: player.uuid
  }
  removeVideoRequest(params).then(() => {
    player.deviceUuid = ''
    player.uuid = ''
    getVideoList()
  })
}

const toggleFullscreen = async () => {
  const playerElement = playerRef.value
  if (!playerElement) return

  if (document.fullscreenElement === playerElement) {
    await document.exitFullscreen()
    return
  }

  await playerElement.requestFullscreen()
}

defineExpose({
  page,
  pageTotal,
  pageSize,
  pageCount,
  plays,
  activeIndex,
  handlePlays,
  getVideoList,
  play,
  initVideo
})
</script>

<style scoped lang="less">
.player {
  height: 100%;
  display: flex;
  flex-wrap: wrap;
  align-content: flex-start;
  .video-player-border {
    height: 100%;
    border: 2px solid transparent;
  }
  .video-player-border-active {
    border: 2px solid red;
  }
}
</style>
