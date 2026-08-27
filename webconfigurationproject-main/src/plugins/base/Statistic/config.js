import { deviceTypesRequest } from '@/api/screen/screen'

export default async function () {
  const res = await deviceTypesRequest()
  const list = res.list
    ? res.list.map((item) => {
        return {
          desc: item.name,
          value: item.code
        }
      })
    : []
  return {
    name: 'MyStatistic', // 组件名
    desc: '统计显示',
    icon: 'PieChart',
    //animate: "", // 图层的动画,可以支持多个动画
    //events: [], // 事件配置数据，每个图层可以添加多个事件
    configMap: {
      // 组件配置信息
      type: {
        key: 'type',
        value: 1,
        formType: 'select',
        valueMap: [
          {
            desc: '报警统计',
            value: 1
          },
          {
            desc: '设备在线统计',
            value: 2
          },
          {
            desc: '区域设备统计',
            value: 3
          }
        ],
        label: '统计类型'
      },
      deviceType: {
        key: 'deviceType',
        value: [],
        formType: 'select',
        valueMap: list,
        label: '设备类型',
        multiple: true,
        when: (configMap) => {
          return configMap['type'].value === 2
        }
      },
      title: {
        key: 'text',
        value: '',
        valueType: 'string',
        formType: 'input',
        placeholder: '请输入文本',
        label: '标题'
      },
      interval: {
        key: 'interval',
        value: 10,
        formType: 'inputNumber',
        label: '更新间隔(秒)',
        min: 5
      },
      // 是否可跟随移动
      move: {
        key: 'move',
        formType: 'switch',
        value: false,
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
      width: '650px',
      height: '450px',
      left: '0',
      top: '0',
      color: '#fff',
      'z-index': '1'
    }
  }
}
