<template>
  <div class="head-tail">
    <el-form :model="formData" :label-width="120" :rules="rules" ref="formRef">
      <el-form-item label="机头相机" prop="headDeviceUuid">
        <el-select v-model="formData.headDeviceUuid">
          <el-option
            v-for="item in deviceList"
            :key="item.uuid"
            :label="item.deviceName"
            :value="item.uuid"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="机尾相机" prop="tailDeviceUuid">
        <el-select v-model="formData.tailDeviceUuid">
          <el-option
            v-for="item in deviceList"
            :key="item.uuid"
            :label="item.deviceName"
            :value="item.uuid"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="切换时间(s)" prop="pollInterval">
        <el-input-number v-model="formData.pollInterval" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">确定</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import {
  editHeadTailVideoRequest,
  headTailVideoRequest
} from '@/api/main/system-set/head-tail'
import { ElMessage } from 'element-plus'

const formData = ref({
  headDeviceUuid: '',
  headSubType: 'sub',
  tailDeviceUuid: '',
  tailSubType: 'sub',
  pollInterval: 1
})
const rules = {
  headDeviceUuid: [
    {
      required: true,
      message: '机头相机不能为空',
      trigger: 'change'
    }
  ],
  tailDeviceUuid: [
    {
      required: true,
      message: '机尾相机不能为空',
      trigger: 'change'
    }
  ],
  pollInterval: [
    {
      required: true,
      message: '切换时间不能为空',
      trigger: 'blur'
    }
  ]
}

//获取所有设备
const deviceList = ref()
const getDeviceList = async () => {
  const parasm = {
    page: 1
  }
  const { deviceInfoList } = await deviceListRequest(parasm)
  deviceList.value = deviceInfoList
}
getDeviceList()

//获取设置
const getData = async () => {
  formData.value = await headTailVideoRequest()
}
getData()

//提交
const submit = () => {
  editHeadTailVideoRequest(formData.value).then(() => {
    ElMessage.success('保存成功')
    getData()
  })
}
</script>
