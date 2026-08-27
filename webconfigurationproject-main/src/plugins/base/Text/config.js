export default {
  name: 'MyText', // 组件名
  desc: '文本',
  icon: 'Edit',
  //animate: "", // 图层的动画,可以支持多个动画
  //events: [], // 事件配置数据，每个图层可以添加多个事件
  configMap: {
    // 组件配置信息
    text: {
      key: 'text',
      value: '默认内容',
      valueType: 'string',
      formType: 'textarea',
      placeholder: '请输入文本',
      tip: '请输入文本',
      label: '文本'
    },
    // 是否可跟随移动
    move: {
      key: 'move',
      formType: 'switch',
      value: false,
      label: '跟随移动'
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
    width: '200px',
    height: '100px',
    left: '0',
    top: '0',
    color: '#fff',
    'font-size': '30px',
    'font-weight': 'normal',
    'z-index': '0',
    'text-align': 'left'
  }
}
