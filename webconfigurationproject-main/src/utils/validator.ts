function MobilePhoneCheck(rule: any, value: any, callback: any) {
  const reg = /^[1][3,4,5,7,8][0-9]{9}$/
  if (!reg.test(value)) {
    return callback(new Error('手机号码格式不正确'))
  }
  callback()
}

function idCheck(rule: any, value: any, callback: any) {
  const reg = /^[A-Za-z0-9]*$/
  if (!reg.test(value)) {
    return callback(new Error(`${rule.title}格式不正确`))
  }
  callback()
}

export function ipCheck(rule: any, value: any, callback: any) {
  const reg =
    /((2(5[0-5]|[0-4]\d))|[0-1]?\d{1,2})(\.((2(5[0-5]|[0-4]\d))|[0-1]?\d{1,2})){3}/g
  if (reg.test(value) || !value) {
    callback()
  } else {
    return callback(new Error(`${rule.title ?? 'IP'}格式不正确`))
  }
}

export const telphoneRules = [
  {
    required: true,
    message: '手机号码不能为空',
    trigger: 'blur'
  },
  { validator: MobilePhoneCheck, trigger: 'blur' }
]

export const idRules = (title = '编号') => {
  return [
    { required: true, message: `${title}不能为空`, trigger: 'blur' },
    {
      validator: idCheck,
      trigger: 'blur',
      title
    }
  ]
}

export const usernameRules = [
  { required: true, message: '用户名不能为空', trigger: 'blur' }
]

export const passwordRules = [
  { required: true, message: '密码不能为空', trigger: 'blur' }
]
