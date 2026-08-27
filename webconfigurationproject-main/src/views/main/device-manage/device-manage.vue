<template>
  <div class="device-manage">
    <el-card shadow="never">
      <el-button class="table-add" type="primary" @click="edit()"
        >新增</el-button
      >
      <my-table ref="myTableRef" :data="tableData" :columns="columnsConfig">
        <template #handler="{ row }">
          <el-button link type="primary" @click="edit(row)">编辑</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
          <el-dropdown class="dropdown">
            <el-button link type="primary">
              更多
              <el-icon>
                <arrow-down />
              </el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="configRules(row)">
                  配置规则
                </el-dropdown-item>
                <el-dropdown-item @click="deleteRules(row)">
                  删除规则
                </el-dropdown-item>
                <el-dropdown-item @click="openSetBattery(row)">
                  配置电池
                </el-dropdown-item>
                <el-dropdown-item @click="openBatteryDetail(row)">
                  电池状态
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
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
    <!--编辑-->
    <my-edit
      ref="myEditRef"
      :formItems="editFormConfig"
      v-model="editData"
      @submit="submit"
    />
    <!--配置规则-->
    <my-edit
      ref="configRulesRef"
      :formItems="editRulesFormConfig"
      :model-value="configRulesData"
      @submit="configRulesSubmit"
    />
    <!--电池状态-->
    <battery-detail
      ref="batteryDetailRef"
      :data="batteryDetailData"
    ></battery-detail>
    <!--配置电池-->
    <set-battery ref="setBatteryRef" :data="setBatteryData"></set-battery>
  </div>
</template>

<script lang="ts" setup>
import { reactive, ref } from 'vue'
import { columnsConfig } from './config/columns.config'
import { formConfig, rulesFormConfig } from './config/form.config'
import MyEdit from '@/components/my-edit/my-edit.vue'
import {
  list as deviceListRequest,
  edit as editRequest,
  add as addRequest,
  remove as removeRequest,
  vmsListRequest
} from '@/api/main/device-manage/device-manage'
import {
  list as rulesListRequest,
  edit as rulesEditRequest,
  add as rulesAddRequest,
  remove as rulesRemoveRequest
} from '@/api/main/device-manage/config-rules'
import { IDevice } from '@/api/main/device-manage/type'
import { ElMessageBox, ElMessage } from 'element-plus'
import {
  jobTypesRequest,
  imgRequest
} from '@/api/main/device-manage/config-rules'
import { BASE_URL } from '@/api/request/config'
import { deepClone } from '@/utils'
import { useStore } from '@/store'
import BatteryDetail from './cpns/battery-detail/battery-detail.vue'
import SetBattery from './cpns/set-battery/set-battery.vue'

//初始化数据
const store = useStore()
store.getAreaList()

//定义分页
const pageData = reactive({
  page: 1,
  pageSize: 10,
  pageTotal: 0
})

const pageChange = (page: number) => {
  pageData.page = page
  getTableData()
}

//获取数据
const tableData = ref()
const getTableData = async () => {
  const params = {
    page: pageData.page,
    pageSize: pageData.pageSize
  }
  const { deviceInfoList, total } = await deviceListRequest(params)
  tableData.value = deviceInfoList
  pageData.pageTotal = total
}
getTableData()

//处理新增和编辑
const myEditRef = ref()

const editData = ref()
const defaultData: any = {}
formConfig.forEach((i) => {
  defaultData[i.field] = null
})
defaultData.port = 80

const editFormConfig = ref<any>([])

const analysisTypeChange = (analysisType: number) => {
  if (analysisType === 2) {
    //后端视频分析
    editFormConfig.value[9].disabled = false
  } else {
    //其他分析
    editFormConfig.value[9].disabled = true
    editData.value.channelNum = 0
  }
  //更新vms地址列表
  const params = {
    analysisType
  }
  vmsListRequest(params).then(({ vmsUrlList }) => {
    editFormConfig.value[10].options = vmsUrlList.map((i: string) => ({
      label: i,
      value: i
    }))
  })
}

const edit = (row: any) => {
  if (!row) {
    row = deepClone(defaultData)
  }
  editData.value = row
  editFormConfig.value = deepClone(formConfig)
  if (row.uuid) {
    //修改操作下，账号和协议类型不可修改
    editFormConfig.value[3].disabled = true
    editFormConfig.value[7].disabled = true
    editFormConfig.value[8].disabled = true
    analysisTypeChange(row.analysisType)
  }
  editFormConfig.value[8].change = analysisTypeChange
  myEditRef.value.visible = true
}

