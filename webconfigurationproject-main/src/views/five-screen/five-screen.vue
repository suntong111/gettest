<!--顺槽支架监控-->
<template>
  <adaptive-page>
    <div class="five-screen">
      <screen-title :title="title" :sub-title="subTitle"></screen-title>
      <main>
        <div class="main-video">
          <div class="video-top">
            <front ref="frontRef" class="top-front"></front>
            <follow ref="followRef" class="top-follow"></follow>
            <after ref="afterRef" class="top-after"></after>
          </div>
          <div class="video-bottom">
            <switchable class="bottom-video" :channelId="1"></switchable>
            <switchable class="bottom-video middle" :channelId="2"></switchable>
            <switchable class="bottom-video" :channelId="3"></switchable>
          </div>
        </div>
        <screen-alarm
          ref="screenAlarmRef"
          class="main-alarm"
          :page-size="5"
        ></screen-alarm>
      </main>
      <footer></footer>
    </div>
  </adaptive-page>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { createSocket } from '@/utils/socket'
import ScreenTitle from '@/components/screen-title'
import After from './cpns/after.vue'
import Follow from './cpns/follow.vue'
import Front from './cpns/front.vue'
import switchable from './cpns/switchable.vue'
import screenAlarm from '@/components/screen-alarm'
import { list as titleRequest } from '@/api/main/system-set/title-config'

//处理标题
const title = ref('')
const subTitle = ref('')
const getTitle = async () => {
  const { titleList } = await titleRequest()
  const val1 = titleList.find((i) => i.screenType === '标题')
  title.value = val1 ? val1.content : ''
  const val2 = titleList.find((i) => i.screenType === '六画面护帮监控-副标题')
  subTitle.value = val2 ? val2.content : ''
}
getTitle()

const frontRef = ref()
const followRef = ref()
const afterRef = ref()
const screenAlarmRef = ref()

//连接ws
const socket = createSocket()
socket.receive((data: any) => {
  if (data.wst === 'machinePosition') {
    //处理前护帮画面
    frontRef.value.handleFirstVideo(data.data)
    //处理跟机画面
    followRef.value.handleFirstVideo(data.data)
    //处理后护帮画面
    afterRef.value.handleFirstVideo(data.data)
  }
  if (data.wst !== 'machinePosition') {
    //处理报警
    screenAlarmRef.value.getAlarmHistory()
  }
})
</script>

<style lang="less" scoped>
.five-screen {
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
    .main-video {
      flex: 1;
      .video-top {
        height: calc(50% - 5px);
        display: flex;
        .top-front {
          flex: 1;
        }
        .top-follow {
          flex: 1;
          height: 100%;
          margin: 0 10px 0 10px;
        }
        .top-after {
          flex: 1;
        }
      }
      .video-bottom {
        height: calc(50% - 5px);
        margin-top: 10px;
        display: flex;
        .bottom-video {
          flex: 1;
        }
        .middle {
          margin: 0 10px 0 10px;
        }
      }
    }
    .main-alarm {
      background: url(@/assets/img/screen/one-screen-alarm.png) no-repeat;
      background-size: 100% 100%;
      width: 350px;
      height: 100%;
      margin-left: 20px;
    }
  }
  footer {
    height: 105px;
    background: url(@/assets/img/screen/footer.png) no-repeat;
    background-position: center center;
  }
}
</style>
