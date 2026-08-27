import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { twoListToTreeSelect } from '@/utils/map-menus'

export default async function () {
  const [res1, res2] = await Promise.all([
    areaListRequest(),
    deviceListRequest()
  ])

  const list = twoListToTreeSelect(
    res1.placeList ?? [],
    res2.deviceInfoList ?? [],
    'pid',
    'name',
    'placeId',
    'deviceName',
    'uuid',
    'placeId'
  )

  return {
    name: 'MyCamera', // 组件名
    desc: '摄像头',
    icon: 'VideoCamera',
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
      width: '100px',
      height: '100px',
      left: '0',
      top: '0',
      'z-index': '0',
      transform: 'translate(-50%, -50%)'
    }
  }
}
