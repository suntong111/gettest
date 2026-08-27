<template>
  <my-dialog
    :title="title"
    v-model="visible"
    width="30%"
    append-to-body
    @confirm="confirm"
  >
    <operator-auth-cpn
      v-if="!isVerified"
      ref="authRef"
      @verified="onVerified"
    />
    <handle-alarm-cpn
      v-else
      ref="cpnRef"
      :data="data"
      :confirm-type="confirmType"
      :confirm-user="operatorName"
      @success="success"
    />
  </my-dialog>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import HandleAlarmCpn from './cpns/handle-alarm-cpn.vue'
import OperatorAuthCpn from './cpns/operator-auth-cpn.vue'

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

const emit = defineEmits(['success'])

const visible = ref(false)
const cpnRef = ref()
const authRef = ref()
const isVerified = ref(false)
const operatorName = ref('')

const title = computed(() => {
  if (!isVerified.value) return '权限校验'
  if (props.confirmType === 'recover') return '恢复报警'
  if (props.confirmType === 'false') return '标记误报'
  return '处理报警'
})

const onVerified = (payload: any) => {
  isVerified.value = true
  operatorName.value = payload?.username ?? ''
}

const confirm = () => {
  if (isVerified.value) {
    cpnRef.value.submit()
    return
  }
  authRef.value.submit()
}

const success = () => {
  visible.value = false
  emit('success')
}

defineExpose({
  visible
})
</script>
