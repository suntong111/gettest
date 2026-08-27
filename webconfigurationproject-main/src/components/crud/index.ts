import { App } from 'vue'
import registerIcon from './src/global/register-icon'
//import registerCpns from './src/global/register-cpns'
import CRUD from './src/crud.vue'
import MyIcon from './src/cpns/my-icon'

export default {
  install(app: App) {
    registerIcon(app)
    //registerCpns(app)
    app.component(CRUD.name, CRUD)
  }
}

export { MyIcon }
