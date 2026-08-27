export default {
  name: 'MyImage', // 组件名
  desc: '图片',
  icon: 'Picture',
  configMap: {
    // 组件配置信息
    src: {
      key: 'src',
      value: '',
      formType: 'uploadAndInput',
      label: '图片链接'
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
    left: '0',
    top: '0',
    'z-index': '0',
    width: '150px',
    height: '150px'
  }
}
