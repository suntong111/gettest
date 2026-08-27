<template>
  <adaptive-page>
    <div class="one-screen">
      <screen-title :title="title" :sub-title="subTitle"></screen-title>
      <main>
        <div class="video-region">
          <el-row class="region-row" :gutter="30">
            <el-col :span="12">
              <play-1 ref="play1Ref"></play-1>
            </el-col>
            <el-col :span="12">
              <play-2 ref="play2Ref"></play-2>
            </el-col>
          </el-row>
          <el-row class="region-row" :gutter="30">
            <el-col :span="12">
              <play-3></play-3>
            </el-col>
            <el-col :span="12">
              <play-4></play-4>
            </el-col>
          </el-row>
        </div>
        <screen-alarm
          ref="screenAlarmRef"
          class="alarm"
          :page-size="5"
        ></screen-alarm>
      </main>
      <footer></footer>
    </div>
  </adaptive-page>
</template>

<script lang="ts" setup>
import { ref, onUnmounted } from 'vue'
import { createSocket } from '@/utils/socket'
import ScreenTitle from '@/components/screen-title'
import ScreenAlarm from '@/components/screen-alarm'
import Play1 from './cpns/play-1.vue'
import Play2 from './cpns/play-2.vue'
import Play3 from './cpns/play-3.vue'
import Play4 from './cpns/play-4.vue'
import local from '@/utils/cache'
import { list as titleRequest } from '@/api/main/system-set/title-config'

//处理标题
const title = ref('')
const subTitle = ref('')
const getTitle = async () => {
  const { titleList } = await titleRequest()
  const val1 = titleList.find((i) => i.screenType === '标题')
  title.value = val1 ? val1.content : ''
  const val2 = titleList.find((i) => i.screenType === '四画面护帮监控-副标题')
  subTitle.value = val2 ? val2.content : ''
}
getTitle()

const screenAlarmRef = ref()
const play1Ref = ref()
const play2Ref = ref()

//连接ws
const socket = createSocket()
socket.receive((data: any) => {
  if (data.wst === 'machinePosition') {
    //处理前护帮视频变化
    play1Ref.value.handleFirstVideo(data.data)
  }
  if (data.wst !== 'machinePosition' && data.wst !== 'sprag_fold') {
    //处理报警变化
    play2Ref.value.handleSecondVideo(data.data)
  }
  if (data.wst !== 'machinePosition') {
    screenAlarmRef.value.getAlarmHistory()
  }
})

//页面定时刷新
const refreshTime = local.getCache('refresh-time') ?? 30
let refreshTimer: any = null
const createRefresh = () => {
  refreshTimer = setInterval(() => {
    location.reload()
  }, refreshTime * 60 * 1000)
}
createRefresh()
const destroyRefresh = () => {
  refreshTimer && clearInterval(refreshTimer)
}

onUnmounted(() => {
  //关闭ws
  socket.close()
  //销毁定时刷新
  destroyRefresh()
})
</script>

<style lang="less" scoped>
.one-screen {
  width: 100%;
  height: 100%;
  background: url(@/assets/img/screen/bg.png) no-repeat;
  color: #ffffff;
  display: flex;
  flex-direction: column;

  main {
    padding: 0 60px;
    flex: 1;
    display: flex;
    .video-region {
      flex: 1;
      .region-row {
        height: 50%;
      }
    }
    .alarm {
      background: url(@/assets/img/screen/one-screen-alarm.png) no-repeat;
      background-size: 100% 100%;
      width: 350px;
      height: 100%;
      margin-left: 77px;
    }
  }
  footer {
    height: 105px;
    background: url(@/assets/img/screen/footer.png) no-repeat;
    background-position: center center;
  }
}
</style>

<style lang="less">
.one-screen {
  .alarm {
    main {
      padding: 24px 71px 0 71px;
      .content-item {
        margin-top: 20px;
        .img {
          height: 117px;
        }
      }
      .arrow-top {
        margin-bottom: 24px;
      }
      .arrow-bottom {
        margin-top: 24px;
      }
    }
  }
}
</style>
