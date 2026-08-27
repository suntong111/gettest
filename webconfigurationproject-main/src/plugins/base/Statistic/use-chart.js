export function useChart(list) {
  const options = {
    animation: false,
    tooltip: {
      trigger: 'axis',
      confine: true // 限制提示框在图表区域内显示
    },
    grid: {
      left: 0,
      right: 0,
      bottom: 0,
      top: 0
    },
    xAxis: {
      type: 'category',
      boundaryGap: true,
      axisLabel: {
        color: '#ffffff',
        fontSize: 16
      }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        color: '#ffffff',
        fontSize: 16
      },
      splitLine: {
        lineStyle: {
          color: 'rgba(255, 255, 255, 0.2)'
        }
      }
    },
    series: [
      {
        name: '数据',
        type: 'line',
        stack: '总量',
        smooth: true,
        itemStyle: {
          color: 'rgba(18, 85, 153, 1)'
        },
        lineStyle: {
          width: 4
        },
        data: list,
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              {
                offset: 0,
                color: 'rgba(18, 85, 153, 0.5)' // 顶部颜色
              },
              {
                offset: 1,
                color: 'rgba(18, 85, 153, 0)' // 底部透明
              }
            ]
          }
        }
      }
    ]
  }

  return { options }
}

export function usePieChart(list) {
  const options = {
    animation: false,
    color: ['#67c23a', '#f56c6c'],
    tooltip: {
      trigger: 'item',
      confine: true
    },
    legend: {
      show: true,
      orient: 'vertical',
      right: '5%',
      top: 'center',
      itemGap: 20,
      data: list.map((item) => item.name),
      textStyle: {
        color: '#ffffff',
        fontSize: 20,
        padding: [0, 0, 0, 10]
      },
      itemWidth: 40,
      itemHeight: 30
    },
    series: [
      {
        type: 'pie',
        radius: '65%',
        center: ['35%', '50%'],
        avoidLabelOverlap: true,
        label: {
          show: true,
          position: 'outside',
          formatter: '{d}%',
          color: 'inherit',
          fontSize: 20
        },
        labelLine: {
          show: true,
          length: 15,
          length2: 10
        },
        data: list
      },
      // 外圈装饰环1
      {
        type: 'pie',
        radius: ['75%', '76%'],
        center: ['35%', '50%'],
        silent: true,
        label: { show: false },
        data: [{ value: 1, itemStyle: { color: 'rgba(255, 255, 255, 0.1)' } }]
      },
      // 外圈装饰环2
      {
        type: 'pie',
        radius: ['81%', '82%'],
        center: ['35%', '50%'],
        silent: true,
        label: { show: false },
        data: [{ value: 1, itemStyle: { color: 'rgba(255, 255, 255, 0.1)' } }]
      },
      // 外圈装饰环3
      {
        type: 'pie',
        radius: ['90%', '93%'],
        center: ['35%', '50%'],
        silent: true,
        label: { show: false },
        data: [{ value: 1, itemStyle: { color: 'rgba(255, 255, 255, 0.1)' } }]
      }
    ]
  }
  return { options }
}

export function usePieChart1(list) {
  const options = {
    animation: false,
    tooltip: {
      trigger: 'item',
      confine: true
    },
    legend: {
      type: 'scroll',
      show: true,
      orient: 'vertical',
      right: '5%',
      top: 'center',
      itemGap: 20,
      data: list.map((item) => item.name),
      textStyle: {
        color: '#ffffff',
        fontSize: 20,
        padding: [0, 0, 0, 10]
      },
      pageTextStyle: {
        color: '#fff'
      },
      pageIconColor: '#fff',
      pageIconInactiveColor: '#555',
      itemWidth: 40,
      itemHeight: 30
    },
    series: [
      {
        type: 'pie',
        radius: '65%',
        center: ['35%', '50%'],
        avoidLabelOverlap: true,
        label: {
          show: true,
          position: 'outside',
          formatter: '{d}%',
          color: 'inherit',
          fontSize: 20
        },
        labelLine: {
          show: true,
          length: 15,
          length2: 10
        },
        data: list
      },
      // 外圈装饰环1
      {
        type: 'pie',
        radius: ['75%', '76%'],
        center: ['35%', '50%'],
        silent: true,
        label: { show: false },
        data: [{ value: 1, itemStyle: { color: 'rgba(255, 255, 255, 0.1)' } }]
      },
      // 外圈装饰环2
      {
        type: 'pie',
        radius: ['81%', '82%'],
        center: ['35%', '50%'],
        silent: true,
        label: { show: false },
        data: [{ value: 1, itemStyle: { color: 'rgba(255, 255, 255, 0.1)' } }]
      },
      // 外圈装饰环3
      {
        type: 'pie',
        radius: ['90%', '93%'],
        center: ['35%', '50%'],
        silent: true,
        label: { show: false },
        data: [{ value: 1, itemStyle: { color: 'rgba(255, 255, 255, 0.1)' } }]
      }
    ]
  }
  return { options }
}
