<style lang="less" scoped>
.area {
  width: 100%;
  height: 100%;
  cursor: pointer;
}
.area-mode-view {
  .area-draw {
    pointer-events: none;
  }
}
</style>

<template>
  <div
    :class="['area', { 'area-mode-view': mode === 'view' }]"
    @dblclick.stop="goToAreaPage"
    title="双击可进入子区域"
  >
    <!--绘制区域-->
    <draw-area-wrap
      ref="drawAreaWrapRef"
      class="area-draw"
      v-model="item.configMap.data.value"
      :color="color"
    ></draw-area-wrap>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import DrawAreaWrap from './cpns/draw-area/draw-area-wrap.vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

const props = defineProps({
  mode: {
    type: String,
    default: 'edit'
  },
  item: {
    type: Object,
    default() {
      return {}
    }
  }
})

const areaId = computed(() => {
  return props.item.configMap.area.value
})

const color = computed(() => {
  return {
    pointColor: props.item.configMap.bgColor.value,
    bgColor: props.item.configMap.bgColor.value,
    curPointColor:
      props.mode === 'view'
        ? 'props.item.configMap.bgColor.value'
        : 'rgba(220,220,220,1)'
  }
})

const router = useRouter()
const goToAreaPage = (e) => {
  if (props.mode !== 'view') {
    return
  }
  if (!areaId.value) {
    ElMessage.warning('未绑定区域')
    return
  }
  router.push({
    path: '/screen',
    query: { id: areaId.value }
  })
}
</script>
<script>
export default {
  name: 'MyArea'
}
</script>
