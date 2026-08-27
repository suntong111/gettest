<style lang="less" scoped>
.modal-footer {
  display: flex;
  justify-content: space-between;
}
</style>

<template>
  <div id="commonChartData">
    <el-button type="primary" @click="openEdit">点击编辑</el-button>
    <el-dialog
      v-model="listModal"
      title="编辑数据"
      @close="closeListModal"
      width="800"
    >
      <el-table border :data="value">
        <el-table-column
          v-for="(column, colIndex) in columns"
          :key="colIndex"
          :prop="column.key"
          :label="column.title"
          :width="column.width"
        >
          <template v-if="column.slot === 'value'" #default="{ row, $index }">
            <el-tag
              closable
              :disable-transitions="false"
              v-for="(item1, index1) in row.value"
              :key="index1"
              @close="delDataSubmit($index, index1)"
            >
              {{ item1[0] + ',' + item1[1] }}
            </el-tag>
            <el-button
              :icon="Plus"
              type="dashed"
              size="small"
              @click="addData($index)"
              >添加</el-button
            >
          </template>
          <template v-if="column.slot === 'action'" #default="{ $index }">
            <el-popconfirm
              title="您确定删除这条信息？"
              @confirm="delTypeSubmit($index)"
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
          <el-button type="primary" @click="addType">新增数据类型</el-button>
          <el-button type="primary" @click="closeListModal">确定</el-button>
        </div>
      </template>
    </el-dialog>
    <el-dialog
      v-model="addDataModal"
      :title="'新增' + addDataTitle"
      @close="addDataModal = false"
    >
      <el-form ref="addDataForm" :label-width="80">
        <el-form-item label="X轴值">
          <el-input v-model="newXAxis"></el-input>
        </el-form-item>
        <el-form-item label="Y轴值">
          <el-input-number v-model="newYAxis"></el-input-number>
        </el-form-item>
      </el-form>
      <template #footer>
        <div>
          <el-button @click="addDataModal = false">取消</el-button>
          <el-button type="primary" @click="addDataSubmit">确定</el-button>
        </div>
      </template>
    </el-dialog>
    <el-dialog
      v-model="addTypeModal"
      title="新增"
      @close="addTypeModal = false"
    >
      <el-form ref="addTypeForm" :label-width="80">
        <el-form-item label="类型名称">
          <el-input v-model="newType"></el-input>
        </el-form-item>
      </el-form>
      <template #footer>
        <div>
          <el-button @click="addTypeModal = false">取消</el-button>
          <el-button type="primary" @click="addTypeSubmit">确定</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
export default {
  components: {
    Plus
  },
  data() {
    return {
      listModal: false,
      addXAxisModal: false,
      addDataModal: false,
      newXAxis: '',
      newYAxis: 0,
      addDataTitle: '',
      addTypeModal: false,
      newType: '',
      currentIndex: null,
      columns: [
        {
          title: '数据类型',
          key: 'name',
          width: 100
        },
        {
          title: '值',
          slot: 'value'
        },
        {
          title: '操作',
          slot: 'action',
          width: 80
        }
      ]
    }
  },
  model: {
    prop: 'value',
    event: 'event'
  },
  props: {
    value: {
      type: Array
    }
  },
  methods: {
    openEdit() {
      this.listModal = true
    },
    closeListModal() {
      this.listModal = false
    },
    addData(index) {
      this.currentIndex = index
      this.addDataTitle = this.value[index].name
      this.addDataModal = true
    },
    addDataSubmit() {
      this.value[this.currentIndex].value.push([this.newXAxis, this.newYAxis])
      this.$refs.addDataForm.resetFields()
    },
    delDataSubmit(index, index1) {
      this.value[index].value.splice(index1, 1)
    },
    delTypeSubmit(index) {
      this.value.splice(index, 1)
    },
    addType() {
      if (this.value.length > 2) {
        ElMessage.warning('数量已达限制')
        return
      }
      this.addTypeModal = true
    },
    addTypeSubmit() {
      this.value.push({
        name: this.newType,
        value: []
      })
      this.$refs.addTypeForm.resetFields()
    }
  }
}
</script>
