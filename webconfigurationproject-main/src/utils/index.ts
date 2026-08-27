export function getLabelByValue(
  data: any[],
  value: string | number,
  labelName = 'label',
  valueName = 'value'
) {
  const res = data.find((i) => i[valueName] === value)
  if (res) {
    return res[labelName]
  } else {
    return value
  }
}

export function getLabelsByValues(
  data: any[],
  value: string[],
  labelName = 'label',
  valueName = 'value'
) {
  const res = value.map((item) => {
    const val = data.find((i) => i[valueName] === item)
    if (val) {
      return val[labelName]
    } else {
      return item
    }
  })
  return res
}

// 定义一个深拷贝函数  接收目标target参数
export function deepClone(target: any): any {
  // 定义一个变量
  let result: any
  // 如果当前需要深拷贝的是一个对象的话
  if (typeof target === 'object') {
    // 如果是一个数组的话
    if (Array.isArray(target)) {
      result = [] // 将result赋值为一个数组，并且执行遍历
      for (const i in target) {
        // 递归克隆数组中的每一项
        result.push(deepClone(target[i]))
      }
      // 判断如果当前的值是null的话；直接赋值为null
    } else if (target === null) {
      result = null
      // 判断如果当前的值是一个RegExp对象的话，直接赋值
    } else if (target.constructor === RegExp) {
      result = target
    } else {
      // 否则是普通对象，直接for in循环，递归赋值对象的所有值
      result = {}
      for (const i in target) {
        result[i] = deepClone(target[i])
      }
    }
    // 如果不是对象的话，就是基本数据类型，那么直接赋值
  } else {
    result = target
  }
  // 返回最终结果
  return result
}

export function getClass(jobType: string, content: string) {
  if (jobType === '安全帽') {
    return '未戴安全帽'
  }
  if (jobType === '大块煤') {
    return '大块煤'
  }
  if (jobType === '区域入侵') {
    return '人员入侵'
  }
  if (jobType === '护帮分级') {
    return content
  }
  return ''
}
