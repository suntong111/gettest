<template>
  <div class="alarm-query-statistics">
    <el-card shadow="never">
      <my-form
        ref="myFormRef"
        :inline="true"
        :formItems="searchFormConfig"
        v-model="searchParams"
      >
        <template #footer>
          <el-button type="primary" @click="getChartData">查询</el-button>
          <el-button @click="clearSearch">重置</el-button>
        </template>
      </my-form>
    </el-card>
    <el-card class="content" shadow="never">
      <div class="statistics-container">
        <!-- 周期选择按钮 -->
        <div class="period-selector">
          <el-radio-group
            class="selector-radio"
            v-model="period"
            @change="getChartData"
          >
            <el-radio-button label="day">按日</el-radio-button>
            <el-radio-button label="week">按周</el-radio-button>
            <el-radio-button label="month">按月</el-radio-button>
          </el-radio-group>
          <el-button @click="dataAnalysis">大数据分析</el-button>
        </div>
        <!-- 柱状图 -->
        <div class="chart-container">
          <my-chart :options="chartOptions" />
        </div>
        <!-- 统计信息 -->
        <div class="statistics-info">
          <div class="info-item">
            <div class="label">当日报警数</div>
            <div class="value" style="color: #909399">
              {{ alarmLevel1Count }}
            </div>
          </div>
          <div class="info-item">
            <div class="label">当日重大级报警数</div>
            <div class="value" style="color: #f56c6c">
              {{ alarmLevel2Count }}
            </div>
          </div>
          <div class="info-item">
            <div class="label">当日高级报警数</div>
            <div class="value" style="color: #e6a23c">
              {{ alarmLevel3Count }}
            </div>
          </div>
          <div class="info-item">
            <div class="label">当日中级报警数</div>
            <div class="value" style="color: #409eff">
              {{ alarmLevel4Count }}
            </div>
          </div>
          <div class="info-item">
            <div class="label">当日低级报警数</div>
            <div class="value" style="color: #303133">
              {{ alarmLevel5Count }}
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import {
  chartShowsRequest,
  bigDataAnalysisRequest,
  todayAlarmLevelRequest
} from '@/api/main/alarm-query/alarm-query'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { searchFormConfig } from '../config/form.config'
import { jobTypesRequest } from '@/api/main/device-manage/config-rules'
import { useBarChart } from '../hooks/use-bar-chart.js'
import { ElMessageBox } from 'element-plus'

//获取搜索-报警主机列表-报警类型列表
const getDeviceList = async () => {
  const { deviceInfoList } = await deviceListRequest({
    page: 1
  })
  searchFormConfig[3].options = deviceInfoList
  searchFormConfig[3].optionLabel = 'deviceName'
  searchFormConfig[3].optionValue = 'deviceName'
  const { list } = await jobTypesRequest()
  searchFormConfig[2].options = list.map((i: string) => ({
    label: i,
    value: i
  }))
}
getDeviceList()

// 查询参数
const searchParams = ref()

// 周期选择
const period = ref('day')

// 报警等级统计
const alarmLevel1Count = ref('-')
const alarmLevel2Count = ref('-')
const alarmLevel3Count = ref('-')
const alarmLevel4Count = ref('-')
const alarmLevel5Count = ref('-')

// 图表配置
const chartOptions = ref({})

// 获取图表数据
const getChartData = async () => {
  const params = {
    period: period.value,
    ...searchParams.value
  }
  const res = await chartShowsRequest(params)
  // 处理图表数据
  let chartData = res.taskChartList || []
  const { options } = useBarChart(chartData)
  chartOptions.value = options
}

// 获取当日报警统计
const getTodayAlarmLevel = async () => {
  const res = await todayAlarmLevelRequest()
  alarmLevel1Count.value = res.todayAlarmCount ?? '-'
  alarmLevel2Count.value = res.alarmLevel1Count ?? '-'
  alarmLevel3Count.value = res.alarmLevel2Count ?? '-'
  alarmLevel4Count.value = res.alarmLevel3Count ?? '-'
  alarmLevel5Count.value = res.alarmLevel4Count ?? '-'
}
getTodayAlarmLevel()

const dataAnalysis = async () => {
  const params = {
    ...searchParams.value
  }
  const { content } = await bigDataAnalysisRequest(params)
  ElMessageBox.alert(content, '大数据分析结果', {
    confirmButtonText: '确定',
    type: 'info'
  })
}

// 初始化数据
getChartData()

// 重置搜索
const clearSearch = () => {
  searchParams.value = {}
  getChartData()
}
</script>

<style lang="less" scoped>
.alarm-query-statistics {
  .content {
    margin-top: 10px;
  }

  .statistics-container {
    position: relative;

    .statistics-info {
      display: flex;
      gap: 20px;
      margin-top: 20px;

      .info-item {
        flex: 1;
        border: 1px solid #ddd;
        padding: 20px;
        border-radius: 4px;
        display: flex;
        flex-direction: column;
        align-items: center;

        .label {
          font-size: 14px;
          color: #ffffff;
          margin-bottom: 10px;
        }

        .value {
          font-size: 32px;
          font-weight: bold;
        }
      }
    }

    .period-selector {
      text-align: right;
      .selector-radio {
        vertical-align: middle;
        margin-right: 10px;
      }
    }

    .chart-container {
      height: 500px;
      width: 100%;
    }
  }
}
</style>
