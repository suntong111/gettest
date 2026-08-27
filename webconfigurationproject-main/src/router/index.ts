import { createRouter, createWebHashHistory, RouteRecordRaw } from 'vue-router'
import { RouteLocationNormalized } from 'vue-router'
import localCache from '@/utils/cache'

const routes: Array<RouteRecordRaw> = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/login/login.vue')
  },
  {
    path: '/',
    redirect: '/login'
  },
  {
    path: '/main',
    name: 'main',
    component: () => import('@/views/main/main.vue'),
    children: [
      {
        path: 'deviceManage',
        name: 'deviceManage',
        component: () => import('@/views/main/device-manage/device-manage.vue'),
        meta: { rightId: '300' }
      },
      {
        path: 'alarmQuery',
        name: 'alarmQuery',
        component: () => import('@/views/main/alarm-query/alarm-query.vue'),
        meta: { rightId: '600' }
      },
      {
        path: 'systemSet',
        name: 'systemSet',
        component: () => import('@/views/main/system-set/system-set.vue'),
        meta: { rightId: '500' }
      },
      {
        path: 'userManage',
        name: 'userManage',
        component: () => import('@/views/main/user-manage/user-manage.vue'),
        meta: { rightId: '100' }
      },
      {
        path: 'areaManage',
        name: 'areaManage',
        component: () => import('@/views/main/area-manage/area-manage.vue'),
        meta: { rightId: '200' }
      },
      {
        path: 'logManage',
        name: 'logManage',
        component: () => import('@/views/main/log-manage/log-manage.vue'),
        meta: { rightId: '700' }
      }
    ]
  },
  {
    path: '/oneScreen',
    name: 'oneScreen',
    component: () => import('@/views/one-screen/one-screen.vue'),
    meta: { rightId: '810' }
  },
  {
    path: '/twoScreen',
    name: 'twoScreen',
    component: () => import('@/views/two-screen/two-screen.vue'),
    meta: { rightId: '810' }
  },
  {
    path: '/threeScreen',
    name: 'threeScreen',
    component: () => import('@/views/three-screen/three-screen.vue'),
    meta: { rightId: '810' }
  },
  {
    path: '/fourScreen',
    name: 'fourScreen',
    component: () => import('@/views/four-screen/four-screen.vue'),
    meta: { rightId: '810' }
  },
  {
    path: '/fiveScreen',
    name: 'fiveScreen',
    component: () => import('@/views/five-screen/five-screen.vue'),
    meta: { rightId: '810' }
  },
  {
    path: '/edit',
    name: 'edit',
    component: () => import('@/views/edit/edit.vue'),
    meta: { rightId: '200' }
  },
  {
    path: '/screen',
    name: 'screen',
    component: () => import('@/views/screen/screen.vue'),
    meta: { rightId: '800' }
  },
  {
    path: '/notFound',
    name: 'notFound',
    component: () => import('@/views/not-found/not-found.vue')
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/notFound'
  }
]

const router = createRouter({
  history: createWebHashHistory(process.env.BASE_URL),
  routes
})

router.beforeEach((to: RouteLocationNormalized) => {
  const token = localCache.getCache('token') ?? ''

  if (token) {
    const rightId = to.meta?.rightId ? String(to.meta.rightId) : ''
    if (rightId) {
      const userInfo = localCache.getCache('userInfo') ?? {}
      const rightIds = userInfo?.rightId
      if (!rightIds.includes(rightId)) {
        return { path: '/notFound', replace: true }
      }
    }
  } else if (to.path !== '/login') {
    return { path: '/login', replace: true }
  }
})

export default router
