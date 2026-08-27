<template>
  <my-form
    ref="myFormRef"
    :formItems="formItems"
    :model-value="modelValue"
    @update:modelValue="change"
    labelWidth="130px"
  >
  </my-form>
</template>

<script lang="ts" setup>
import { ref } from 'vue'

defineProps({
  modelValue: {
    type: Object
  },
  formItems: {
    type: Array,
    required: true
  }
})
const emit = defineEmits(['close', 'confirm', 'update:modelValue'])

const change = (val: any) => {
  emit('update:modelValue', val)
}

const myFormRef = ref()

const confirm = () => {
  myFormRef.value.formRef.validate((valid: any) => {
    if (valid) {
      emit('confirm', myFormRef.value.formData)
    }
  })
}

defineExpose({
  confirm
})
</script>
<style lang="less" scoped>
.control-btn {
  text-align: right;
}
.mt {
  margin-top: var(--page-margin);
}
</style>
