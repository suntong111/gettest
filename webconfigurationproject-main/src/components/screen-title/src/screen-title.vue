<template>
  <header class="screen-title" :style="{ backgroundColor }">
    <span class="subtitle">{{ subTitle }}</span>
    <span class="title">{{ title }}</span>
    <span class="time">{{ time }}</span>

    <el-dropdown
      class="screen-dropdown screen-dropdown-home"
      placement="bottom-end"
      :teleported="false"
    >
      <button class="nav-counterclockwise" tabindex="0">主页大屏</button>
      <template #dropdown>
        <el-dropdown-menu>
          <template v-for="page in homeVisiblePages" :key="page.path">
            <el-dropdown-item @click="goToPage(page.path)">
              {{ page.name }}
            </el-dropdown-item>
          </template>
          <el-dropdown-item v-if="homeVisiblePages.length === 0" disabled>
            暂无数据
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>

    <el-dropdown
      class="screen-dropdown screen-dropdown-monitor"
      placement="bottom-end"
      :teleported="false"
    >
      <button class="nav-counterclockwise" tabindex="0">监控大屏</button>
      <template #dropdown>
        <el-dropdown-menu>
          <template v-for="page in monitorVisiblePages" :key="page.path">
            <el-dropdown-item @click="goToPage(page.path)">
              {{ page.name }}
            </el-dropdown-item>
          </template>
          <el-dropdown-item v-if="monitorVisiblePages.length === 0" disabled>
            暂无数据
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>

    <el-dropdown
      class="screen-dropdown screen-dropdown-log"
      placement="bottom-end"
      :teleported="false"
    >
      <button class="nav-clockwise" tabindex="0">报警日志</button>
      <template #dropdown>
        <el-dropdown-menu>
          <template v-for="page in logVisiblePages" :key="page.path">
            <el-dropdown-item @click="goToPage(page.path)">
              {{ page.name }}
            </el-dropdown-item>
          </template>
          <el-dropdown-item v-if="logVisiblePages.length === 0" disabled>
            暂无数据
          </el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>

    <el-dropdown
      class="screen-dropdown screen-dropdown-config"
      placement="bottom-end"
      :teleported="false"
    >
      <button class="nav-clockwise" tabindex="0">后台配置</button>
      <template #dropdown>
        <el-dropdown-menu>
          <template v-for="page in configVisiblePages" :key="page.path">
            <el-dropdown-item @click="goToPage(page.path)">
              {{ page.name }}
            </el-dropdown-item>
          </template>
          <el-dropdown-item v-if="configVisiblePages.length === 0" disabled>
            暂无数据
          </el-dropdown-item>
          <el-dropdown-item divided>{{ username }}</el-dropdown-item>
          <el-dropdown-item @click="logOut">退出登录</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </header>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { getDateTime } from '@/utils/time'
import localCache from '@/utils/cache'
import { useRouter } from 'vue-router'

const props = defineProps({
  title: {
    type: String,
    default: ''
  },
  subTitle: {
    type: String,
    default: ''
  },
  backgroundColor: {
    type: String,
    default: 'transparent'
  }
})

const userInfo = localCache.getCache('userInfo') ?? {}
const username = userInfo?.username ?? '-'
const userRightIds = new Set<string>(
  (userInfo.rightId ?? []).map((id: string | number) => String(id))
)
const hasRight = (rightId: string) => userRightIds.has(String(rightId))

const homePages = [{ path: '/screen', name: '主页大屏', rightId: '800' }]

const monitorScreenPages = [
  { path: '/twoScreen', name: '点播监控', rightId: '810' },
  { path: '/oneScreen', name: '四画面护帮监控', rightId: '810' },
  { path: '/fiveScreen', name: '六画面护帮监控', rightId: '810' },
  { path: '/threeScreen', name: '自动跟机监控', rightId: '810' },
  { path: '/fourScreen', name: '顺槽支架监控', rightId: '810' }
]

const configPages = [
  { path: '/main/userManage', name: '用户管理', divided: true, rightId: '100' },
  { path: '/main/areaManage', name: '区域管理', rightId: '200' },
  { path: '/main/deviceManage', name: '设备管理', rightId: '300' },
  { path: '/main/systemSet', name: '系统设置', rightId: '500' }
]

