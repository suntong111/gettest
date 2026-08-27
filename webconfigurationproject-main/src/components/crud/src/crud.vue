<template>
  <div class="crud">
    <el-card
      class="card-search"
      shadow="never"
      v-if="searchFormConfig.length !== 0"
    >
      <page-search
        :formItems="searchFormConfig"
        @confirm="searchConfirm"
        v-model="searchData"
      ></page-search>
    </el-card>
    <div class="crud-insert">
      <slot name="insert"></slot>
    </div>
    <el-card class="card-content" shadow="never">
      <!-- 头部 -->
      <page-header>
        <template #title>
          {{ title }}
        </template>
        <template #extra>
          <template v-if="showSelectColumn">
            <el-button type="primary" @click="selectConfirmClick"
              >确定</el-button
            >
            <el-button @click="selectCancelClick">取消</el-button>
          </template>
          <template v-if="!showSelectColumn">
            <!--基础功能-->
            <el-button v-if="showAdd" type="primary" plain @click="add">
              新增
            </el-button>
            <my-upload-one
              class="crud-upload-file"
              :action="importAction"
              name="uploadfile"
              accept=".xlsx"
              @on-success="importSuccess"
              @on-error="importError"
              v-if="showImport"
            >
              <el-button>批量导入</el-button>
            </my-upload-one>
            <template v-if="showSelect && !showSelectColumn">
              <div class="select-wrap" @click="selectBtnClick">
                <slot name="headerSelect">
                  <el-button> 批量操作 </el-button>
                </slot>
              </div>
            </template>
            <el-button v-if="showExport" @click="handleExport">
              导出表格
            </el-button>
            <!--扩展功能-->
            <slot name="headerExtra"></slot>
          </template>
        </template>
      </page-header>
      <!--一般用于放数据统计内容-->
      <div class="crud-append">
        <slot name="append" :data="{ tableList, pageTotal }"></slot>
      </div>
      <!--表格-->
      <page-content
        ref="pageContentRef"
        :data="tableList"
        :columns="columns"
        :page-total="pageTotal"
        v-model:page="pageParams"
        :pageName="pageName"
        :rowKey="rowKey"
        :show-page="showPage"
        :show-select-column="showSelectColumn"
        :default-expand-all="defaultExpandAll"
        :selectable="selectable"
        @page-change="getTableList"
        @edit-click="edit"
        @delete-click="remove"
      >
        <!--表格插槽-->
        <template v-for="item in tableSlots" :key="item" #[item]="scope">
          <slot :name="item" :row="scope.row" :index="scope.index"></slot>
        </template>
      </page-content>
    </el-card>

    <page-edit
      v-if="formItems.length !== 0"
      :title="dialogTitle"
      v-model:visible="visible"
      v-model="editData"
      :formItems="formItems"
      @confirm="submit"
    ></page-edit>
  </div>
</template>

<script lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'
import { computed, defineComponent, ref } from 'vue'
import { formConfigToData } from './utils/form-data'
import { useTime } from '../hooks/use-time'
import { useExport } from '../hooks/use-export'
import { usePageSearch } from '../hooks/use-page-search'
import { useSelect } from '../hooks/use-select'
import PageHeader from './cpns/page-header'
import PageSearch from './cpns/page-search'
import MyUploadOne from './cpns/my-upload-one'
import PageContent from './cpns/page-content'
import PageEdit from './cpns/page-edit'

