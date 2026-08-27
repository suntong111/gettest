<template>
  <div class="app">
    <!--
      当路由路径和查询参数发生变化时，强制重新渲染router-view中的组件，
      以确保组件的生命周期钩子（如setup和onMounted）重新执行，实现数据的重新加载。
    -->
    <router-view :key="$route.fullPath"> </router-view>
  </div>
</template>

<script setup lang="ts"></script>

<style lang="less">
.app {
  height: 100%;
}
</style>
