import TableImage from '@/components/table-image'
import { BASE_URL } from '@/api/request/config'
import { getClass, getLabelByValue } from '@/utils'
import { ElText } from 'element-plus'
import { alarmLevels } from '@/utils/constant'

export const columnsConfig = [
  { prop: 'createTime', label: '报警时间' },
  { prop: 'deviceName', label: '报警主机' },
  { prop: 'jobType', label: '报警类型' },
  { prop: 'content', label: '报警内容' },
  {
    label: '报警内容',
    render: (h: any, params: any) => {
      const text = getLabelByValue(alarmLevels, params.row.alarmLevel)
      return h('span', {}, text)
    }
  },
  {
    prop: 'md5',
    label: '图片',
    render: (h: any, params: any) => {
      const imgMd5 = params.row.md5
      if (imgMd5) {
        return h(TableImage, {
          src: BASE_URL + imgMd5,
          area: params.row.detBox.map((i: any) => ({
            ...i,
            class: getClass(params.row.jobType, params.row.content)
          }))
        })
      }
    }
  },
  {
    label: '处理结果',
    render: (h: any, params: any) => {
      const confirm = params.row.confirm
      if (confirm === 'yes') {
        return h(ElText, { type: 'success' }, () => '已处理')
      }
      if (confirm === 'no') {
        return h(ElText, { type: 'warning' }, () => '未处理')
      }
      if (confirm === 'false') {
        return h(ElText, {}, () => '误报')
      }
      return h(ElText, {}, () => '-')
    }
  },
  {
    prop: 'confirmUser',
    label: '处理人'
  },
  {
    prop: 'processUser',
    label: '被处理人'
  },
  {
    prop: 'suggestion',
    label: '处理意见'
  },
  {
    label: '操作',
    slotName: 'action'
  }
]
