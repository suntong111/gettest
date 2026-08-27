import { ElText } from 'element-plus'

export const columnsConfig = [
  {
    prop: 'name',
    label: '区域名称'
  },
  {
    label: '区域类型',
    render: (h: any, params: any) => {
      if (params.row.mainPage === 1) {
        return h('span', {}, '主区域')
      }
      return h('span', {}, '')
    }
  },
  {
    label: '重点区域',
    render: (h: any, params: any) => {
      if (params.row.keyPlace === 1) {
        return h(ElText, { type: 'danger' }, () => '是')
      }
      return h(ElText, {}, () => '否')
    }
  },
  {
    label: '操作',
    align: 'center',
    slotName: 'handler',
    slotConfig: [
      {
        type: 'edit'
      },
      {
        slotName: 'assembly'
      },
      {
        type: 'delete'
      }
    ]
  }
]
