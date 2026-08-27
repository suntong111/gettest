<template>
  <crud
    title="区域管理"
    :columns="columnsConfig"
    :addFormConfig="addFormConfig"
    :apis="apis"
    :pageName="pageName"
    :show-page="false"
    :handleResponse="handleResponse"
    :default-page-size="1000"
    :default-expand-all="true"
  >
    <template #assembly="{ row }">
      <el-button link type="primary" @click="toEdit(row)">组态</el-button>
    </template>
    <template #draw>
      <el-button link type="primary">区域绘制</el-button>
    </template>
  </crud>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import crud from '@/components/crud/src/crud.vue'
import { list, add, edit, remove } from '@/api/main/area-manage/area-manage'
import { listToTreeSelect } from '@/utils/map-menus'
import { addFormConfig } from './config/form.config'
import { columnsConfig } from './config/columns.config'

const apis = {
  list,
  add,
  edit,
  remove
}

const pageName = 'place'

const router = useRouter()

const treeData = ref()
const handleResponse = (result: any) => {
  treeData.value = listToTreeSelect(result.placeList, 'placeId', 'name', 'pid')
  return {
    placeList: treeData.value,
    total: result.total
  }
}
addFormConfig[1].data = treeData

const toEdit = (row: any) => {
  router.push({ path: '/edit', query: { id: row.placeId } })
}
</script>

<style scoped></style>
