<template>
  <el-table
    ref="tableRef"
    class="my-table"
    :data="data"
    :key="showSelectColumn"
    :row-key="rowKey ? rowKey : `${pageName}Id`"
    :max-height="maxHeight"
    stripe
    :default-expand-all="defaultExpandAll"
  >
    <el-table-column
      v-if="showSelectColumn"
      type="selection"
      align="center"
      :selectable="selectable"
    ></el-table-column>
    <el-table-column
      v-if="showIndexColumn"
      type="index"
      label="序号"
      align="center"
    ></el-table-column>
    <template v-for="column in columns" :key="column.prop">
      <el-table-column v-bind="column">
        <template #default="scope">
          <render
            v-if="column.render"
            :render="column.render"
            :row="scope.row"
            :index="scope.$index"
          ></render>
          <slot
            v-else
            :name="column.slotName"
            :row="scope.row"
            :index="scope.$index"
          >
            {{ scope.row[column.prop] }}
          </slot>
        </template>
      </el-table-column>
    </template>
  </el-table>
</template>

<script lang="ts">
import { defineComponent, ref } from 'vue'
import render from './cpns/render.vue'

export default defineComponent({
  name: 'MyTable',
  components: { render },
  props: {
    data: {
      type: Array,
      required: true
    },
    columns: {
      type: Array,
      required: true
    },
    showIndexColumn: {
      type: Boolean,
      default: false
    },
    showSelectColumn: {
      type: Boolean,
      default: false
    },
    pageName: {
      type: String
    },
    rowKey: {
      type: String
    },
    maxHeight: {
      type: Number
    },
    defaultExpandAll: {
      type: Boolean,
      default: false
    },
    selectable: {
      type: Function
    }
  },
  setup() {
    const tableRef = ref()
    return {
      tableRef
    }
  }
})
</script>

<style scoped lang="less"></style>
