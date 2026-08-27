//注意，引入配置js后的命名必须与组件的name属性一致
//基础
import MyTime from './base/Time/config.js'
import MyText from './base/Text/config.js'
import MyImage from './base/Image/config.js'
import MyCamera from './base/Camera/config.js'
import MySensor from './base/Sensor/config.js'
import MyArea from './base/Area/config.js'
import MyStatistic from './base/Statistic/config.js'
import MyStatus from './base/Status/config.js'
import MyAlarm from './base/Alarm/config.js'
import MyInfo from './base/Info/config.js'
import MyMonitorPlayer from './base/MonitorPlayer/config.js'

export async function getConfigList() {
  return {
    MyTime,
    MyText,
    MyImage,
    MyCamera: await MyCamera(),
    MySensor: await MySensor(),
    MyArea: await MyArea(),
    MyStatistic: await MyStatistic(),
    MyStatus,
    MyAlarm,
    MyInfo,
    MyMonitorPlayer: await MyMonitorPlayer()
  }
}
