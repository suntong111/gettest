<template>
  <div class="handle-alarm-cpn">
    <el-form label-width="100px">
      <el-form-item label="处理人">
        <el-input v-model="formData.confirmUser" placeholder="请输入处理人" />
      </el-form-item>
      <el-form-item label="被处理人">
        <el-input v-model="formData.processUser" placeholder="请输入被处理人" />
      </el-form-item>
      <el-form-item label="处理意见">
        <el-input
          v-model="formData.suggestion"
          type="textarea"
          placeholder="请输入处理意见"
        />
      </el-form-item>
      <el-form-item label="报警等级">
        <el-radio-group v-model="formData.alarmLevel">
          <el-radio
            v-for="item in alarmLevels"
            :key="item.value"
            :label="item.value"
            >{{ item.label }}</el-radio
          >
        </el-radio-group>
      </el-form-item>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import localCache from '@/utils/cache'
import { edit } from '@/api/main/alarm-query/alarm-query'
import { ElMessage } from 'element-plus'
import { alarmLevels } from '@/utils/constant'

const props = defineProps({
  data: {
    type: Object,
    required: true
  },
  confirmType: {
    type: String,
    required: true
  }
})
const emit = defineEmits(['success'])

const formData = ref({
  confirmUser: localCache.getCache('userInfo')?.username ?? '',
  processUser: '',
  suggestion: '',
  alarmLevel: props.data.alarmLevel ?? 1
})

const submit = async () => {
  await edit({
    uuid: props.data.uuid,
    cmd: props.confirmType,
    ...formData.value
  })
  ElMessage.success('操作成功')
  emit('success')
}

defineExpose({
  submit
})
</script>
