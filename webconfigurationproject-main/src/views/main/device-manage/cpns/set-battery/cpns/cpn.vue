<template>
  <div class="set-battery-cpn">
    <my-form
      ref="myFormRef"
      :formItems="batteryFormConfig"
      v-model="formData"
      labelWidth="130px"
    ></my-form>
    <div class="footer">
      <el-button @click="handleMaintenanceDischarge" v-if="formData.uuid">
        维护放电
      </el-button>
      <el-button @click="removeConfig" v-if="formData.uuid">
        清空电池配置
      </el-button>
      <el-button type="primary" @click="submit"> 确定 </el-button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { batteryFormConfig } from '../../../config/form.config'
import {
  batteryConfigRequest,
  editBatteryConfigRequest,
  removeBatteryConfigRequest,
  maintenanceDischargeRequest
} from '@/api/main/device-manage/device-manage'
import { ElMessage } from 'element-plus'

const props = defineProps({
  data: {
    type: Object,
    required: true
  }
})
const emit = defineEmits(['close'])

const formData = ref<any>({})

const getData = async () => {
  const params = {
    deviceIp: props.data.ip
  }
  formData.value = await batteryConfigRequest(params)
}
getData()

const myFormRef = ref()

const submit = () => {
  const formRef = myFormRef.value.formRef
  formRef.validate((valid: any) => {
    if (valid) {
      const params = {
        ...formData.value,
        deviceIp: props.data.ip
      }
      editBatteryConfigRequest(params).then(() => {
        ElMessage.success('操作成功')
        emit('close')
      })
    }
  })
}
const removeConfig = async () => {
  const params = {
    id: formData.value.uuid
  }
  await removeBatteryConfigRequest(params)
  getData()
  ElMessage.success('操作成功')
}
const handleMaintenanceDischarge = async () => {
  const params = {
    deviceIp: props.data.ip
  }
  await maintenanceDischargeRequest(params)
  getData()
  ElMessage.success('维护放电成功')
}

defineExpose({
  submit
})
</script>

<style scoped>
.set-battery-cpn .footer {
  text-align: right;
}
</style>
