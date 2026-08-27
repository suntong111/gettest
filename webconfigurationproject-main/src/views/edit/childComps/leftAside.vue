<template>
  <div id="edit-left">
    <div class="edit-left-menu">
      <el-menu
        :default-active="currentTabName"
        @select="changeTab"
        style="width: 80px"
      >
        <el-menu-item index="base">基础</el-menu-item>
        <el-menu-item index="expand">扩展</el-menu-item>
      </el-menu>
    </div>
    <div class="edit-left-content">
      <div
        class="left-content-card"
        v-for="(value, key) in currentTabList"
        :key="key"
        :draggable="true"
        @dragstart="handleDragstart($event, value.name)"
      >
        <el-icon class="content-card-icon"
          ><component :is="value.icon"
        /></el-icon>
        <span>{{ value.desc }}</span>
      </div>
    </div>
  </div>
</template>

<script>
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
export default {
  name: 'LeftAside',
  components: {
    // 动态注册所有 Element Plus 图标
    ...ElementPlusIconsVue
  },
  props: {
    configList: {
      type: Object,
      default: () => ({})
    }
  },
  data() {
    return {
      tabs: { base: [], expand: [] },
      currentTabName: 'base'
    }
  },
  computed: {
    currentTabList() {
      return this.tabs[this.currentTabName]
    }
  },
  watch: {
    configList: {
      immediate: true,
      handler(configList) {
        // 定义基础组件：时间、文本、图片、区域
        const baseComponents = ['MyTime', 'MyText', 'MyImage', 'MyArea']
        const tabs = { base: [], expand: [] }

        Object.keys(configList).forEach((key) => {
          if (baseComponents.includes(key)) {
            tabs['base'].push(configList[key])
          } else {
            tabs['expand'].push(configList[key])
          }
        })
        this.tabs = tabs
      }
    }
  },
  methods: {
    changeTab(name) {
      this.currentTabName = name
    },
    handleDragstart(e, name) {
      e.dataTransfer.setData('key', name)
    }
  }
}
</script>

<style lang="less">
#edit-left {
  border: 1px solid var(--el-border-color);
  background: var(--el-fill-color-light);
  height: 70%;
  overflow: auto;
  border-radius: 4px;
  width: 350px;
  display: flex;
  .edit-left-menu {
    border-right: 1px solid var(--el-border-color);
    .el-menu-item:hover {
      background-color: var(--el-fill-color);
    }
  }
  .edit-left-content {
    flex: 1;
    display: grid;
    align-content: start;
    justify-content: center;
    grid-template-columns: repeat(auto-fill, 26%);
    column-gap: 5.5%;
    row-gap: 10px;
    margin-top: 10px;
    .left-content-card {
      text-align: center;
      cursor: move;
      border-radius: 10px;
      border: 1px solid var(--el-border-color);
      width: 70px;
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 10px 0;
      .content-card-icon {
        font-size: 26px;
        margin-bottom: 2px;
      }
    }
  }
}
</style>
