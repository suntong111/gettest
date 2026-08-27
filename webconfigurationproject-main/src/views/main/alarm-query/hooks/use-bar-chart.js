// 柱状图配置
export function useBarChart(list) {
  const jobTypesSet = new Set()
  if (list && list.length > 0) {
    list.forEach((item) => {
      if (item.jobTypeList) {
        item.jobTypeList.forEach((sub) => {
          if (sub.jobType) jobTypesSet.add(sub.jobType)
        })
      }
    })
  }
  const jobTypes = Array.from(jobTypesSet)

  const xAxisData = list.map((item) => item.period)

  const series = jobTypes.map((jobType) => {
    return {
      name: jobType,
      type: 'bar',
      stack: 'total',
      barWidth: '40%',
      data: list.map((item) => {
        if (!item.jobTypeList) return 0
        const found = item.jobTypeList.find((sub) => sub.jobType === jobType)
        return found ? found.count : 0
      })
    }
  })

  const options = {
    animation: false,
    tooltip: {
      trigger: 'axis',
      confine: true,
      axisPointer: {
        type: 'shadow'
      }
    },
    legend: {
      data: jobTypes,
      textStyle: {
        color: '#fff'
      },
      top: 10
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: jobTypes.length > 0 ? 50 : '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: xAxisData,
      axisLabel: {
        color: '#fff',
        fontSize: 14
      },
      axisLine: {
        lineStyle: {
          color: '#CDD0D6'
        }
      }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        color: '#fff',
        fontSize: 14
      },
      splitLine: {
        lineStyle: {
          color: '#CDD0D6'
        }
      }
    },
    series: series
  }

  return { options }
}
