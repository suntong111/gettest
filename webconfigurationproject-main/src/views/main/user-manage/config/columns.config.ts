export const columnsConfig = [
  { prop: 'nickname', label: '姓名' },
  { prop: 'username', label: '用户名' },
  { prop: 'rolename', label: '角色' },
  { prop: 'telphone', label: '联系方式' },
  {
    label: '操作',
    align: 'center',
    slotName: 'handler'
  }
]

export const roleColumnsConfig = [
  { prop: 'rolename', label: '角色名称' },
  { prop: 'desc', label: '角色描述' },
  {
    label: '操作',
    align: 'center',
    slotName: 'handler'
  }
]
