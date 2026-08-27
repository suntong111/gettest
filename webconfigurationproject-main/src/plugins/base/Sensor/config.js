import { sensorListRequest } from '@/api/screen/screen'

export default async function () {
  const res = await sensorListRequest()
  const list = res.list
    ? res.list.map((item) => {
        return {
          desc: item.name,
          value: item.uuid
        }
      })
    : []
  return {
    name: 'MySensor', // 组件名
    desc: '传感器',
    icon: 'Odometer',
    //animate: "", // 图层的动画,可以支持多个动画
    //events: [], // 事件配置数据，每个图层可以添加多个事件
    configMap: {
      // 组件配置信息
      uuid: {
        key: 'uuid',
        value: '',
        data: list,
        formType: 'treeSelect',
        label: '绑定设备'
      },
      min: {
        key: 'min',
        value: 0,
        formType: 'inputNumber',
        label: '最小值'
      },
      max: {
        key: 'max',
        value: 0,
        formType: 'inputNumber',
        label: '最大值'
      },
      interval: {
        key: 'interval',
        value: 10,
        formType: 'inputNumber',
        label: '更新间隔(秒)',
        min: 5
      },
      icon: {
        key: 'icon',
        value: '',
        formType: 'uploadAndInput',
        label: '图标'
      },
      // 是否可跟随移动
      move: {
        key: 'move',
        formType: 'switch',
        value: true,
        label: '跟随移动',
        when: () => {
          return false
        }
      },
      // 是否可跟随放大缩小
      scale: {
        key: 'scale',
        formType: 'switch',
        value: false,
        label: '跟随放大缩小',
        when: () => {
          return false
        }
      }
    },
    styleInfo: {
      // 样式
      width: '150px',
      height: '150px',
      left: '0',
      top: '0',
      'z-index': '0',
      transform: 'translate(-50%, -50%)'
    }
  }
}
