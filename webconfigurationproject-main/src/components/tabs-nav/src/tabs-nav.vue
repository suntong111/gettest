<style lang="less" scoped>
.tabs-nav {
  padding: 10px 20px;
  display: flex;
  .tabs-tab {
    height: 32px;
    display: flex;
    align-items: center;
    background: #fff;
    border: 1px solid #e8eaec;
    border-radius: 3px;
    margin-right: 6px;
    color: #808695;
    padding: 0 16px;
    cursor: pointer;
    .tabs-tab-icon {
      margin-left: 6px;
      color: #808695;
    }
    .tabs-tab-icon:hover {
      color: red;
    }
  }
  .tabs-tab-active {
    color: #2d8cf0;
  }
}
</style>
<template>
  <div class="tabs-nav">
    <div
      :class="['tabs-tab', { 'tabs-tab-active': currentPath == '/main/home' }]"
      @click="toPath('/main/home')"
    >
      首页
    </div>
    <div
      v-for="(item, index) in store.tabList"
      :key="item.url"
      :class="['tabs-tab', { 'tabs-tab-active': currentPath == item.url }]"
      @click="toPath(item.url)"
    >
      <span>{{ item.name }}</span>
      <my-icon
        type="Close"
        class="tabs-tab-icon"
        @click.stop="closeTab(index)"
      />
    </div>
  </div>
</template>

<script lang="ts">
export default {
  name: 'TabsNav'
}
</script>
<script lang="ts" setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTabsNavStore } from '@/components/tabs-nav/store'

const route = useRoute()
const currentPath = computed(() => {
  return route.path
})

const store = useTabsNavStore()

const router = useRouter()
const toPath = (url: string) => {
  if (url !== currentPath.value) {
    router.push(url)
  }
}
const closeTab = (index: number) => {
  const tabList = store.tabList
  const currentIndex = tabList.findIndex((i) => i.url === currentPath.value)
  /*
   *删除的标签是当前标签的话需要进行页面跳转
   *如果当前标签右边存在标签的话，页面跳转到右标签
   *如果右边不存在标签，如果左边存在标签，那么跳转到左标签
   *如果左边不存在标签，那么跳转到首页
   */
  if (index === currentIndex) {
    if (index < tabList.length - 1) {
      const url = tabList[index + 1].url
      router.push(url)
    } else if (index > 0) {
      const url = tabList[index - 1].url
      router.push(url)
    } else {
      router.push('/main/home')
    }
  }
  //删除标签
  store.removeTab(index)
}
</script>
