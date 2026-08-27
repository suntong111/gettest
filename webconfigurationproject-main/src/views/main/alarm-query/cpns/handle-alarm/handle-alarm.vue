<template>
  <my-dialog
    :title="title"
    v-model="visible"
    width="30%"
    append-to-body
    @confirm="confirm"
  >
    <handle-alarm-cpn
      ref="cpnRef"
      :data="data"
      :confirm-type="confirmType"
      @success="success"
    />
  </my-dialog>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import HandleAlarmCpn from './cpns/handle-alarm-cpn.vue'

const props = defineProps({
  data: {
    type: Object,
    required: true
  },
  confirmType: {
    type: String,
    default: 'confirm'
  }
})

const title = computed(() => {
  if (props.confirmType === 'recover') return '恢复报警'
  if (props.confirmType === 'false') return '标记误报'
  return '处理报警'
})

const emit = defineEmits(['success'])

const visible = ref(false)
const cpnRef = ref()
const confirm = () => {
  cpnRef.value.submit()
}

const success = () => {
  visible.value = false
  emit('success')
}

defineExpose({
  visible
})
</script>
