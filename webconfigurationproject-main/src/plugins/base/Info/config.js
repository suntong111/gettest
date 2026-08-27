export default {
  name: 'MyInfo', // 组件名
  desc: '信息显示',
  icon: 'Tickets',
  //animate: "", // 图层的动画,可以支持多个动画
  //events: [], // 事件配置数据，每个图层可以添加多个事件
  configMap: {
    // 组件配置信息
    title: {
      key: 'text',
      value: '煤机信息',
      valueType: 'string',
      formType: 'input',
      placeholder: '请输入文本',
      tip: '请输入文本',
      label: '标题'
    },
    type: {
      key: 'type',
      value: 1,
      formType: 'select',
      valueMap: [
        {
          desc: '启停通知',
          value: 1
        }
      ],
      label: '信息类型'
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
    width: '500px',
    height: '470px',
    left: '0',
    top: '0',
    color: '#fff',
    'z-index': '1'
  }
}
