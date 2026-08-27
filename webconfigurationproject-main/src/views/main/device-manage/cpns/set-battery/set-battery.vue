<template>
  <my-dialog title="配置电池" v-model="visible" :footer-hide="true">
    <cpn :data="data" @close="close" />
  </my-dialog>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import Cpn from './cpns/cpn.vue'

defineProps({
  data: {
    type: Object,
    required: true
  }
})

const visible = ref(false)

const close = () => {
  visible.value = false
}

defineExpose({
  visible
})
</script>
