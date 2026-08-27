import {
  analysisTypes,
  deviceTypes,
  protocolTypes,
  alarmLevels
} from '@/utils/constant'
import { deviceBrands } from '@/utils/constant'
import { ipCheck } from '@/utils/validator'
import { weeks } from '@/utils/constant'
import { useStore } from '@/store'

export const formConfig = [
  {
    field: 'deviceName',
    type: 'input',
    label: '设备名称',
    placeholder: '请输入设备名称',
    rules: [{ required: true, message: '设备名称不能为空', trigger: 'blur' }]
  },
  {
    field: 'ip',
    type: 'input',
    label: '设备IP',
    placeholder: '请输入设备IP',
    rules: [
      { required: true, message: '设备IP不能为空', trigger: 'blur' },
      { validator: ipCheck, trigger: 'blur', title: 'IP' }
    ]
  },
  {
    field: 'deviceType',
    type: 'select',
    label: '设备类型',
    placeholder: '请选择设备类型',
    options: deviceTypes,
    optionLabel: 'label',
    optionValue: 'value',
    rules: [{ required: true, message: '设备类型不能为空', trigger: 'blur' }]
  },
  {
    field: 'userName',
    type: 'input',
    label: '登录账号',
    placeholder: '请输入登录账号',
    rules: [{ required: true, message: '登录账号不能为空', trigger: 'blur' }],
    disabled: false
  },
  {
    field: 'password',
    type: 'input',
    label: '登录密码',
    placeholder: '请输入登录密码',
    rules: [{ required: true, message: '登录密码不能为空', trigger: 'blur' }]
  },
  {
    field: 'manufacturer',
    type: 'select',
    label: '厂商',
    options: deviceBrands,
    placeholder: '请选择厂商',
    rules: [{ required: true, message: '厂商不能为空', trigger: 'blur' }]
  },
  {
    field: 'port',
    type: 'inputNumber',
    label: '端口号',
    placeholder: '请输入',
    min: 0,
    rules: [{ required: true, message: '端口号不能为空', trigger: 'change' }]
  },
  {
    field: 'protocolType',
    type: 'select',
    label: '协议类型',
    options: protocolTypes,
    placeholder: '请选择协议类型',
    rules: [{ required: true, message: '协议类型不能为空', trigger: 'blur' }],
    disabled: false
  },
  {
    field: 'analysisType',
    type: 'select',
    label: '分析类型',
    options: analysisTypes,
    placeholder: '请选择分析类型',
    rules: [{ required: true, message: '分析类型不能为空', trigger: 'blur' }],
    change: null
  },
  {
    field: 'channelNum',
    type: 'inputNumber',
    label: '通道号',
    placeholder: '请输入',
    rules: [{ required: true, message: '通道号不能为空', trigger: 'change' }],
    disabled: false
  },
  {
    field: 'vmsUrl',
    type: 'select',
    label: '分析地址',
    options: [],
    placeholder: '请选择分析地址',
    rules: [{ required: true, message: '分析地址不能为空', trigger: 'blur' }]
  },
  {
    field: 'placeId',
    type: 'tree-select',
    label: '区域',
    data: () => {
      return useStore().areaList
    },
    placeholder: '请选择区域',
    rules: [{ required: true, message: '区域不能为空', trigger: 'blur' }]
  },
  {
    field: 'nvrIp',
    type: 'input',
    label: 'nvrIP',
    placeholder: '请输入nvrIP'
  },
  {
    field: 'nvrPassword',
    type: 'password',
    label: 'nvr密码',
    placeholder: '请输入nvr密码',
    showPassword: true
  },
  {
    field: 'nvrChannel',
    type: 'inputNumber',
    label: 'nvr通道号',
    placeholder: '请输入'
  },
  {
    field: 'alarmLevel',
    type: 'select',
    label: '报警等级',
    placeholder: '请选择报警等级',
    options: alarmLevels,
    rules: [{ required: true, message: '报警等级不能为空', trigger: 'blur' }]
  }
]

export const rulesFormConfig = [
  {
    field: 'jobName',
    type: 'input',
    label: '任务名称',
    placeholder: '请输入任务名称',
    rules: [{ required: true, message: '任务名称不能为空', trigger: 'blur' }]
  },
  {
    field: 'jobType',
    type: 'select',
    label: '任务类型',
    placeholder: '请选择',
    options: [],
    optionLabel: 'label',
    optionValue: 'value',
    disabled: false,
    rules: [{ required: true, message: '任务类型不能为空', trigger: 'blur' }]
  },
  {
    field: 'execWeek',
    type: 'checkbox',
    label: '执行日期',
    options: weeks,
    optionLabel: 'label',
    optionValue: 'value',
    rules: [{ required: true, message: '执行日期不能为空', trigger: 'blur' }]
  },
  {
    field: 'execTime',
    type: 'form-values',
    label: '执行时间段',
    rules: [
      { required: true, message: '执行时间段不能为空', trigger: 'change' }
    ],
    elType: 'time-picker'
  },
  {
    field: 'areaCoordinate',
    type: 'img-draw-area',
    label: '绘制区域',
    width: '100%',
    height: '350px',
    src: ''
  },
  {
    field: 'illegalThreshold',
    type: 'inputNumber',
    label: '违规阈值',
    placeholder: '请输入',
    min: 0,
    rules: [{ required: true, message: '违规阈值不能为空', trigger: 'blur' }]
  },
  {
    field: 'illegalConfirm',
    type: 'inputNumber',
    label: '违规确认时间(s)',
    placeholder: '请输入',
    min: 0,
    rules: [
      { required: true, message: '违规确认时间不能为空', trigger: 'blur' }
    ]
  },
  {
    field: 'repeatTime',
    type: 'inputNumber',
    label: '重复报警间隔(s)',
    placeholder: '请输入',
    min: 0,
    rules: [
      { required: true, message: '重复报警间隔不能为空', trigger: 'blur' }
    ]
  },
  {
    field: 'sensitivity',
    type: 'inputNumber',
    label: '灵敏度',
    placeholder: '请输入',
    min: 1,
    max: 10,
    rules: [{ required: true, message: '灵敏度不能为空', trigger: 'blur' }]
  },
  {
    field: 'enable',
    type: 'switch',
    label: '是否开启任务',
    activeValue: 1,
    inactiveValue: 0
  }
]

export const batteryFormConfig = [
  {
    field: 'batteryIp',
    type: 'input',
    label: '电池ip',
    placeholder: '请输入电池ip',
    rules: [{ required: true, message: '电池ip不能为空', trigger: 'blur' }]
  },
  {
    field: 'batteryPort',
    type: 'inputNumber',
    label: '电池端口',
    placeholder: '请输入电池端口',
    min: 0
  },
  {
    field: 'batteryId',
    type: 'input',
    label: '电池id',
    placeholder: '请输入电池id'
  },
  {
    field: 'batteryType',
    type: 'input',
    label: '电池类型',
    placeholder: '请输入电池类型'
  },
  {
    field: 'batteryBps',
    type: 'inputNumber',
    label: '电池速率',
    placeholder: '请输入电池速率',
    min: 0
  },
  {
    field: 'dischargeCycle',
    type: 'inputNumber',
    label: '电池维护间隔(天)',
    placeholder: '请输入电池维护间隔',
    min: 0
  }
]
