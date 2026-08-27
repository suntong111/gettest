<template>
  <my-dialog title="电池状态" v-model="visible" :footer-hide="true">
    <cpn ref="cpnRef" :data="data" />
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

defineExpose({
  visible
})
</script>
