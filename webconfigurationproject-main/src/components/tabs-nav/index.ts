import { App } from 'vue'
import TabsNav from './src/tabs-nav.vue'
import { useTabsNavStore } from './store'

export default {
  install(app: App) {
    app.component(TabsNav.name, TabsNav)
    useTabsNavStore().loadLocalData()
  }
}
