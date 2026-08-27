<style lang="less" scoped>
#text {
  width: 100%;
  height: 100%;
}
</style>

<template>
  <div id="text">
    {{ text }}
  </div>
</template>

<script>
export default {
  name: 'MyText',
  props: {
    item: {
      type: Object,
      default() {
        return {}
      }
    }
  },
  computed: {
    text() {
      return this.item.configMap.text.value
    }
  }
}
</script>
