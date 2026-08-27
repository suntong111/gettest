<template>
  <div id="staticData">
    <el-button type="primary" @click="openEdit">点击编辑</el-button>
    <el-dialog v-model="listModal" title="编辑数据" @close="closeListModal">
      <el-table :data="value">
        <el-table-column
          v-for="(column, colIndex) in tableColumns"
          :key="colIndex"
          :prop="column.key"
          :label="column.title"
        >
          <template v-if="column.slot === 'action'" #default="{ $index }">
            <el-popconfirm
              title="您确定删除这条信息？"
              @confirm="delData($index)"
            >
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <div class="modal-footer">
          <el-button type="primary" @click="add">新增</el-button>
          <el-button type="primary" @click="closeListModal">确定</el-button>
        </div>
      </template>
    </el-dialog>
    <el-dialog v-model="addModal" title="新增数据">
      <el-form :label-width="80">
        <el-form-item
          v-for="(v, key) in addData"
          :key="key"
          :label="findColumn(key).title"
        >
          <el-input
            v-if="findColumn(key).formType === 'input'"
            :disabled="findColumn(key).disabled"
            v-model="addData[key]"
            placeholder="请输入"
          >
          </el-input>
          <el-input-number
            v-if="findColumn(key).formType === 'inputNumber'"
            :disabled="findColumn(key).disabled"
            v-model="addData[key]"
            placeholder="请输入"
            :min="1"
          >
          </el-input-number>
          <el-select
            v-if="findColumn(key).formType === 'select'"
            :disabled="findColumn(key).disabled"
            v-model="addData[key]"
          >
            <el-option
              v-for="i in findColumn(key).valueMap"
              :key="i.value"
              :label="i.desc"
              :value="i.value"
            ></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <div>
          <el-button type="primary" @click="addSubmit">确定</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import staticDataConfig from '@/views/edit/config/staticData'
import { deepClone } from '@/utils'
import { ElMessage } from 'element-plus'
export default {
  data() {
    return {
      listModal: false,
      staticDataConfig,
      addModal: false,
      addData: {}
    }
  },
  model: {
    prop: 'value',
    event: 'event'
  },
  props: {
    value: {
      type: Array
    },
    componentName: {
      type: String
    }
  },
  computed: {
    columns() {
      return this.staticDataConfig[this.componentName].columns
    },
    tableColumns() {
      const result = []
      this.columns.forEach((item) => {
        if (item.tableHide !== true) {
          result.push(item)
        }
      })
      return result
    }
  },
  methods: {
    openEdit() {
      this.listModal = true
    },
    delData(index) {
      this.value.splice(index, 1)
    },
    add() {
      //构建rowDefault
      this.columns.forEach((item) => {
        if (item.hasOwnProperty('key')) {
          this.addData[item.key] = null
        }
      })
      this.addModal = true
    },
    addSubmit() {
      for (let key in this.addData) {
        const value = this.addData[key]
        if (value === '' || value === null) {
          ElMessage.warning('表单内容不可以为空')
          return
        }
      }
      const addData = deepClone(this.addData)
      this.value.push(addData)
      this.addModal = false
      //重置rowDefault
      this.addData = {}
    },
    findColumn(key) {
      return this.columns.find((item) => item.key === key)
    },
    closeListModal() {
      this.listModal = false
    }
  }
}
</script>

<style lang="less" scoped>
.modal-table-delete {
  color: #ed4014;
}
.modal-footer {
  display: flex;
  justify-content: space-between;
}
</style>
