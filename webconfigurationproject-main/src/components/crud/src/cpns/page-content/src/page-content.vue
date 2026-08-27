<template>
  <div class="page-content">
    <my-table
      ref="myTableRef"
      :data="data"
      :columns="columns"
      :showSelectColumn="showSelectColumn"
      :pageName="pageName"
      :rowKey="rowKey"
      :default-expand-all="defaultExpandAll"
      :selectable="selectable"
    >
      <template
        v-for="(item, index) in columnsSlot"
        :key="index"
        #[item.slotName]="slotProps"
      >
        <template v-if="item.slotName === 'handler'">
          <div class="handler">
            <slot
              :name="item.slotName"
              :row="slotProps.row"
              :index="slotProps.index"
            >
              <template
                v-for="(item1, index1) in item.slotConfig"
                :key="index1"
              >
                <template v-if="!Array.isArray(item1)">
                  <div
                    class="handler-btn-wrap"
                    v-if="item1.type === 'edit'"
                    @click="editClick(slotProps.row)"
                  >
                    <slot
                      :name="item1.slotName"
                      :row="slotProps.row"
                      :index="slotProps.index"
                    >
                      <el-button link type="primary"> 编辑 </el-button>
                    </slot>
                  </div>
                  <div
                    class="handler-btn-wrap"
                    v-else-if="item1.type === 'delete'"
                    @click="deleteClick(slotProps.row)"
                  >
                    <slot
                      :name="item1.slotName"
                      :row="slotProps.row"
                      :index="slotProps.index"
                    >
                      <el-button link type="primary"> 删除 </el-button>
                    </slot>
                  </div>
                  <slot
                    v-else
                    :name="item1.slotName"
                    :row="slotProps.row"
                    :index="slotProps.index"
                  ></slot>
                </template>
                <el-dropdown v-else class="handler-dropdown">
                  <el-button link type="primary">
                    更多
                    <el-icon>
                      <arrow-down />
                    </el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu class="page-content-dropdown-menu">
                      <template v-for="(item2, index2) in item1" :key="index2">
                        <el-dropdown-item
                          v-if="item2.type === 'edit'"
                          @click="editClick(slotProps.row)"
                        >
                          <slot
                            :name="item2.slotName"
                            :row="slotProps.row"
                            :index="slotProps.index"
                          >
                            <el-button link type="primary"> 编辑 </el-button>
                          </slot>
                        </el-dropdown-item>
                        <el-dropdown-item
                          v-else-if="item2.type === 'delete'"
                          @click="deleteClick(slotProps.row)"
                        >
                          <slot
                            :name="item2.slotName"
                            :row="slotProps.row"
                            :index="slotProps.index"
                          >
                            <el-button link type="primary"> 删除 </el-button>
                          </slot>
                        </el-dropdown-item>
                        <el-dropdown-item v-else>
                          <slot
                            :name="item2.slotName"
                            :row="slotProps.row"
                            :index="slotProps.index"
                          ></slot>
                        </el-dropdown-item>
                      </template>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </template>
            </slot>
          </div>
        </template>
        <template v-else>
          <slot :name="item.slotName" :row="slotProps.row"></slot>
        </template>
      </template>
    </my-table>

    <!-- 分页 -->
    <my-pagination
      v-if="showPage"
      :model-value="page"
      :pageTotal="pageTotal"
      @update:model-value="handlePageChange"
    ></my-pagination>
  </div>
</template>

<script lang="ts">
import { computed, defineComponent, ref } from 'vue'
import MyTable from '../../my-table'
import MyPagination from '../../my-pagination'

export default defineComponent({
  name: 'PageContent',
  components: {
    MyTable,
    MyPagination
  },
  emits: ['edit-click', 'delete-click', 'update:page', 'page-change'],
  props: {
    data: {
      type: Array,
      require: true
    },
    columns: {
      type: Object,
      required: true
    },
    pageTotal: {
      type: Number,
      required: true
    },
    page: {
      type: Object,
      required: true
    },
    showPage: {
      type: Boolean,
      default: true
    },
    pageName: {
      type: String
    },
    rowKey: {
      type: String
    },
    title: {
      type: String,
      default: '列表'
    },
    showSelectColumn: {
      type: Boolean,
      default: false
    },
    defaultExpandAll: {
      type: Boolean
    },
    selectable: {
      type: Function
    }
  },
  setup(props, { emit }) {
    const myTableRef = ref()
    const editClick = (row: any) => {
      emit('edit-click', row)
    }
    const deleteClick = (row: any) => {
      emit('delete-click', row)
    }

    //分页
    const handlePageChange = (page: any) => {
      emit('update:page', page)
      emit('page-change')
    }

    const columnsSlot = computed(() => {
      //处理handler
      return props.columns.map((item: any) => {
        if (item.slotName === 'handler' && !item.slotConfig) {
          item.slotConfig = [
            { slotName: 'edit', type: 'edit' },
            { slotName: 'delete', type: 'delete' }
          ]
        }
        return item
      })
    })

    return {
      myTableRef,
      editClick,
      deleteClick,
      handlePageChange,
      columnsSlot
    }
  }
})
</script>

<style lang="less">
.page-content {
  .handler {
    & > * {
      margin-left: 10px;
    }
    & > *:nth-child(1) {
      margin-left: 0;
    }
    & > .handler-btn-wrap:has(> span) {
      margin-left: 0;
    }
    .handler-dropdown {
      vertical-align: middle;
    }
    .handler-btn-wrap {
      display: inline-block;
    }
  }
}
.page-content-dropdown-menu {
  .el-dropdown-menu__item {
    padding: 0 !important;
    & > * {
      padding: 7px 18px !important;
    }
  }
}
</style>
