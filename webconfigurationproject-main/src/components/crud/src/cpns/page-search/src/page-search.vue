<template>
  <div class="page-search">
    <!-- 监听回车键，捕获阶段阻止事件冒泡和默认行为，触发confirm方法，防止el-select等组件回车时的默认行为 -->
    <my-form
      ref="myFormRef"
      :formItems="formItems"
      :model-value="modelValue"
      @update:modelValue="change"
      :inline="true"
      labelWidth="auto"
      @keydown.enter.capture.stop.prevent="confirm"
    >
      <template #footer>
        <el-button @click="confirm" type="primary">
          {{ confirmButtonText }}
        </el-button>
        <el-button @click="reset()">重置</el-button>
      </template>
    </my-form>
  </div>
</template>

<script lang="ts">
import { defineComponent, ref } from 'vue'
import MyForm from '../../my-form'

export default defineComponent({
  name: 'PageSearch',
  components: { MyForm },
  emits: ['update:modelValue', 'confirm'],
  props: {
    formItems: {
      type: Object,
      required: true
    },
    modelValue: {
      type: Object,
      required: true
    },
    confirmButtonText: {
      type: String,
      default: '确认'
    }
  },
  setup(props, { emit }) {
    const myFormRef = ref()

    const change = (val: any) => {
      emit('update:modelValue', val)
    }

    const confirm = () => {
      const formRef = myFormRef.value.formRef
      formRef.validate((valid: boolean) => {
        if (valid) {
          emit('confirm', formRef)
        }
      })
    }
    const reset = () => {
      myFormRef.value.formRef.resetFields()
    }

    return {
      change,
      myFormRef,
      confirm,
      reset
    }
  }
})
</script>

<style scoped lang="less"></style>
