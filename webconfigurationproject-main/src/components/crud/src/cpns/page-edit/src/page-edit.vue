<template>
  <el-dialog
    :model-value="visible"
    :title="title"
    destroy-on-close
    @close="close"
  >
    <el-scrollbar max-height="520px">
      <cpn
        ref="cpnRef"
        :model-value="modelValue"
        :formItems="formItems"
        @update:modelValue="changeData"
      />
    </el-scrollbar>
    <template #footer>
      <el-button @click="close"> 取消 </el-button>
      <el-button type="primary" @click="confirm"> 确认 </el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts">
import { defineComponent, ref } from 'vue'
import Cpn from './cpns/cpn.vue'

export default defineComponent({
  name: 'PageEdit',
  components: { Cpn },
  emits: ['update:modelValue', 'update:visible', 'confirm'],
  props: {
    formItems: {
      type: Object,
      require: true
    },
    modelValue: {
      type: Object,
      require: true
    },
    visible: {
      type: Boolean,
      require: true
    },
    confirmButtonText: {
      type: String,
      default: '确定'
    },
    labelWidth: {
      type: String,
      default: 'auto'
    },
    title: {
      type: String,
      default: ''
    }
  },
  setup(props: any, { emit }) {
    const changeData = (data: any) => {
      emit('update:modelValue', data)
    }

    const cpnRef = ref()

    const confirm = () => {
      const formRef = cpnRef.value.myFormRef.formRef
      formRef.validate((valid: any) => {
        if (valid) {
          emit('confirm', formRef)
        }
      })
    }

    const reset = () => {
      const formRef = cpnRef.value.myFormRef.value.formRef
      formRef.resetFields()
    }

    const close = () => {
      emit('update:visible', false)
    }

    return {
      changeData,
      cpnRef,
      confirm,
      reset,
      close
    }
  }
})
</script>
