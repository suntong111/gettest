export default {
  name: 'MyStatus', // 组件名
  desc: '状态显示',
  icon: 'View',
  //animate: "", // 图层的动画,可以支持多个动画
  //events: [], // 事件配置数据，每个图层可以添加多个事件
  configMap: {
    // 组件配置信息
    title: {
      key: 'text',
      value: '煤机状态',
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
          desc: '煤机',
          value: 1
        }
      ],
      label: '状态类型'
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
    width: '370px',
    height: '190px',
    left: '0',
    top: '0',
    color: '#fff',
    'z-index': '1'
  }
}
