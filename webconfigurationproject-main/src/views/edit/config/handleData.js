import { deepClone } from '@/utils'
/**
 * 页面数据转json的处理
 */
export function handleJs(pageData) {
  //去除表单相关的元素
  const elements = []
  pageData.elements.forEach((item) => {
    const configMap = item.configMap
    let newElement = {}
    if (configMap) {
      const newConfigMap = {}
      for (let key in configMap) {
        const val = configMap[key]
        newConfigMap[key] = {
          value: val.value
        }
      }
      newElement = Object.assign({}, item, { configMap: newConfigMap })
    } else {
      newElement = Object.assign({}, item)
    }
    elements.push(newElement)
  })
  const result = Object.assign({}, pageData, { elements })
  return result
}
/**
 * json转页面数据的处理
 */
export function handleJson(data, configList) {
  const pageData = data
  pageData.disableDragZoom = pageData.disableDragZoom ?? false
  pageData.cameraAlarmAutoPlay = pageData.cameraAlarmAutoPlay ?? true
  //添加表单相关的元素
  const elements = []
  pageData.elements.forEach((item) => {
    const newElement = item
    if (item.configMap) {
      const configMap = item.configMap
      const newConfigMap = deepClone(configList[item.name]).configMap
      for (let key in configMap) {
        if (newConfigMap[key]) {
          newConfigMap[key].value = configMap[key].value
        }
      }
      newElement.configMap = newConfigMap
    }
    elements.push(newElement)
  })
  pageData.elements = elements
  return pageData
}
