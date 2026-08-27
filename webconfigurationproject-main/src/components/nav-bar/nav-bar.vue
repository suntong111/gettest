<template>
  <div class="nav-bar">
    <el-dropdown placement="bottom-end">
      <span class="el-dropdown-link">
        导航栏
        <el-icon>
          <arrow-down />
        </el-icon>
      </span>
      <template #dropdown>
        <el-dropdown-menu>
          <template v-for="page in pages" :key="page.path">
            <el-dropdown-item
              v-if="hasRight(page.rightId)"
              @click="goToPage(page.path)"
              :divided="page.divided"
            >
              {{ page.name }}
            </el-dropdown-item>
          </template>
          <el-dropdown-item divided disabled>{{ username }}</el-dropdown-item>
          <el-dropdown-item @click="logOut">退出登录</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </div>
</template>

<script lang="ts" setup>
import { useRouter } from 'vue-router'
import localCache from '@/utils/cache'

const router = useRouter()

interface PageItem {
  path: string
  name: string
  divided?: boolean
  rightId: string
}

const pages: PageItem[] = [
  { path: '/screen', name: '主页大屏', rightId: '800' },
  { path: '/twoScreen', name: '点播监控', rightId: '810' },
  { path: '/oneScreen', name: '四画面护帮监控', rightId: '810' },
  { path: '/fiveScreen', name: '六画面护帮监控', rightId: '810' },
  { path: '/threeScreen', name: '自动跟机监控', rightId: '810' },
  { path: '/fourScreen', name: '顺槽支架监控', rightId: '810' },
  { path: '/main/userManage', name: '用户管理', rightId: '100' },
  { path: '/main/areaManage', name: '区域管理', rightId: '200' },
  { path: '/main/deviceManage', name: '设备管理', rightId: '300' },
  { path: '/main/systemSet', name: '系统设置', rightId: '500' },
  { path: '/main/alarmQuery', name: '报警查询', rightId: '600' },
  { path: '/main/logManage', name: '日志查询', rightId: '700' }
]

const userInfo = localCache.getCache('userInfo') ?? {}

const username = userInfo?.username ?? '-'

const hasRight = (rightId: string) => {
  return userInfo?.rightId?.includes(String(rightId))
}

const logOut = () => {
  localCache.clearCache()
  router.push('/login')
}

const goToPage = (path: string) => {
  router.push(path)
}
</script>
<script lang="ts">
export default {
  name: 'NavBar'
}
</script>

<style scoped lang="less">
.nav-bar {
  position: absolute;
  right: 20px;
  top: 24px;
  z-index: 99;
  .el-dropdown-link {
    cursor: pointer;
    display: flex;
    align-items: center;
  }
}
</style>
