import Time from './base/Time/time.vue'
import Image from './base/Image/image.vue'
import Text from './base/Text/text.vue'
import Camera from './base/Camera/camera.vue'
import Sensor from './base/Sensor/sensor.vue'
import Area from './base/Area/area.vue'
import Statistic from './base/Statistic/statistic.vue'
import Status from './base/Status/status.vue'
import Alarm from './base/Alarm/alarm.vue'
import Info from './base/Info/info.vue'
import MonitorPlayer from './base/MonitorPlayer/monitorPlayer.vue'

const components = [
  Time,
  Image,
  Text,
  Camera,
  Sensor,
  Area,
  Statistic,
  Status,
  Alarm,
  Info,
  MonitorPlayer
]

const install = function (Vue) {
  if (install.installed) return
  install.installed = true
  components.map((component) => Vue.component(component.name, component))
}

export default {
  install
}
