<template>
  <div class="page-header">
    <div class="header-left">
      <slot name="title">{{ title }}</slot>
    </div>
    <div class="header-right">
      <slot name="extra"></slot>
    </div>
  </div>
</template>

<script lang="ts">
//该组件用于展示一个卡片的头部标题和额外内容
import { defineComponent } from 'vue'
export default defineComponent({
  name: 'PageHeader',
  props: {
    title: {
      type: String,
      default: ''
    }
  },
  setup() {
    return {}
  }
})
</script>

<style scoped lang="less">
.page-header {
  margin-bottom: var(--page-margin);
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
  .header-left {
    font-weight: var(--el-font-weight-bold);
    font-size: var(--el-font-size-large);
  }
  .header-right {
    display: flex;
    align-items: center;
  }
}
</style>
