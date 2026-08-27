<template>
  <el-dialog title="编辑" v-model="visible" destroy-on-close>
    <cpn
      ref="cpnRef"
      :model-value="modelValue"
      :formItems="formItems"
      @update:modelValue="changeData"
      @close="close"
      @confirm="submit"
    />
    <template #footer>
      <el-button @click="close">取消</el-button>
      <el-button type="primary" @click="confirm"> 确定 </el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import Cpn from './cpns/cpn.vue'

defineProps({
  modelValue: {
    type: Object
  },
  formItems: {
    type: Array,
    required: true
  }
})
const emit = defineEmits(['submit', 'update:modelValue'])

const changeData = (data: any) => {
  emit('update:modelValue', data)
}

const visible = ref(false)
const cpnRef = ref()
const close = () => {
  visible.value = false
}
const confirm = () => {
  cpnRef.value.confirm()
}
const submit = (data: any) => {
  emit('submit', data)
}

defineExpose({
  visible
})
</script>
