<template>
  <el-dialog
    class="my-dialog"
    v-model="visible"
    :title="title"
    :width="width"
    destroy-on-close
    @close="close"
    @closed="closed"
    :append-to-body="appendToBody"
    :close-on-click-modal="closeOnClickModal"
    :show-close="showClose"
  >
    <el-scrollbar class="dialog-content" max-height="520px">
      <slot></slot>
    </el-scrollbar>
    <template #footer v-if="!footerHide">
      <el-button @click="close" v-show="showClose"> 取消 </el-button>
      <el-button type="primary" :loading="loading" @click="confirm">
        确定
      </el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts">
import { defineComponent, ref, watch } from 'vue'

export default defineComponent({
  name: 'MyDialog',
  props: {
    modelValue: {
      type: Boolean,
      default: false
    },
    width: {
      type: [String, Number],
      default: '800px'
    },
    title: {
      type: String,
      default: ''
    },
    footerHide: {
      type: Boolean,
      default: false
    },
    appendToBody: {
      type: Boolean,
      default: false
    },
    closeOnClickModal: {
      type: Boolean,
      default: true
    },
    showClose: {
      type: Boolean,
      default: true
    },
    loading: {
      type: Boolean,
      default: false
    }
  },
  emits: ['update:model-value', 'confirm', 'close', 'closed'],
  setup(props, { emit }) {
    const visible = ref(props.modelValue)
    watch(
      () => props.modelValue,
      () => {
        visible.value = props.modelValue
      }
    )

    const confirm = async () => {
      emit('confirm')
    }

    const close = () => {
      visible.value = false
      emit('update:model-value', false)
      emit('close')
    }

    const closed = () => {
      emit('closed')
    }

    return {
      close,
      visible,
      confirm,
      closed
    }
  }
})
</script>

<style lang="less">
.my-dialog {
  .dialog-content {
    padding: 0 40px;
  }
  .el-dialog__header {
    padding-bottom: var(--el-dialog-padding-primary);
    border-bottom: 1px solid #d5deee;
    margin-right: 0;
  }
  .el-dialog__body {
    padding: 40px 4px 40px 4px;
  }
  .el-dialog__footer {
    --el-dialog-padding-primary: 40px;
    padding-top: 0px;
  }
}
</style>
