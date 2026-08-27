import { App } from 'vue'
import registerIcon from './register-icon'
import registerCustomCpns from './register-custom-cpns'

export function registerApp(app: App) {
  registerIcon(app)
  registerCustomCpns(app)
}
