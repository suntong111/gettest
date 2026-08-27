import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

import { registerApp } from './global'

import { createPinia } from 'pinia'
const pinia = createPinia()

import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import './assets/css/theme.css'
import zhCn from 'element-plus/lib/locale/lang/zh-cn'

import 'normalize.css'
import './assets/css/index.less'

import TabsNav from '@/components/tabs-nav'

const app = createApp(App)

app.use(pinia)

app.use(router)
app.use(ElementPlus, {
  locale: zhCn
})
app.use(registerApp)
app.use(TabsNav)

//大屏编辑器相关插件
import screenElement from '@/plugins/index.js'
//大屏编辑器右键
import contextMenu from '@/components/contextMenu'
app.use(screenElement)
app.use(contextMenu)

app.mount('#app')
