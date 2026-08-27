import { App } from 'vue'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import MyIcon from '../cpns/my-icon'

export default function registerIcon(app: App) {
  //注册所有图标
  for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
    app.component(key, component)
  }
  //注册组件
  app.component(MyIcon.name, MyIcon)
}
