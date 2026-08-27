<template>
  <my-form
    ref="myFormRef"
    :formItems="formItems"
    :model-value="modelValue"
    @update:modelValue="change"
    labelWidth="200px"
  >
  </my-form>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import MyForm from '../../../my-form'

defineProps({
  modelValue: {
    type: Object
  },
  formItems: {
    type: Array,
    required: true
  }
})
const emit = defineEmits(['update:modelValue'])

const change = (val: any) => {
  emit('update:modelValue', val)
}

const myFormRef = ref()

defineExpose({
  myFormRef
})
</script>
