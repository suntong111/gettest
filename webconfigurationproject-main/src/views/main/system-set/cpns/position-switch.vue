<template>
  <el-form :model="formData" :label-width="140" :rules="rules" ref="formRef">
    <el-form-item label="相机定位开关" prop="autoSwitch">
      <el-switch
        v-model="formData.autoSwitch"
        :active-value="1"
        :inactive-value="0"
      />
    </el-form-item>
    <el-form-item label="后护帮检测开关" prop="backSpragEnable">
      <el-switch
        v-model="formData.backSpragEnable"
        :active-value="1"
        :inactive-value="0"
      />
    </el-form-item>
    <el-form-item label="煤机侦听端口" prop="positionListenPort">
      <el-input-number v-model="formData.positionListenPort" :min="0" />
    </el-form-item>
    <el-form-item label="默认空闲预置位" prop="freePreset">
      <el-input-number v-model="formData.freePreset" :min="0" />
    </el-form-item>
    <el-form-item label="工作面方向" prop="workingDirection">
      <el-select v-model="formData.workingDirection">
        <el-option label="相同" :value="0" />
        <el-option label="相反" :value="1" />
      </el-select>
    </el-form-item>
    <el-form-item>
      <el-button type="primary" @click="submit">确定</el-button>
    </el-form-item>
  </el-form>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import {
  positionSwitchRequest,
  editPositionSwitchRequest
} from '@/api/main/system-set/position-switch'
import { ElMessage } from 'element-plus'

const formData = ref({
  positionListenPort: 0,
  autoSwitch: 0,
  freePreset: 1,
  backSpragEnable: 0,
  workingDirection: ''
})
const rules = {
  positionListenPort: [
    {
      required: true,
      message: '煤机位置监听端口不能为空',
      trigger: 'blur'
    }
  ],
  workingDirection: [
    {
      required: true,
      message: '工作面方向不能为空',
      trigger: 'change'
    }
  ]
}

//获取设置
const getData = async () => {
  formData.value = await positionSwitchRequest()
}
getData()

//提交
const submit = () => {
  editPositionSwitchRequest(formData.value).then(() => {
    ElMessage.success('保存成功')
    getData()
  })
}
</script>
