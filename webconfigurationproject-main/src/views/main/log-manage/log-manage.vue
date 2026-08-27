<template>
  <crud
    title="日志管理"
    :columns="columnsConfig"
    :searchFormConfig="searchFormConfig"
    :apis="apis"
    :pageName="pageName"
    :handleResponse="handleResponse"
    :show-add="false"
    :show-export="true"
  >
  </crud>
</template>

<script lang="ts" setup>
import crud from '@/components/crud/src/crud.vue'
import { list, exportExcel } from '@/api/main/log-manage/log-manage'
import { columnsConfig } from './config/columns.config'
import { searchFormConfig } from './config/form.config'

const apis = {
  list,
  exportExcel
}

const pageName = ''

const handleResponse = (result: any) => {
  return {
    List: result.list,
    total: result.total
  }
}
</script>

<style scoped></style>
