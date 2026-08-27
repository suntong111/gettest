<style lang="less" scoped>
#my-image {
  overflow: hidden;
  width: 100%;
  height: 100%;
  img {
    width: 100%;
    height: 100%;
    display: block;
    object-fit: fill;
  }
}
</style>

<template>
  <div id="my-image">
    <img v-if="src" :src="BASE_URL + src" />
    <img v-else :src="defaultImg" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { BASE_URL } from '@/api/request/config'
import defaultImg from './default.png'
const props = defineProps({
  item: {
    type: Object,
    default() {
      return {}
    }
  }
})
const src = computed(() => {
  return props.item.configMap.src.value
})
</script>
<script>
export default {
  name: 'MyImage'
}
</script>
