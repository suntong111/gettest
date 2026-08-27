/**
 * 注意字段的命名需要与接口返回的字段命名一致
 */
const staticDataConfig = {
  HallFoodRanking: {
    columns: [
      {
        type: 'index',
        align: 'center',
        width: 60
      },
      {
        title: '菜品名称',
        key: 'name',
        formType: 'input'
      },
      {
        title: '操作',
        slot: 'action',
        width: 200,
        align: 'center'
      }
    ],
    data: [
      {
        name: '米饭'
      }
    ]
  },
  HallTodayFood: {
    columns: [
      {
        type: 'index',
        align: 'center',
        width: 60
      },
      {
        title: '菜品名称',
        key: 'dishName',
        formType: 'input'
      },
      {
        title: '操作',
        slot: 'action',
        width: 200,
        align: 'center'
      }
    ],
    data: [
      {
        dishName: '米饭'
      }
    ]
  },
  HallMap: {
    columns: [
      {
        title: '排序',
        key: 'number',
        formType: 'inputNumber'
      },
      {
        title: '名称',
        key: 'rpcName',
        formType: 'input'
      },
      {
        title: '人数',
        key: 'count',
        formType: 'input'
      },
      {
        title: '状态',
        key: 'eatTxt',
        formType: 'select',
        valueMap: [
          {
            value: '空闲',
            desc: '空闲'
          },
          {
            value: '一般',
            desc: '一般'
          },
          {
            value: '拥挤',
            desc: '拥挤'
          }
        ]
      },
      {
        title: '操作',
        slot: 'action',
        width: 200,
        align: 'center'
      }
    ]
  },
  KitchenMap: {
    columns: [
      {
        title: '排序',
        key: 'channel_id',
        formType: 'inputNumber'
      },
      {
        title: '名称',
        key: 'channel_name',
        formType: 'input'
      },
      {
        title: '湿度',
        key: 'shidu_value',
        tableHide: true,
        formType: 'select',
        valueMap: [
          {
            value: '0',
            desc: '0'
          },
          {
            value: '10',
            desc: '10'
          },
          {
            value: '20',
            desc: '20'
          },
          {
            value: '30',
            desc: '30'
          },
          {
            value: '40',
            desc: '40'
          },
          {
            value: '50',
            desc: '50'
          },
          {
            value: '60',
            desc: '60'
          },
          {
            value: '70',
            desc: '70'
          },
          {
            value: '80',
            desc: '80'
          },
          {
            value: '90',
            desc: '90'
          },
          {
            value: '100',
            desc: '100'
          }
        ]
      },
      {
        title: '温度',
        key: 'wendu_value',
        tableHide: true,
        formType: 'select',
        valueMap: [
          {
            value: '-40',
            desc: '-40'
          },
          {
            value: '-35',
            desc: '-35'
          },
          {
            value: '-30',
            desc: '-30'
          },
          {
            value: '-25',
            desc: '-25'
          },
          {
            value: '-20',
            desc: '-20'
          },
          {
            value: '-15',
            desc: '-15'
          },
          {
            value: '-10',
            desc: '-10'
          },
          {
            value: '-5',
            desc: '-5'
          },
          {
            value: '0',
            desc: '0'
          },
          {
            value: '5',
            desc: '5'
          },
          {
            value: '10',
            desc: '10'
          },
          {
            value: '15',
            desc: '15'
          },
          {
            value: '20',
            desc: '20'
          },
          {
            value: '25',
            desc: '25'
          },
          {
            value: '30',
            desc: '30'
          },
          {
            value: '35',
            desc: '35'
          },
          {
            value: '40',
            desc: '40'
          }
        ]
      },
      {
        title: '一氧化碳',
        key: 'co_value',
        tableHide: true,
        formType: 'select',
        valueMap: [
          {
            value: '-1',
            desc: '无'
          },
          {
            value: '0',
            desc: '0'
          },
          {
            value: '5',
            desc: '5'
          },
          {
            value: '10',
            desc: '10'
          },
          {
            value: '15',
            desc: '15'
          },
          {
            value: '20',
            desc: '20'
          },
          {
            value: '30',
            desc: '30'
          },
          {
            value: '40',
            desc: '40'
          },
          {
            value: '50',
            desc: '50'
          }
        ]
      },
      {
        title: '烟感',
        key: 'smoke_value',
        tableHide: true,
        formType: 'select',
        valueMap: [
          {
            value: 'null',
            desc: '无'
          },
          {
            value: 'off',
            desc: '正常'
          },
          {
            value: 'on',
            desc: '异常'
          }
        ]
      },
      {
        title: '水浸',
        key: 'water_value',
        tableHide: true,
        formType: 'select',
        valueMap: [
          {
            value: 'null',
            desc: '无'
          },
          {
            value: 'off',
            desc: '正常'
          },
          {
            value: 'on',
            desc: '异常'
          }
        ]
      },
      {
        title: '操作',
        slot: 'action',
        width: 200,
        align: 'center'
      }
    ]
  }
}
export default staticDataConfig
