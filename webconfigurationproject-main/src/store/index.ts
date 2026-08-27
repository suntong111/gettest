import { defineStore } from 'pinia'
import { listToTreeSelect } from '@/utils/map-menus'
import { list as areaListRequest } from '@/api/main/area-manage/area-manage'
import { list as deviceListRequest } from '@/api/main/area-manage/area-manage'
import { rightListRequest } from '@/api/main/user-manage/user-manage'

export const useStore = defineStore('store', {
  state: () => {
    return {
      areaData: [],
      deviceData: [],
      rightData: [],
      activeCameraUuid: null as null | string,
      isGridVisible: false,
      gridRows: 2,
      gridCols: 2
    }
  },
  getters: {
    areaList(state) {
      return listToTreeSelect(state.areaData, 'placeId', 'name', 'pid')
    },
    deviceList(state) {
      return state.deviceData
    },
    rightList(state) {
      return state.rightData
    }
  },
  actions: {
    async getAreaList() {
      const params = {
        page: 1,
        pageSize: 1000
      }
      const { placeList } = await areaListRequest(params)
      this.areaData = placeList ?? []
    },
    async getDeviceList() {
      const params = {
        page: 1,
        pageSize: 1000
      }
      const { deviceList } = await deviceListRequest(params)
      this.deviceData = deviceList ?? []
    },
    async getRightList() {
      const params = {
        page: 1,
        pageSize: 1000
      }
      const { rightList } = await rightListRequest(params)
      this.rightData = rightList ?? []
    },
    setActiveCamera(val: string | null) {
      this.activeCameraUuid = val
    },
    setGridVisible(visible: boolean) {
      this.isGridVisible = visible
    },
    setGridRows(rows: number) {
      this.gridRows = rows
    },
    setGridCols(cols: number) {
      this.gridCols = cols
    }
  }
})
