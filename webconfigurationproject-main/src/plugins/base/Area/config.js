import { list as areaListRequest } from '@/api/main/area-manage/area-manage'

export default async function () {
  const params = {
    page: 1,
    pageSize: 1000
  }
  const res = await areaListRequest(params)
  const list = res.placeList
    ? res.placeList
        .filter((i) => i.pid)
        .map((i) => ({
          desc: i.name,
          value: i.placeId
        }))
    : []

  return {
    name: 'MyArea', // 组件名
    desc: '绘制区域',
    icon: 'Crop',
    //animate: "", // 图层的动画,可以支持多个动画
    //events: [], // 事件配置数据，每个图层可以添加多个事件

    configMap: {
      // 组件配置信息
      area: {
        key: 'area',
        value: '',
        valueMap: list,
        formType: 'select',
        label: '绑定子区域'
      },
      bgColor: {
        key: 'bgColor',
        value: 'rgba(230, 162, 60, 0.4)',
        formType: 'color',
        label: '背景颜色'
      },
      // 区域的绘制数据
      data: {
        value: [],
        when: () => {
          return false
        }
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
        value: true,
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
      'z-index': '0'
    }
  }
}
