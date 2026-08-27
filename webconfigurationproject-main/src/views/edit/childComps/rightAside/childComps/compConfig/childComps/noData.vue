<style lang="less" scoped>
#noData {
  text-align: center;
  //padding-top: 100px;
  color: #999;
}
</style>

<template>
  <div id="noData" v-show="value">暂无内容</div>
</template>

<script>
export default {
  data() {
    return {}
  },
  props: {
    value: {
      type: Boolean,
      default: false
    }
  },
  created() {},
  methods: {}
}
</script>
