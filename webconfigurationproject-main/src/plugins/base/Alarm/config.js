export default {
  name: 'MyAlarm', // 组件名
  desc: '报警显示',
  icon: 'Warning',
  //animate: "", // 图层的动画,可以支持多个动画
  //events: [], // 事件配置数据，每个图层可以添加多个事件
  configMap: {
    // 组件配置信息
    title: {
      key: 'text',
      value: '报警信息',
      valueType: 'string',
      formType: 'input',
      placeholder: '请输入文本',
      tip: '请输入文本',
      label: '标题'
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
    width: '700px',
    height: '470px',
    left: '0',
    top: '0',
    color: '#fff',
    'z-index': '0'
  }
}
