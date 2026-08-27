<template>
  <div id="compConfig">
    <el-collapse v-model="activeNames" v-show="!noCurComponent">
      <el-collapse-item name="1">
        <template #title>组件基础配置</template>
        <BaseForm
          :curComponent="curComponent"
          :key="curComponent.uuid"
        ></BaseForm>
      </el-collapse-item>
      <el-collapse-item name="2">
        <template #title>组件样式配置</template>
        <StyleForm
          :curComponent="curComponent"
          :key="curComponent.uuid"
        ></StyleForm>
      </el-collapse-item>
    </el-collapse>
    <NoData :value="noCurComponent"></NoData>
  </div>
</template>

<script>
import BaseForm from './childComps/baseForm/baseForm'
import StyleForm from './childComps/styleForm'
import NoData from './childComps/noData'
export default {
  name: 'compConfig',
  components: {
    BaseForm,
    StyleForm,
    NoData
  },
  props: {
    curComponent: {
      type: Object
    }
  },
  computed: {
    noCurComponent() {
      return Object.keys(this.curComponent).length === 0
    }
  },
  data() {
    return {
      activeNames: ['1', '2']
    }
  }
}
</script>

<style scoped lang="less">
#compConfig {
  .empty {
    text-align: center;
    padding-top: 100px;
    color: #999;
  }
}
</style>
