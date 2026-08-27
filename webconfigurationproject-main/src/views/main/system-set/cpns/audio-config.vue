<template>
  <my-upload-one
    class="table-add"
    accept=".pcm"
    :action="action"
    name="uploadfile"
    @on-success="uploadSuccess"
  >
    <el-button type="primary">上传</el-button>
  </my-upload-one>
  <my-table
    ref="myTableRef"
    :data="tableData"
    :columns="audioConigColumnsConfig"
  >
    <template #action="{ row }">
      <el-button link type="danger" @click="handleRemove(row)">删除</el-button>
    </template>
  </my-table>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { list, remove } from '@/api/main/system-set/audio-config'
import { audioConigColumnsConfig } from '../config/columns.config'
import { ElMessage, ElMessageBox } from 'element-plus'
import { BASE_URL } from '@/api/request/config'
import MyUploadOne from '@/components/my-upload-one'

//获取数据
const tableData = ref()
const getTableData = async () => {
  const { voiceFileList } = await list()
  tableData.value = voiceFileList ?? []
}
getTableData()

const action = BASE_URL + '/vdm/voicefile'

const uploadSuccess = () => {
  ElMessage.success('上传成功')
  getTableData()
}

//处理删除
const handleRemove = (row: any) => {
  ElMessageBox.confirm('确定删除这条数据?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(() => {
      const params = {
        id: row.fileName
      }
      remove(params).then(() => {
        ElMessage.success('删除成功')
        getTableData()
      })
    })
    .catch(() => {
      //
    })
}
</script>
