<template>
  <div>
    <my-descriptions
      :data="descData"
      :desc-items="descConfig"
      :column="2"
    ></my-descriptions>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { batteryDetailRequest } from '@/api/main/device-manage/device-manage'

const props = defineProps({
  data: {
    type: Object,
    required: true
  }
})

const descConfig = [
  { prop: 'batteryIp', label: '电池ip' },
  { prop: 'status', label: '电池状态' },
  { prop: 'batteryPort', label: '电池端口' },
  { prop: 'deviceName', label: '摄像头' },
  { prop: 'batteryId', label: '电池id' },
  { prop: 'dianLiang', label: '电池电量' },
  { prop: 'batteryType', label: '电池类型' },
  { prop: 'dianYa', label: '电池电压' },
  { prop: 'batteryBps', label: '电池速率' },
  { prop: 'dianLiu', label: '电池电流' },
  { prop: 'outV1', label: '输出电压1' },
  { prop: 'outV2', label: '输出电压2' },
  { prop: 'dischargeTime', label: '上次放电时间' }
]

const descData = ref({})
const getData = async () => {
  const params = {
    deviceUuid: props.data.uuid
  }
  descData.value = await batteryDetailRequest(params)
}
getData()
</script>
