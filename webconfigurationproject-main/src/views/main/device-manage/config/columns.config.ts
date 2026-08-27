import { deviceBrands, deviceTypes, deviceStatus } from '@/utils/constant'
import { getLabelByValue } from '@/utils'
import { ElLink } from 'element-plus'

export const columnsConfig = [
  { prop: 'deviceName', label: '设备名称' },
  { prop: 'ip', label: 'IP地址' },
  {
    prop: 'deviceType',
    label: '设备类型',
    render: (h: any, params: any) => {
      const text = getLabelByValue(deviceTypes, params.row.deviceType)
      return h('span', {}, text)
    }
  },
  {
    prop: 'manufacturer',
    label: '厂商',
    render: (h: any, params: any) => {
      const text = getLabelByValue(deviceBrands, params.row.manufacturer)
      return h('span', {}, text)
    }
  },
  { prop: 'port', label: '端口号' },
  { prop: 'nvrIp', label: 'nvrIP' },
  { prop: 'nvrChannel', label: 'nvr通道号' },
  { prop: 'placeName', label: '所属区域' },
  {
    prop: 'status',
    label: '运行状态',
    render: (h: any, params: any) => {
      const status = params.row.status
      const label = getLabelByValue(deviceStatus, status)
      return h(
        ElLink,
        { type: label === '在线' ? 'success' : 'danger' },
        () => label
      )
    }
  },
  {
    label: '操作',
    align: 'center',
    slotName: 'handler'
  }
]
