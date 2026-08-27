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
    name: 'MyMonitorPlayer', // 组件名
    desc: '播放显示',
    icon: 'VideoPlay',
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
            desc: '轮播',
            value: 1
          },
          {
            desc: '指定',
            value: 2
          },
          {
            desc: '报警',
            value: 3
          },
          {
            desc: '跟机',
            value: 4
          }
        ],
        label: '状态类型'
      },
      uuids: {
        key: 'uuids',
        value: [],
        data: list,
        formType: 'treeSelect',
        label: '绑定设备',
        multiple: true,
        when: (configMap) => {
          return configMap['type'].value === 1
        }
      },
      interval: {
        key: 'interval',
        value: 10,
        formType: 'inputNumber',
        label: '轮播间隔(秒)',
        min: 5,
        when: (configMap) => {
          return configMap['type'].value === 1
        }
      },
      uuid: {
        key: 'uuid',
        value: '',
        data: list,
        formType: 'treeSelect',
        label: '绑定设备',
        when: (configMap) => {
          return configMap['type'].value === 2
        }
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
      width: '900px',
      height: '580px',
      left: '0',
      top: '0',
      'z-index': '1'
    }
  }
}
