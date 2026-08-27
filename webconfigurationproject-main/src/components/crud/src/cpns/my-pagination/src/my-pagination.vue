<template>
  <div class="my-pagination">
    <el-pagination
      :currentPage="modelValue.page"
      :page-size="modelValue.pageSize"
      :page-sizes="pageSizes"
      background
      layout="total, prev, pager, next, sizes"
      :total="pageTotal"
      @size-change="handleSizeChange"
      @current-change="handleCurrentChange"
    />
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'

export default defineComponent({
  name: 'MyPagination',
  emits: ['update:model-value', 'page-change'],
  props: {
    modelValue: {
      type: Object,
      required: true
    },
    pageTotal: {
      type: Number,
      required: true
    }
  },
  setup(props, { emit }) {
    const pageSizes = [5, 10, 20, 30, 40, 50, 100]
    const handleSizeChange = (val: number) => {
      emit('update:model-value', {
        page: props.modelValue.page,
        pageSize: val
      })
      emit('page-change')
    }
    const handleCurrentChange = (val: number) => {
      emit('update:model-value', {
        page: val,
        pageSize: props.modelValue.pageSize
      })
      emit('page-change')
    }
    return {
      handleSizeChange,
      handleCurrentChange,
      pageSizes
    }
  }
})
</script>

<style scoped lang="less">
.my-pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
