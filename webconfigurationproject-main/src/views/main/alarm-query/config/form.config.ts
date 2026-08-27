import { IDevice } from '@/api/main/device-manage/type'
import { useStore } from '@/store'
import { alarmLevels } from '@/utils/constant'

interface IJobType {
  label: string
  value: string
}

export const searchFormConfig = [
  {
    field: 'startTime',
    type: 'datepicker',
    label: '开始时间',
    placeholder: '请选择'
  },
  {
    field: 'endTime',
    type: 'datepicker',
    label: '结束时间',
    placeholder: '请选择'
  },
  {
    field: 'jobType',
    type: 'select',
    label: '报警类型',
    options: [] as IJobType[],
    placeholder: '请选择',
    clearable: true
  },
  {
    field: 'deviceName',
    type: 'select',
    label: '报警主机',
    options: [] as IDevice[],
    optionLabel: '',
    optionValue: '',
    placeholder: '请选择',
    clearable: true
  },
  {
    field: 'placeId',
    type: 'select',
    label: '所属区域',
    options: () => {
      return useStore().areaData
    },
    optionLabel: 'name',
    optionValue: 'placeId',
    placeholder: '请选择',
    clearable: true
  },
  {
    field: 'confirm',
    type: 'select',
    label: '处理结果',
    options: [
      { label: '已处理', value: 'yes' },
      { label: '未处理', value: 'no' },
      { label: '误报', value: 'false' }
    ],
    placeholder: '请选择',
    clearable: true
  },
  {
    field: 'alarmLevel',
    type: 'select',
    label: '报警等级',
    options: alarmLevels,
    placeholder: '请选择',
    clearable: true
  }
]
