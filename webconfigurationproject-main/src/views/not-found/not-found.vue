<template>
  <div>
    <el-result icon="warning" title="404 not found" sub-title="该页面不存在">
      <template #extra>
        <el-button type="primary" @click="goBack">返回</el-button>
      </template>
    </el-result>
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'

export default defineComponent({
  setup() {
    const goBack = () => {
      window.history.back()
    }
    return { goBack }
  }
})
</script>

<style scoped></style>