const logPages = [
  { path: '/main/alarmQuery', name: '报警查询', divided: true, rightId: '600' },
  { path: '/main/logManage', name: '日志查询', rightId: '700' }
]

const homeVisiblePages = computed(() =>
  homePages.filter((page) => hasRight(page.rightId))
)
const monitorVisiblePages = computed(() =>
  monitorScreenPages.filter((page) => hasRight(page.rightId))
)
const logVisiblePages = computed(() =>
  logPages.filter((page) => hasRight(page.rightId))
)
const configVisiblePages = computed(() =>
  configPages.filter((page) => hasRight(page.rightId))
)

const router = useRouter()

const logOut = () => {
  localCache.clearCache()
  router.push('/login')
}

const goToPage = (path: string) => {
  router.push(path)
}

const time = ref('')
let timer: number | null = null

const updateCurrentTime = () => {
  time.value = getDateTime()
}

onMounted(() => {
  updateCurrentTime()
  timer = setInterval(updateCurrentTime, 1000)
})

onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
  }
})
</script>
<style lang="less" scoped>
.screen-title {
  background: url(@/assets/img/screen/title.png) no-repeat;
  background-size: 100% 100%;
  width: 100%;
  height: 100px;
  position: relative;

  .title {
    position: absolute;
    left: 50%;
    top: 17px;
    transform: translateX(-50%);
    font-size: 36px;
    font-weight: 700;
    background-image: linear-gradient(
      0deg,
      #ffffff 0%,
      #ffffff 0%,
      #b7dafc 100%
    );
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
  }
  .subtitle,
  .time {
    font-size: 18px;
    position: absolute;
    top: 46px;
  }
  .subtitle {
    left: 20px;
  }
  .time {
    right: 20px;
  }
  .screen-dropdown {
    position: absolute;
    top: 37px;
  }
  .screen-dropdown-home {
    left: 240px;
  }
  .screen-dropdown-monitor {
    left: 390px;
  }
  .screen-dropdown-log {
    left: 1390px;
  }
  .screen-dropdown-config {
    left: 1540px;
  }
  .nav-clockwise {
    width: 140px;
    height: 47px;
    line-height: 47px;
    text-align: center;
    font-size: 20px;
    cursor: pointer;
    border-radius: 2px;
    color: #eaf4ff;
    z-index: 1;
    border: none;
    background: none;
    padding: 0;
    font-family: inherit;

    &::before {
      content: '';
      position: absolute;
      top: 0;
      left: 0;
      width: 100%;
      height: 100%;
      //background: rgba(9, 39, 69, 0.6);
      background-color: rgba(12, 76, 133, 0.5);
      //border: 1px solid #0c4c85;
      transform: skewX(-35deg);
      border-radius: 2px;
      z-index: -1;
      transition: all 0.3s;
    }

    &:hover::before {
      background: rgba(12, 76, 133, 0.9);
      border-color: #1a71c2;
      box-shadow: 0 0 8px rgba(26, 113, 194, 0.4);
    }
  }
  .nav-counterclockwise {
    width: 140px;
    height: 47px;
    line-height: 47px;
    text-align: center;
    font-size: 20px;
    cursor: pointer;
    border-radius: 2px;
    color: #eaf4ff;
    z-index: 1;
    border: none;
    background: none;
    padding: 0;
    font-family: inherit;

    &::before {
      content: '';
      position: absolute;
      top: 0;
      left: 0;
      width: 100%;
      height: 100%;
      //background: rgba(9, 39, 69, 0.6);
      background-color: rgba(12, 76, 133, 0.4);
      //border: 1px solid #0c4c85;
      transform: skewX(35deg);
      border-radius: 2px;
      z-index: -1;
      transition: all 0.3s;
    }

    &:hover::before {
      background: rgba(12, 76, 133, 0.9);
      border-color: #1a71c2;
      box-shadow: 0 0 8px rgba(26, 113, 194, 0.4);
    }
  }
}
</style>
