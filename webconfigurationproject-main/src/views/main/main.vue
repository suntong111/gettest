<template>
  <div class="main">
    <header class="main-header">
      <div class="header-left">Web组态式AI智能监控系统</div>
      <nav-bar></nav-bar>
    </header>
    <main class="main-content">
      <el-scrollbar>
        <router-view />
      </el-scrollbar>
    </main>
  </div>
</template>

<script lang="ts" setup></script>

<style scoped lang="less">
.main {
  background-color: var(--el-bg-color-page);
}
.main-header {
  position: relative;
  height: 64px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 8%);
  background: var(--el-bg-color);
  padding: 0 var(--page-padding);
  .header-left {
    font-size: 22px;
    font-weight: var(--font-weight-bold);
    letter-spacing: 2px;
  }
}
.main-content {
  height: calc(100% - 64px);
  padding: 20px var(--page-margin);
}

@media screen and (min-width: 1025px) {
  .main {
    width: 100%;
    height: 100%;
    overflow: hidden;
  }
}

@media screen and (max-width: 1024px) {
  .main {
    width: 1920px;
    height: 1080px;
  }
}
</style>
