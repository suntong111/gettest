import { ElMessage } from 'element-plus'
import { ref } from 'vue'

export function useSelect(emit: any, pageContentRef: any) {
  const showSelectColumn = ref(false)
  const selectBtnClick = (e: any) => {
    if (e.target.className !== 'select-wrap') {
      showSelectColumn.value = true
    }
  }
  const selectConfirmClick = () => {
    const list = pageContentRef.value.myTableRef.tableRef.getSelectionRows()
    if (list.length === 0) {
      ElMessage.warning('请至少选择一个')
    } else {
      emit('select-confirm', list)
      showSelectColumn.value = false
    }
  }
  const selectCancelClick = () => {
    showSelectColumn.value = false
  }

  return {
    showSelectColumn,

    selectBtnClick,
    selectConfirmClick,
    selectCancelClick
  }
}