//处理删除
const remove = (row: IDevice) => {
  if (row.jobUuId) {
    ElMessage.warning('该设备已配置规则，不可进行删除操作')
    return
  }
  ElMessageBox.confirm('确定删除这条数据?', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(() => {
      const params = {
        id: row.uuid
      }
      removeRequest(params).then(() => {
        ElMessage.success('删除成功')
        getTableData()
      })
    })
    .catch(() => {
      //
    })
}

//提交
const submit = (data: any) => {
  if ('uuid' in data) {
    //修改
    if (data.jobUuId) {
      ElMessage.warning('该设备已配置规则，不可进行修改操作')
      return
    }
    editRequest(data).then(() => {
      ElMessage.success('修改成功')
      myEditRef.value.visible = false
      getTableData()
    })
  } else {
    //新增
    addRequest(data).then(() => {
      ElMessage.success('新增成功')
      myEditRef.value.visible = false
      getTableData()
    })
  }
}

//配置规则
const configRulesRef = ref()
const configRulesData = ref<any>({})

const editRulesFormConfig = ref<any>([])

const configRules = async (row: IDevice) => {
  editRulesFormConfig.value = deepClone(rulesFormConfig)
  //获取任务类型
  jobTypesRequest().then(({ list }) => {
    const options = list.map((i: string) => ({ label: i, value: i }))
    editRulesFormConfig.value[1].options = options
  })
  //获取设备抓拍图
  imgRequest({
    uuid: row.uuid
  }).then(({ url }) => {
    editRulesFormConfig.value[4].src = BASE_URL + url
  })

  if (row.jobUuId) {
    //修改
    const params = { id: row.jobUuId }
    const { jobInfoList } = await rulesListRequest(params)
    const val = jobInfoList[0]
    configRulesData.value = {
      ...val,
      areaCoordinate: val.areaCoordinate
        ? JSON.parse(val.areaCoordinate).region
        : [],
      execWeek: val.execWeek.split(','),
      deviceUuid: row.uuid
    }
    editRulesFormConfig.value[1].disabled = true
  } else {
    //新增
    const defaultData: any = {}
    editRulesFormConfig.value.forEach(
      (i: any) => (defaultData[i.field] = undefined)
    )
    configRulesData.value = {
      ...defaultData,
      deviceUuid: row.uuid,
      sensitivity: 5,
      execWeek: ['2', '3', '4', '5', '6', '7', '1'],
      execTime: ['00:00:00~23:59:59']
    }
    editRulesFormConfig.value[1].disabled = false
  }
  configRulesRef.value.visible = true
}

const configRulesSubmit = (data: any) => {
  const params = {
    ...data,
    areaCoordinate: JSON.stringify({
      region: data.areaCoordinate
    }),
    execWeek: data.execWeek.join(',')
  }
  if ('uuid' in params) {
    //修改
    rulesEditRequest(params).then(() => {
      ElMessage.success('修改成功')
      getTableData()
      configRulesRef.value.visible = false
    })
  } else {
    //新增
    rulesAddRequest(params).then(() => {
      ElMessage.success('新增成功')
      getTableData()
      configRulesRef.value.visible = false
    })
  }
}

const deleteRules = (row: any) => {
  if (row.jobUuId === '') {
    ElMessage.warning('未配置规则')
    return
  }
  ElMessageBox.confirm('确定删除规则？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(() => {
      const params = {
        id: row.jobUuId
      }
      rulesRemoveRequest(params).then(() => {
        ElMessage.success('删除成功')
        getTableData()
      })
    })
    .catch(() => {
      //
    })
}

//电池状态
const batteryDetailRef = ref()
const batteryDetailData = ref({})
const openBatteryDetail = (row: any) => {
  batteryDetailData.value = row
  batteryDetailRef.value.visible = true
}

//配置电池
const setBatteryRef = ref()
const setBatteryData = ref({})
const openSetBattery = (row: any) => {
  setBatteryData.value = row
  setBatteryRef.value.visible = true
}
</script>
<style lang="less" scoped>
.device-manage {
  .dropdown {
    margin-top: 3px;
    margin-left: 6px;
  }
}
</style>
