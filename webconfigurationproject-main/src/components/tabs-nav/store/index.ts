import { defineStore } from 'pinia'
import { ITabType } from '../types'
import router from '@/router'

export const useTabsNavStore = defineStore('tabsNav', {
  state: () => {
    return {
      tabData: [] as ITabType[]
    }
  },
  getters: {
    tabList(state) {
      return state.tabData
    }
  },
  actions: {
    loadLocalData() {
      const localData = window.localStorage.getItem('tabs-nav')
      if (localData) {
        this.tabData = JSON.parse(localData)
      }
    },
    //保存tabs到本地
    saveTabData() {
      const text = JSON.stringify(this.tabData)
      window.localStorage.setItem('tabs-nav', text)
    },
    addTab(tab: ITabType) {
      const val = this.tabData.find((i) => i.url === tab.url)
      if (!val) {
        this.tabData.push(tab)
      }
      router.push(tab.url)
      this.saveTabData()
    },
    removeTab(index: number) {
      this.tabData = this.tabList.filter((i1, i2) => i2 !== index)
      this.saveTabData()
    },
    clearTab() {
      this.tabData = []
      this.saveTabData()
    }
  }
})
