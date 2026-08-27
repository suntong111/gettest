<template>
  <my-form
    ref="myFormRef"
    :formItems="formItems"
    v-model="formData"
    labelWidth="130px"
  >
  </my-form>
</template>

<script lang="ts" setup>
import { ref, watch } from 'vue'

const props = defineProps({
  modelValue: {
    type: Object
  },
  formItems: {
    type: Array,
    required: true
  }
})
const emit = defineEmits(['close', 'confirm', 'update:modelValue'])

const formData = ref({ ...props.modelValue })

watch(
  () => formData.value,
  () => {
    console.log('watch', props.modelValue)
    emit('update:modelValue', formData.value)
  }
)

const myFormRef = ref()

const confirm = () => {
  myFormRef.value.formRef.validate((valid: any) => {
    if (valid) {
      emit('confirm', formData.value)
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
