<template>
  <div class="alarm-query-list">
    <el-card shadow="never">
      <my-form
        ref="myFormRef"
        :inline="true"
        :formItems="searchFormConfig"
        v-model="searchParams"
      >
        <template #footer>
          <el-button type="primary" @click="getTableData">查询</el-button>
          <el-button @click="clearSearch">重置</el-button>
        </template>
      </my-form>
    </el-card>
    <el-card class="content" shadow="never">
      <el-button class="table-add ml" type="primary" @click="tableExport">
        导出
      </el-button>
      <my-table ref="myTableRef" :data="tableData" :columns="columnsConfig">
        <template #action="{ row }">
          <template v-if="canHandleAlarm">
            <el-button
              :type="row.confirm === 'yes' ? 'default' : 'primary'"
              link
              :disabled="row.confirm === 'yes'"
              @click="openAlarmDialog('confirm', row)"
            >
              处理
            </el-button>
            <el-button
              :type="row.confirm === 'no' ? 'default' : 'primary'"
              link
              :disabled="row.confirm === 'no'"
              @click="openAlarmDialog('recover', row)"
            >
              恢复
            </el-button>
            <el-button
              :type="row.confirm === 'false' ? 'default' : 'primary'"
              link
              :disabled="row.confirm === 'false'"
              @click="openAlarmDialog('false', row)"
            >
              误报
            </el-button>
          </template>
        </template>
      </my-table>
      <el-pagination
        background
        layout="prev, pager, next"
        :page-size="pageData.pageSize"
        :total="pageData.pageTotal"
        @current-change="pageChange"
      />
    </el-card>
    <handle-alarm
      ref="handleAlarmRef"
      :data="currentAlarmData"
      :confirm-type="currentConfirmType"
      @success="getTableData"
    />
  </div>
</template>

<script lang="ts" setup>
import { reactive, ref } from 'vue'
import { list, download } from '@/api/main/alarm-query/alarm-query'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { columnsConfig } from '../config/columns.config'
import { searchFormConfig } from '../config/form.config'
import { useExport } from '@/hooks/use-export'
import { jobTypesRequest } from '@/api/main/device-manage/config-rules'
import HandleAlarm from './handle-alarm/handle-alarm.vue'
import localCache from '@/utils/cache'

const userInfo = localCache.getCache('userInfo') ?? {}
const canHandleAlarm = userInfo?.rightId?.includes('900')

// 获取搜索-报警主机列表-报警类型列表
const getDeviceList = async () => {
  const { deviceInfoList } = await deviceListRequest({
    page: 1
  })
  searchFormConfig[3].options = deviceInfoList
  searchFormConfig[3].optionLabel = 'deviceName'
  searchFormConfig[3].optionValue = 'deviceName'
  const { list } = await jobTypesRequest()
  searchFormConfig[2].options = list.map((i: string) => ({
    label: i,
    value: i
  }))
}
getDeviceList()

// 定义分页
const pageData = reactive({
  page: 1,
  pageSize: 7,
  pageTotal: 0
})
const pageChange = (page: number) => {
  pageData.page = page
  getTableData()
}

// 获取数据
const tableData = ref()
const searchParams = ref()
const getTableData = async () => {
  const params = {
    page: pageData.page,
    pageSize: pageData.pageSize,
    ...searchParams.value
  }
  const { taskDataList, total } = await list(params)
  tableData.value = taskDataList
  pageData.pageTotal = total
}
getTableData()

const clearSearch = () => {
  searchParams.value = {}
}

const tableExport = () => {
  const params = {
    page: pageData.page,
    pageSize: pageData.pageSize,
    ...searchParams.value
  }
  const { exportExcel } = useExport()
  exportExcel(download, params, '报警历史')
}

const handleAlarmRef = ref()
const currentConfirmType = ref('confirm')
const currentAlarmData = ref({})

const openAlarmDialog = (type: string, row: any) => {
  currentConfirmType.value = type
  currentAlarmData.value = row
  handleAlarmRef.value.visible = true
}
</script>

<style lang="less" scoped>
.alarm-query-list {
  .content {
    margin-top: 10px;
  }
  .ml {
    margin-left: 10px;
  }
}
</style>
