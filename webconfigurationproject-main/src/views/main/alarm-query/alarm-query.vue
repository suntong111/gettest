<template>
  <el-card class="alarm-query" shadow="never">
    <el-tabs v-model="activeName">
      <el-tab-pane
        v-for="item in tabs"
        :key="item.label"
        :label="item.label"
        :name="item.label"
      >
      </el-tab-pane>
    </el-tabs>
    <component :is="List" v-if="activeName === '报警列表'"></component>
    <component :is="Statistics" v-if="activeName === '报警统计'"></component>
  </el-card>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import List from './cpns/list.vue'
import Statistics from './cpns/statistics.vue'
import { useStore } from '@/store'

const tabs = [
  {
    label: '报警列表',
    cpn: List
  },
  {
    label: '报警统计',
    cpn: Statistics
  }
]
const activeName = ref('报警列表')

//初始化数据
const store = useStore()
store.getAreaList()
</script>

<style lang="less" scoped></style>
