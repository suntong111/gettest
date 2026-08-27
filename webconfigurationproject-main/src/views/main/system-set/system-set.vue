<template>
  <el-card class="system-set" shadow="never">
    <el-tabs v-model="activeName">
      <el-tab-pane
        v-for="item in tabs"
        :key="item.label"
        :label="item.label"
        :name="item.label"
      >
        <component :is="item.cpn"></component>
      </el-tab-pane>
    </el-tabs>
  </el-card>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import headTail from './cpns/head-tail.vue'
import videoConfig from './cpns/video-config.vue'
import TitleConfig from './cpns/title-config.vue'
import PositionSwitch from './cpns/position-switch.vue'
import DevicePosition from './cpns/device-position.vue'
import StandbyIp from './cpns/standby-ip.vue'
import DeviceRelation from './cpns/device-relation.vue'
import PositionAnalysis from './cpns/position-analysis.vue'
import PageConfig from './cpns/page-config.vue'
import AudioConfig from './cpns/audio-config.vue'
import CompanyInfo from './cpns/company-info.vue'
import SystemManual from './cpns/system-manual.vue'
const tabs = [
  {
    label: '机头机尾相机',
    cpn: headTail
  },
  {
    label: '视频播放配置',
    cpn: videoConfig
  },
  {
    label: '标题设置',
    cpn: TitleConfig
  },
  {
    label: '相机定位开关',
    cpn: PositionSwitch
  },
  {
    label: '设备位置信息',
    cpn: DevicePosition
  },
  {
    label: '备用IP',
    cpn: StandbyIp
  },
  {
    label: '设备关联信息',
    cpn: DeviceRelation
  },
  {
    label: '位置分析信息',
    cpn: PositionAnalysis
  },
  {
    label: '页面配置',
    cpn: PageConfig
  },
  {
    label: '广播文件配置',
    cpn: AudioConfig
  },
  {
    label: '企业信息配置',
    cpn: CompanyInfo
  },
  {
    label: '系统使用说明',
    cpn: SystemManual
  }
]
const activeName = ref('机头机尾相机')
</script>
