<style lang="less">
body {
  background-color: var(--el-bg-color-page);
}
#edit {
  position: relative;
  user-select: none;
  .edit-header {
    width: 100%;
    position: fixed;
    top: 0px;
    z-index: 1;
  }
  .edit-left-aside {
    position: fixed;
    top: 84px;
    left: 20px;
  }
  .edit-main {
    position: absolute;
    left: 50%;
    top: 84px;
    transform: translateX(-50%);
  }
  .edit-right-aside {
    position: fixed;
    top: 84px;
    right: 20px;
  }
}

@media screen and (min-width: 1025px) {
  #edit {
    width: 100%;
    height: 100%;
    overflow: hidden;
  }
}

@media screen and (max-width: 1024px) {
  #edit {
    width: 1920px;
    height: 1080px;
  }
}
</style>
<template>
  <div id="edit">
    <Header
      class="edit-header"
      :dimensions="dimensions"
      @savePage="savePage"
      @previewPage="previewPage"
    ></Header>
    <LeftAside class="edit-left-aside" :configList="configList"></LeftAside>
    <Main
      class="edit-main"
      :pageData="pageData"
      :configList="configList"
      v-model:curComponent="curComponent"
      :dimensions="dimensions"
    ></Main>
    <RightAside
      class="edit-right-aside"
      :pageData="pageData"
      :curComponent="curComponent"
    ></RightAside>
    <nav-bar></nav-bar>
  </div>
</template>

<script>
import Header from './childComps/header'
import LeftAside from './childComps/leftAside'
import RightAside from './childComps/rightAside/rightAside'
import Main from './childComps/main/main'
import { deepClone } from '@/utils'
import { page } from './config/page.js'
import { handleJs, handleJson } from './config/handleData.js'
import { ElMessage } from 'element-plus'
import { uploadScreenFileRequest, screenFileRequest } from '@/api/screen/screen'
import { destroySocket } from '@/utils/socket'
import { getConfigList } from '@/plugins/config.js'

export default {
  components: {
    Header,
    LeftAside,
    RightAside,
    Main
  },
  data() {
    return {
      pageData: {},
      curComponent: {},
      dimensions: {
        width: 1920,
        height: 1080,
        zoom: 0.5
      },
      debounceTimer: null,
      id: '',
      configList: {}
    }
  },
  async created() {
    this.id = this.$route.query.id
    this.configList = await getConfigList()
    if (this.id) {
      const params = {
        fileName: this.id
      }
      try {
        const res = await screenFileRequest(params)
        this.pageData = handleJson(res, this.configList)
      } catch {
        this.pageData = deepClone(page)
      }
    }
  },
  unmounted() {
    destroySocket()
  },
  methods: {
    //页面保存到后端
    async savePage() {
      const params = {
        fileName: this.id
      }
      const data = handleJs(this.pageData)
      await uploadScreenFileRequest(params, data)
      ElMessage.success('保存成功')
    },
    //预览页面
    async previewPage() {
      await this.savePage()
      const { href } = this.$router.resolve({
        path: '/screen',
        query: {
          id: this.id
        }
      })
      window.open(href, '_blank')
    }
    /*
    //导出页面
    exportPage() {
      const json = handleJs(this.pageData)
      const blob = new Blob([json], { type: 'text/json' })
      const link = document.createElement('a')
      link.style.display = 'none'
      link.href = URL.createObjectURL(blob)
      link.setAttribute('download', `${this.pageData.url}.json`)
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
    },
    //导入页面
    importPage(file) {
      var reader = new FileReader() //新建一个FileReader
      reader.readAsText(file, 'UTF-8') //读取文件
      reader.onload = (evt) => {
        //读取文件完毕执行此函数
        this.pageData = JSON.parse(evt.target.result)
      }
    },
    */
    /*
    //保存页面数据到本地
    savePageLocal() {
      localStorage.setItem('screenPage', handleJs(this.pageData))
    },
    //获取本地保存的页面数据
    getPageLocal() {
      return localStorage.getItem('screenPage')
    },
    //防抖函数
    debounce(fn, time) {
      return (...args) => {
        clearTimeout(this.debounceTimer)
        this.debounceTimer = setTimeout(() => {
          fn.apply(this, args)
        }, time)
      }
    }
    */
  }
}
</script>
