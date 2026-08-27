<template>
  <el-dialog
    class="preview-img"
    title="预览"
    :model-value="modelValue"
    @close="close"
    width="50%"
    @opened="opened"
    :append-to-body="true"
  >
    <div class="content">
      <img class="img" :src="src" />
      <el-tooltip
        :visible="tooltipVisible"
        placement="top"
        v-for="(item, index) in area"
        :key="index"
        :content="item.class"
      >
        <div
          :style="{
            border: '1px solid red',
            position: 'absolute',
            width: item.w * 100 + '%',
            height: item.h * 100 + '%',
            left: item.x * 100 + '%',
            top: item.y * 100 + '%'
          }"
        ></div>
      </el-tooltip>
    </div>
  </el-dialog>
</template>

<script lang="ts" setup>
import { ref } from 'vue'

defineProps({
  modelValue: {
    type: Boolean
  },
  src: {
    type: String,
    required: true
  },
  area: {
    type: Array as any
  }
})

const tooltipVisible = ref(false)

const opened = () => {
  tooltipVisible.value = true
}

const emit = defineEmits(['update:modelValue'])
const close = () => {
  tooltipVisible.value = false
  emit('update:modelValue', false)
}
</script>

<style lang="less" scoped>
.preview-img {
  .content {
    position: relative;
    overflow: hidden;
    .img {
      width: 100%;
    }
  }
}
</style>
