<template>
  <my-upload-one
    class="table-add"
    accept=".xlsx"
    :action="action"
    name="uploadfile"
    @on-success="
      () => {
        uploadSuccess()
      }
    "
  >
    <el-button type="primary">上传</el-button>
  </my-upload-one>
  <my-table
    ref="myTableRef"
    :data="tableData"
    :columns="positionAnalysisColumnsConfig"
  />
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { list } from '@/api/main/system-set/position-analysis'
import { positionAnalysisColumnsConfig } from '../config/columns.config'
import { ElMessage } from 'element-plus'
import { BASE_URL } from '@/api/request/config'
import MyUploadOne from '@/components/my-upload-one'

//获取数据
const tableData = ref()
const getTableData = async () => {
  const { infoList } = await list()
  tableData.value = infoList
}
getTableData()

const action = BASE_URL + '/mims/position/uploadPositionAnalysis'

const uploadSuccess = () => {
  ElMessage.success('上传成功')
  getTableData()
}
</script>
