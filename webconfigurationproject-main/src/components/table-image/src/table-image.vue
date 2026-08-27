<template>
  <div class="table-image">
    <el-image
      class="img"
      :style="{ width: width, height: height }"
      :src="srcData"
      fit="cover"
      @click="toPreview"
    >
    </el-image>
    <preview-img
      :src="srcData"
      :area="area"
      v-model="previewVisible"
    ></preview-img>
  </div>
</template>

<script lang="ts">
import { computed, defineComponent, ref } from 'vue'
import PreviewImg from '../../screen-alarm/src/cpns/preview-img.vue'

export default defineComponent({
  name: 'TableImage',
  components: { PreviewImg },
  props: {
    src: {
      type: [String, Array],
      require: true
    },
    width: {
      type: String,
      default: '90px'
    },
    height: {
      type: String,
      default: '52px'
    },
    area: {
      type: Array,
      default: () => {
        return []
      }
    }
  },
  setup(props) {
    const srcData: any = computed(() => {
      if (Array.isArray(props.src)) {
        return props.src[0]
      } else {
        return props.src
      }
    })

    const previewVisible = ref(false)
    const toPreview = () => {
      previewVisible.value = true
    }
    return { srcData, previewVisible, toPreview }
  }
})
</script>
<style lang="less" scoped>
.table-image {
  cursor: pointer;
}
</style>
