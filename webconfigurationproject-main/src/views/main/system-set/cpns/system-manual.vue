<template>
  <div class="system-manual">
    <el-button type="primary" icon="Document" @click="openManual"
      >查看系统使用说明</el-button
    >
  </div>
</template>

<script lang="ts" setup>
import { BASE_URL } from '@/api/request/config'

const openManual = async () => {
  const url = BASE_URL + '/webMims/manualFile?r=' + Math.random()
  window.open(url, '_blank')
}
</script>
