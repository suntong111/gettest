<template>
  <el-icon :color="color" :size="size">
    <component :is="type"></component>
  </el-icon>
</template>

<script lang="ts">
import { defineComponent } from 'vue'

export default defineComponent({
  name: 'MyIcon',
  props: {
    type: {
      type: String,
      require: true
    },
    color: {
      type: String,
      default: 'inherit'
    },
    size: {
      type: String
    }
  },
  setup() {
    return {}
  }
})
</script>

<style scoped></style>
