<template>
  <el-descriptions border :column="column">
    <el-descriptions-item
      v-for="(item, index) in descItems"
      :key="item.prop"
      :label="item.label"
      :span="item.span"
      label-align="right"
      min-width="120px"
    >
      <render
        v-if="item.render"
        :render="item.render"
        :row="data"
        :index="index"
      ></render>
      <slot v-else :name="item.slotName" :row="data" :index="index">
        {{ data[item.prop] }}
      </slot>
    </el-descriptions-item>
  </el-descriptions>
</template>

<script lang="ts">
import { defineComponent } from 'vue'
import render from './cpns/render.vue'

export default defineComponent({
  name: 'MyDescriptions',
  components: { render },
  props: {
    data: {
      type: Object,
      required: true
    },
    descItems: {
      type: Array,
      required: true
    },
    column: {
      type: Number,
      default: 3
    }
  },
  setup() {
    return {}
  }
})
</script>

<style scoped lang="less"></style>
