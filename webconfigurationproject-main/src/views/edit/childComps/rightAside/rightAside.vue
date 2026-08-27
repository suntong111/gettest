<style lang="less">
#rightAside {
  border: 1px solid var(--el-border-color);
  background: var(--el-fill-color-light);
  height: 70%;
  overflow: auto;
  border-radius: 4px;
  width: 350px;
  .tabs {
    .el-tabs__nav-scroll {
      display: flex;
      justify-content: center;
    }
    .right-aside-tab-pane {
      padding: 0 20px;
    }
  }
}
</style>
<template>
  <div id="rightAside">
    <el-tabs class="tabs" v-model="defaultTabName">
      <el-tab-pane class="right-aside-tab-pane" name="name1" label="组件配置">
        <CompConfig :curComponent="curComponent"></CompConfig>
      </el-tab-pane>
      <el-tab-pane class="right-aside-tab-pane" name="name2" label="页面设置">
        <PageConfig :pageData="pageData"></PageConfig>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script>
import CompConfig from './childComps/compConfig/compConfig'
import PageConfig from './childComps/pageConfig'
export default {
  name: 'RightAside',
  components: {
    PageConfig,
    CompConfig
  },
  props: {
    pageData: {
      type: Object
    },
    curComponent: {
      type: Object
    }
  },
  data() {
    return {
      defaultTabName: 'name1'
    }
  }
}
</script>
