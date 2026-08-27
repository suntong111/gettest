<template>
  <div class="example-container">
    <div class="header">
      <h2>不规则区域绘制示例</h2>
      <div class="controls">
        <el-button type="primary" @click="handleReset">重置</el-button>
        <el-button
          type="success"
          @click="handleSave"
          :disabled="!drawAreaRef?.isClosed"
        >
          保存区域
        </el-button>
        <el-button type="warning" @click="loadSavedArea" :disabled="!savedArea">
          加载已保存区域
        </el-button>
      </div>
    </div>

    <div class="tips">
      <el-alert
        v-if="!drawAreaRef?.isClosed"
        title="绘制提示"
        type="info"
        :closable="false"
      >
        <template #default>
          <ol>
            <li>在画布上依次点击创建多边形的顶点</li>
            <li>
              第一个点会显示为<span style="color: #32cd32; font-weight: bold"
                >绿色</span
              >，表示可以通过点击它来闭合区域
            </li>
            <li>至少需要 3 个点才能闭合区域</li>
            <li>点击第一个点或靠近第一个点的区域即可闭合多边形</li>
          </ol>
        </template>
      </el-alert>

      <el-alert v-else title="区域已闭合" type="success" :closable="false">
        点击蓝色区域可以触发点击事件，当前坐标数据见下方。
      </el-alert>
    </div>

    <div class="draw-container">
      <draw-area-svg
        ref="drawAreaRef"
        v-model="areaData"
        :color="colorConfig"
        @area-click="handleAreaClick"
        @closed="handleClosed"
      />
    </div>

    <div class="info-panel">
      <h3>当前区域数据（比例值 0-1）：</h3>
      <pre>{{ JSON.stringify(areaData, null, 2) }}</pre>

      <div v-if="clickInfo" class="click-info">
        <h3>区域点击事件：</h3>
        <p>点击次数：{{ clickInfo.count }}</p>
        <p>最后点击时间：{{ clickInfo.lastClickTime }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import DrawAreaSvg from './draw-area-svg.vue'
import { ElMessage } from 'element-plus'

const drawAreaRef = ref(null)
const areaData = ref([])
const savedArea = ref(null)
const clickInfo = ref(null)

// 颜色配置
const colorConfig = {
  pointColor: 'rgba(33, 150, 243, 1)', // 蓝色
  bgColor: 'rgba(33, 150, 243, 0.2)'
}

// 重置绘制
const handleReset = () => {
  drawAreaRef.value?.reset()
  clickInfo.value = null
  ElMessage.success('已重置绘制区域')
}

// 保存区域
const handleSave = () => {
  if (areaData.value && areaData.value.length >= 3) {
    savedArea.value = JSON.parse(JSON.stringify(areaData.value))
    ElMessage.success('区域已保存')
  } else {
    ElMessage.warning('请先绘制一个有效的区域')
  }
}

// 加载已保存的区域
const loadSavedArea = () => {
  if (savedArea.value) {
    areaData.value = JSON.parse(JSON.stringify(savedArea.value))
    ElMessage.success('已加载保存的区域')
  }
}

// 区域闭合事件
const handleClosed = (points) => {
  console.log('区域已闭合:', points)
  ElMessage.success('多边形已闭合！现在可以点击蓝色区域了')
}

// 点击区域事件
const handleAreaClick = ({ event, points }) => {
  console.log('区域被点击:', event, points)

  if (!clickInfo.value) {
    clickInfo.value = {
      count: 0,
      lastClickTime: ''
    }
  }

  clickInfo.value.count++
  clickInfo.value.lastClickTime = new Date().toLocaleString()

  ElMessage({
    message: `区域被点击了第 ${clickInfo.value.count} 次！`,
    type: 'success',
    duration: 1000
  })
}
</script>

<style lang="less" scoped>
.example-container {
  padding: 20px;
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f5f5f5;
}

.header {
  margin-bottom: 20px;

  h2 {
    margin: 0 0 15px 0;
    color: #333;
  }

  .controls {
    display: flex;
    gap: 10px;
  }
}

.tips {
  margin-bottom: 20px;

  ol {
    margin: 5px 0 0 0;
    padding-left: 20px;

    li {
      margin: 5px 0;
    }
  }
}

.draw-container {
  flex: 1;
  background: white;
  border: 2px solid #ddd;
  border-radius: 8px;
  margin-bottom: 20px;
  min-height: 400px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.info-panel {
  background: white;
  padding: 15px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

  h3 {
    margin: 0 0 10px 0;
    color: #333;
    font-size: 14px;
  }

  pre {
    background: #f8f8f8;
    padding: 10px;
    border-radius: 4px;
    font-size: 12px;
    max-height: 150px;
    overflow: auto;
  }

  .click-info {
    margin-top: 15px;
    padding-top: 15px;
    border-top: 1px solid #eee;

    p {
      margin: 5px 0;
      font-size: 14px;
      color: #666;
    }
  }
}
</style>
