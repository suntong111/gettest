export const addFormConfig = [
  {
    field: 'name',
    type: 'input',
    label: '地域名称',
    placeholder: '请输入地域名称',
    rules: [{ required: true, message: '地域名称不能为空', trigger: 'blur' }]
  },
  {
    field: 'pid',
    type: 'tree-select',
    label: '上级地域',
    placeholder: '默认为顶层地域',
    checkStrictly: true,
    clearable: true,
    data: null as any
  },
  {
    field: 'mainPage',
    type: 'switch',
    label: '主区域',
    activeValue: 1,
    inactiveValue: 0
  },
  {
    field: 'keyPlace',
    type: 'switch',
    label: '重点区域',
    activeValue: 1,
    inactiveValue: 0
  }
]
