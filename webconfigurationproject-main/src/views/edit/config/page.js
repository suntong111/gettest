/**
 * @description json_scheme 全局定义
 * formType: [ "input", "select", "color", "upload", "textarea"]
 */
/*
 const activity = {
  title: "", // 标题
  description: "", // 描述
  coverImage: "", // 封面图
  author: "", // 作者昵称
  authorCode: "", // 作者用户名
  designWidth: 375,
  viewType: "IPHONE6/7/8",
  pages: [] // 多页页面
};
*/
const page = {
  //url: '', // 页面地址
  //baseApi: 'http://192.168.1.186:28088/api/mss', //接口地址
  title: '', // 页面标题
  subTitle: '', // 页面副标题
  elements: [], // 页面元素
  disableDragZoom: false, // 禁止背景拖动和滚轮缩放
  cameraAlarmAutoPlay: true, // 摄像头报警自动播放
  commonStyle: {
    // 页面样式配置
    'background-color': '#0a1929',
    'background-image': ''
    //'background-image':
    //  'url(http://192.168.1.238:28088/screen/assets/bg-BJT7knFN.png)'
    //"padding": "0px"
  }
}

const element = {
  name: '', // 组件名
  desc: '', // 组件描述
  icon: '', // 组件icon
  //animate: "", // 组件入场动画
  //events: [], // 事件配置数据，每个图层可以添加多个事件
  configMap: {}, // 组件基本配置
  styleInfo: {} // 样式信息
}

export {
  //activity,
  page,
  element
}
