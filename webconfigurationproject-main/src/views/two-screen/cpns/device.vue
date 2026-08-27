<template>
  <div class="device">
    <header>监控列表</header>
    <main>
      <el-scrollbar height="100%">
        <el-tree :data="treeData" @node-click="toPlay">
          <template #default="{ data }">
            <div class="tree-node-content">
              {{ data.label }}
              <div
                v-show="data.status === 'online'"
                :class="['dot', 'dot-online']"
              ></div>
              <div
                v-show="data.status === 'offline'"
                :class="['dot', 'dot-offline']"
              ></div>
            </div>
          </template>
        </el-tree>
      </el-scrollbar>
    </main>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { list as deviceListRequest } from '@/api/main/device-manage/device-manage'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { twoListToTreeSelect } from '@/utils/map-menus'

const emit = defineEmits(['play'])

//初始化数据
const treeData = ref<any>([])
const getTreeData = async () => {
  const [res1, res2] = await Promise.all([
    areaListRequest(),
    deviceListRequest()
  ])
  treeData.value = twoListToTreeSelect(
    res1.placeList ?? [],
    res2.deviceInfoList ?? [],
    'pid',
    'name',
    'placeId',
    'deviceName',
    'uuid',
    'placeId'
  )
}
getTreeData()

const toPlay = (data: any) => {
  if (!data.status) return
  emit('play', data)
}
</script>

<style lang="less" scoped>
.device {
  background: url(@/assets/img/screen/device-list.png);
  width: 273px;
  height: 673px;
  header {
    height: 70px;
    line-height: 70px;
    text-align: center;
    font-size: 20px;
    font-weight: 700;
  }
  main {
    padding: 10px 36px 20px 36px;
    height: calc(100% - 70px);
    .el-tree {
      background: transparent;
      color: #ffffff;
      :deep(.el-tree-node__content) {
        background-color: transparent;
      }
    }
    .tree-node-content {
      position: relative;
      .dot {
        width: 10px;
        height: 10px;
        border-radius: 50%;
        position: absolute;
        right: -20px;
        top: 50%;
        transform: translateY(-50%);
      }
      .dot-online {
        background-color: #09d494;
      }
      .dot-offline {
        background-color: #ff3b1d;
      }
    }
  }
}
</style>