export default defineComponent({
  name: 'crud',
  components: { PageHeader, PageSearch, MyUploadOne, PageContent, PageEdit },
  emits: [
    'add-success',
    'update-success',
    'delete-success',
    'select-confirm',
    'import-success',
    'search-confirm'
  ],
  props: {
    pageName: {
      type: String,
      require: true
    },
    rowKey: {
      type: String
    },
    title: {
      type: String,
      default: '列表'
    },
    columns: {
      type: Array as any,
      required: true
    },
    searchFormConfig: {
      type: Array,
      default: () => {
        return []
      }
    },
    showPage: {
      type: Boolean,
      default: true
    },
    defaultPageSize: {
      type: Number,
      default: 10
    },
    showAdd: {
      type: Boolean,
      default: true
    },
    showImport: {
      type: Boolean,
      default: false
    },
    importAction: {
      type: String,
      default: ''
    },
    showSelect: {
      type: Boolean,
      default: false
    },
    showExport: {
      type: Boolean,
      default: false
    },
    addFormConfig: {
      type: Array,
      default: () => {
        return []
      }
    },
    editFormConfig: {
      type: Array,
      default: () => {
        return []
      }
    },
    apis: {
      type: Object,
      require: true
    },
    handleResponse: {
      type: Function
    },
    beforeEdit: {
      type: Function
    },
    beforeAdd: {
      type: Function
    },
    beforeRemoveSubmit: {
      type: Function
    },
    beforeEditSubmit: {
      type: Function
    },
    beforeAddSubmit: {
      type: Function
    },
    removeTitle: {
      type: String,
      default: '删除'
    },
    removeMessage: {
      type: String,
      default: '确定要删除这条信息吗？'
    },
    defaultSearchValue: {
      type: Object,
      default: () => {
        return {}
      }
    },
    defaultExpandAll: {
      type: Boolean
    },
    selectable: {
      type: Function
    }
  },
  setup(props, { emit }) {
    const visible = ref(false)

    //分页参数处理
    const pageParams = ref({
      page: 1,
      pageSize: props.defaultPageSize
    })
    const pageTotal = ref(0)

    //搜索处理
    const searchData = ref({
      ...formConfigToData(props.searchFormConfig),
      ...props.defaultSearchValue
    })
    const { getSearchParams } = usePageSearch()
    const searchParams = ref({})
    const searchConfirm = () => {
      searchParams.value = getSearchParams(searchData.value)
      pageParams.value.page = 1
      emit('search-confirm', searchParams.value)
      getTableList()
    }

    //表格数据处理
    const tableList = ref([])
    const getTableList = async () => {
      const params = {
        ...pageParams.value,
        ...searchParams.value
      }
      let result = await props.apis?.list(params)
      if (props.handleResponse) {
        const handleResponse = props.handleResponse
        result = handleResponse(result)
      }
      tableList.value = result[`${props.pageName}List`]
      pageTotal.value = result.total
    }
    searchParams.value = getSearchParams(searchData.value)
    getTableList()

    //编辑表单、新增表单数据处理
    const editData = ref({})
    const formItems = ref<any[]>([])

    //编辑的类型，0:新增，1:修改
    const type = ref(0)
    const dialogTitle = computed(() => {
      return type.value === 0 ? '新增' : '编辑'
    })
    const add = () => {
      const rowData = formConfigToData(props.addFormConfig)
      if (props.beforeAdd) {
        editData.value = props.beforeAdd(rowData)
      } else {
        editData.value = rowData
      }
      formItems.value = props.addFormConfig
      visible.value = true
      type.value = 0
    }
    const edit = async (row: any) => {
      if (props.beforeEdit) {
        editData.value = await props.beforeEdit(row)
      } else {
        editData.value = row
      }
      formItems.value =
        props.editFormConfig.length === 0
          ? props.addFormConfig
          : props.editFormConfig
      visible.value = true
      type.value = 1
    }

    //数据新增、修改
    const submit = (formRef: any) => {
      formRef.validate(async (valid: any) => {
        if (valid) {
          let api = null
          if (type.value === 0) {
            //新增
            let addParams = { ...editData.value }
            if (props.beforeAddSubmit) {
              addParams = await props.beforeAddSubmit(editData.value)
              if (addParams === false) {
                return
              }
            }
            api = props.apis?.add
            api(addParams).then(() => {
              ElMessage.success('新增成功')
              visible.value = false
              getTableList()
              emit('add-success', addParams)
            })
          }
          if (type.value === 1) {
            //修改
            let editParams = { ...editData.value }
            if (props.beforeEditSubmit) {
              editParams = await props.beforeEditSubmit(editData.value)
              if (editParams === false) {
                return
              }
            }
            api = props.apis?.edit
            api(editParams).then(() => {
              ElMessage.success('修改成功')
              visible.value = false
              getTableList()
              emit('update-success', editParams)
            })
          }
        }
      })
    }
    //数据删除
    const remove = (row: any) => {
      ElMessageBox.confirm(props.removeMessage, props.removeTitle, {
        confirmButtonText: '确认',
        cancelButtonText: '取消',
        type: 'warning'
      })
        .then(() => {
          let params
          if (props.beforeRemoveSubmit) {
            params = props.beforeRemoveSubmit(row)
          } else {
            params = { id: row[`${props.pageName}Id`] }
          }
          const api = props.apis?.remove
          api(params).then(() => {
            ElMessage.success('删除成功')
            visible.value = false
            getTableList()
            emit('delete-success', row)
          })
        })
        .catch(() => {
          //
        })
    }

    const pageContentRef = ref()
    //多选处理
    const {
      showSelectColumn,
      selectBtnClick,
      selectConfirmClick,
      selectCancelClick
    } = useSelect(emit, pageContentRef)

    //导出处理
    const handleExport = () => {
      const { getCurrentTime } = useTime()
      const { exportExcel } = useExport()
      exportExcel(props.apis?.exportExcel, searchParams.value, getCurrentTime())
    }

    //批量导入
    const importSuccess = () => {
      ElMessage.success('导入成功')
      getTableList()
      emit('import-success')
    }
    const importError = (res: any) => {
      const error = String(res)
      const pattern = /row:(\d+)/
      const match = error.match(pattern)
      if (match) {
        const num = match[1]
        ElMessage.warning({
          message: '文件第' + num + '行数据存在错误，请修改并单独导入',
          duration: 0,
          showClose: true
        })
      } else {
        ElMessage.error('导入失败')
      }
    }

    //动态slot
    const tableSlots = ref<string[]>([])
    props.columns.forEach((item: any) => {
      if (item.slotName) {
        tableSlots.value.push(item.slotName)
        if (item.slotConfig) {
          const fun = (arr: any) => {
            arr.forEach((i: any) => {
              if (Array.isArray(i)) {
                fun(i)
              } else {
                tableSlots.value.push(i.slotName)
              }
            })
          }
          fun(item.slotConfig)
        }
      }
    })

    return {
      visible,
      pageParams,
      tableList,
      pageTotal,
      getTableList,
      formItems,
      add,
      edit,
      remove,
      editData,
      dialogTitle,
      submit,
      handleExport,
      tableSlots,
      searchData,
      selectBtnClick,
      selectConfirmClick,
      showSelectColumn,
      selectCancelClick,
      pageContentRef,
      importSuccess,
      importError,
      searchParams,
      searchConfirm
    }
  }
})
</script>

<style lang="less" scoped>
.crud {
  button + .crud-upload-file {
    margin-left: 12px;
  }
  button + .select-wrap {
    margin-left: 12px;
  }
  .select-wrap {
    display: inline-block;
  }
  button + .select-wrap {
    margin-left: 12px;
  }
  .crud-upload-file + .select-wrap {
    margin-left: 12px;
  }

  .card-search {
    margin-bottom: var(--page-margin);
  }
  .crud-insert,
  .crud-append {
    margin-bottom: var(--page-margin);
    &:empty {
      margin-bottom: 0;
    }
  }
}
</style>
<style>
.crud-upload-file + button {
  margin-left: 12px;
}
.select-wrap + button {
  margin-left: 12px;
}
</style>
