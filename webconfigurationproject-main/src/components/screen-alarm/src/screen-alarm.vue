<template>
  <div class="screen-alarm">
    <header @click="getAlarmHistory">实时报警</header>
    <main>
      <div class="arrow-top">
        <img
          src="@/assets/img/screen/alarm-top.png"
          @click="prevPage"
          :class="['arrow', { disabled: alarmHistoryPage <= 1 }]"
        />
      </div>

      <div class="content">
        <div
          v-for="item in alarmHistory"
          :key="item.uuid"
          :class="[
            'content-item',
            { 'highlight-animation': highlightList.has(item.uuid) }
          ]"
          @click="toPreview(item)"
        >
          <img class="img" :src="BASE_URL + item.md5" />
          <div
            v-for="(i, index) in item.detBox"
            :key="index"
            :style="{
              border: '1px solid red',
              position: 'absolute',
              width: i.w * 100 + '%',
              height: i.h * 100 + '%',
              left: i.x * 100 + '%',
              top: i.y * 100 + '%'
            }"
          ></div>
          <div class="item-text">
            <div>报警时间：{{ item.createTime }}</div>
            <div>报警类型：{{ item.jobType }}</div>
            <div>报警设备：{{ item.deviceName }}</div>
          </div>
        </div>
      </div>

      <div class="arrow-bottom">
        <img
          src="@/assets/img/screen/alarm-bottom.png"
          @click="nextPage"
          :class="[
            'arrow',
            {
              disabled:
                alarmHistoryPage === Math.ceil(alarmHistoryTotal / pageSize)
            }
          ]"
        />
      </div>
    </main>
    <preview-img
      :src="previewUrl"
      :area="previewArea"
      v-model="previewVisible"
    ></preview-img>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { list as alarmListRequest } from '@/api/main/alarm-query/alarm-query'
import { IAlarm } from '@/api/main/alarm-query/type'
import { BASE_URL } from '@/api/request/config'
import PreviewImg from './cpns/preview-img.vue'
import { getClass } from '@/utils'

const props = defineProps({
  pageSize: {
    type: Number,
    default: 4
  }
})

//实时报警
const alarmHistory = ref<IAlarm[]>([])
const alarmHistoryTotal = ref(0)
const alarmHistoryPage = ref(1)
const highlightList = ref<Set<string>>(new Set())
const prevPage = () => {
  alarmHistoryPage.value--
  getAlarmList()
}
const nextPage = () => {
  alarmHistoryPage.value++
  getAlarmList()
}
const addHighlight = (uuid: string) => {
  highlightList.value.add(uuid)
  setTimeout(() => {
    highlightList.value.delete(uuid)
  }, 5000)
}
const getAlarmList = async (isHighlight = false) => {
  const params = {
    page: alarmHistoryPage.value,
    pageSize: props.pageSize
  }
  const { taskDataList, total } = await alarmListRequest(params)
  if (taskDataList.length > 0) {
    alarmHistory.value = taskDataList
    alarmHistoryTotal.value = total
    if (isHighlight) {
      addHighlight(alarmHistory.value[0].uuid)
    }
  }
}
getAlarmList()

const previewUrl = ref('')
const previewArea = ref([])
const previewVisible = ref(false)
const toPreview = (data: any) => {
  previewUrl.value = BASE_URL + data.md5
  previewArea.value = data.detBox.map((i: any) => {
    return {
      ...i,
      class: getClass(data.jobType, data.content)
    }
  })
  previewVisible.value = true
}

const getAlarmHistory = () => {
  alarmHistoryPage.value = 1
  getAlarmList(true)
}
defineExpose({
  getAlarmHistory
})
</script>

<style lang="less" scoped>
.screen-alarm {
  header {
    height: 70px;
    line-height: 70px;
    text-align: center;
    font-size: 20px;
    font-weight: 700;
  }
  main {
    padding: 4px 36px 20px 36px;
    height: calc(100% - 70px);
    .content-item {
      position: relative;
      margin-top: 16px;
      cursor: pointer;
      overflow: hidden;
      border: 1px solid transparent;
      .img {
        display: block;
        width: 100%;
        height: 117px;
      }
      .item-text {
        width: 100%;
        background: rgba(0, 20, 55, 0.7);
        position: absolute;
        bottom: 0px;
        font-size: 12px;
        color: #20f0ff;
        div {
          margin-top: 5px;
        }
        div:nth-last-child(1) {
          margin-bottom: 5px;
        }
      }
    }
    .content-item:nth-child(1) {
      margin-top: 4px;
    }
    .arrow-bottom,
    .arrow-top {
      text-align: center;
    }
    .arrow-bottom {
      margin-top: 7px;
    }
    .arrow {
      cursor: pointer;
    }
    .disabled {
      pointer-events: none;
    }
  }
  @keyframes flash {
    0% {
      border-color: transparent;
    }
    50% {
      border-color: red;
    }
    100% {
      border-color: transparent;
    }
  }
  .highlight-animation {
    border: 2px solid red;
    animation: flash 1s infinite;
  }
}
</style>
