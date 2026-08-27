import { useStore } from '@/store'

export const addFormConfig = [
  {
    field: 'nickname',
    type: 'input',
    label: '姓名',
    placeholder: '请输入姓名',
    rules: [{ required: true, message: '姓名不能为空', trigger: 'blur' }]
  },
  {
    field: 'username',
    type: 'input',
    label: '用户名',
    placeholder: '请输入用户名',
    rules: [{ required: true, message: '用户名不能为空', trigger: 'blur' }]
  },
  {
    field: 'password',
    type: 'input',
    label: '密码',
    placeholder: '请输入密码',
    rules: [{ required: true, message: '密码不能为空', trigger: 'blur' }]
  },
  {
    field: 'roleId',
    type: 'select',
    label: '角色',
    options: [] as any,
    optionLabel: 'rolename',
    optionValue: 'roleId',
    rules: [{ required: true, message: '角色不能为空', trigger: 'blur' }]
  },
  {
    field: 'telphone',
    type: 'input',
    label: '联系方式',
    placeholder: '请输入联系方式',
    rules: [{ required: true, message: '联系方式不能为空', trigger: 'blur' }]
  }
]

export const editFormConfig = [
  {
    field: 'nickname',
    type: 'input',
    label: '姓名',
    placeholder: '请输入姓名',
    rules: [{ required: true, message: '姓名不能为空', trigger: 'blur' }]
  },
  {
    field: 'username',
    type: 'input',
    label: '用户名',
    placeholder: '请输入用户名',
    rules: [{ required: true, message: '用户名不能为空', trigger: 'blur' }],
    disabled: true
  },
  {
    field: 'roleId',
    type: 'select',
    label: '角色',
    options: [] as any,
    optionLabel: 'rolename',
    optionValue: 'roleId',
    rules: [{ required: true, message: '角色不能为空', trigger: 'blur' }]
  },
  {
    field: 'telphone',
    type: 'input',
    label: '联系方式',
    placeholder: '请输入联系方式',
    rules: [{ required: true, message: '联系方式不能为空', trigger: 'blur' }]
  }
]

export const roleAddFormConfig = [
  {
    field: 'rolename',
    type: 'input',
    label: '角色名称',
    placeholder: '请输入角色名称',
    rules: [{ required: true, message: '不能为空', trigger: 'blur' }]
  },
  {
    field: 'desc',
    type: 'input',
    label: '角色描述',
    placeholder: '请输入'
  },
  {
    field: 'rightId',
    type: 'select',
    label: '权限设置',
    placeholder: '请选择',
    options: () => {
      return useStore().rightList
    },
    multiple: true,
    optionLabel: 'rightname',
    optionValue: 'rightId',
    rules: [
      {
        required: true,
        message: '不能为空',
        trigger: 'blur'
      }
    ]
  }
]
