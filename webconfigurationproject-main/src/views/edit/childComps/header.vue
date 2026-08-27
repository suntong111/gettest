<style lang="less" scoped>
#header {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  box-shadow: 0 1px 4px rgba(0, 21, 41, 8%);
  position: relative;
  height: 64px;
  .ml {
    margin-left: 4px;
  }
  .header-left {
    font-size: 24px;
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    left: 20px;
  }
  .header-middle {
    position: absolute;
    left: 50%;
    top: 50%;
    transform: translate(-50%, -50%);
    display: flex;
    align-items: center;
    .header-middle-select {
      width: 110px;
    }
    .header-middle-zoom-select {
      width: 90px;
    }
    .header-middle-input-number {
      width: 100px;
    }
    .header-middle-icon-close {
      margin: 0 4px;
    }
  }
  .header-right {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    right: 100px;
  }
}
</style>
<style lang="less">
.header-popover-content {
  display: flex;
  align-items: center;
  .content-icon-close {
    margin: 0 4px;
  }
  .content-input-number {
    width: 100px;
  }
}
</style>

<template>
  <div id="header">
    <div class="header-left">组态管理</div>
    <div class="header-middle">
      <!--
      <el-select
        v-model="resolution"
        @change="resolutionChange"
        class="header-middle-select"
      >
        <el-option
          v-for="(item, index) in resolutionMap"
          :key="index"
          :value="item.label"
          >{{ item.label }}</el-option
        >
      </el-select>
      <el-divider direction="vertical" />
      -->
      <el-input-number
        :min="1"
        :max="9999"
        v-model="width"
        @blur="setWidth"
        class="header-middle-input-number"
        controls-position="right"
      ></el-input-number>
      <el-icon class="header-middle-icon-close"><Close /></el-icon>
      <el-input-number
        :min="1"
        :max="9999"
        v-model="height"
        @blur="setHeight"
        class="header-middle-input-number"
        controls-position="right"
      ></el-input-number>
      <el-divider direction="vertical" />
      <el-select v-model="dimensions.zoom" class="header-middle-zoom-select">
        <el-option :value="0.25" label="25%"></el-option>
        <el-option :value="0.5" label="50%"></el-option>
        <el-option :value="0.6" label="60%"></el-option>
      </el-select>
      <!--
      <el-divider direction="vertical" />
      控件分屏
      <el-popover placement="bottom" width="auto">
        <template #reference>
          <el-switch
            class="ml"
            :model-value="isGridVisible"
            @change="updateGridVisible"
          />
        </template>
        <template #default>
          <div class="header-popover-content">
            <el-input-number
              :min="2"
              :max="20"
              :model-value="gridRows"
              @change="updateGridRows"
              controls-position="right"
              class="content-input-number"
            ></el-input-number>
            <el-icon class="content-icon-close"><Close /></el-icon>
            <el-input-number
              :min="2"
              :max="20"
              :model-value="gridCols"
              @change="updateGridCols"
              controls-position="right"
              class="content-input-number"
            ></el-input-number>
          </div>
        </template>
      </el-popover>
      -->
    </div>
    <div class="header-right">
      <el-button type="primary" @click="$emit('previewPage')"> 预览 </el-button>
      <el-button type="primary" @click="$emit('savePage')"> 保存 </el-button>
    </div>
  </div>
</template>

<script>
import { Close, View, Upload, Download } from '@element-plus/icons-vue'
import { useStore } from '@/store'

export default {
  components: {
    Close,
    View,
    Upload,
    Download
  },
  data() {
    return {
      resolution: '标准-横屏',
      resolutionMap: [
        {
          label: '标准-横屏',
          width: 1920,
          height: 1080
        },
        {
          label: '标准-竖屏',
          width: 1080,
          height: 1920
        },
        {
          label: '4K-横屏',
          width: 3840,
          height: 2160
        },
        {
          label: '4K-竖屏',
          width: 2160,
          height: 3840
        }
      ],
      zoom: 0,
      width: this.dimensions.width,
      height: this.dimensions.height
    }
  },
  props: {
    dimensions: {
      type: Object
    }
  },
  computed: {
    isGridVisible() {
      return useStore().isGridVisible
    },
    gridRows() {
      return useStore().gridRows
    },
    gridCols() {
      return useStore().gridCols
    }
  },
  methods: {
    setWidth() {
      this.dimensions.width = this.width
    },
    setHeight() {
      this.dimensions.height = this.height
    },
    updateGridVisible(visible) {
      useStore().setGridVisible(visible)
    },
    updateGridRows(rows) {
      useStore().setGridRows(rows)
    },
    updateGridCols(cols) {
      useStore().setGridCols(cols)
    },
    resolutionChange(label) {
      const { width, height } = this.resolutionMap.find(
        (item) => item.label === label
      )
      this.dimensions.width = width
      this.dimensions.height = height
      this.width = width
      this.height = height
    },
    handleUpload(file) {
      this.$emit('importPage', file)
      return false
    }
  }
}
</script>
