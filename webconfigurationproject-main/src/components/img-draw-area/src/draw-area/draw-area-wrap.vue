<style lang="less" scoped>
.draw-area-wrap {
  width: 100%;
  height: 100%;
  position: absolute;
  left: 0;
  top: 0;
  .wrap {
    width: 100%;
    height: 100%;
    position: absolute;
    left: 0;
    top: 0;
    .wrap-area {
      width: 100%;
      height: 100%;
    }
  }
  .draw-mask {
    width: 100%;
    height: 100%;
    position: absolute;
    left: 0;
    top: 0;
  }
  .alert {
    position: absolute;
    left: 50%;
    top: 5px;
    transform: translateX(-50%);
    padding: 0px 5px;
    background-color: #f56c6c;
    border-radius: 4px;
    color: #fff;
  }
}
.draw-area-wrap-active {
  background-color: rgba(255, 255, 255, 0.5);
}
</style>
<template>
  <div
    ref="drawAreaWrapRef"
    :class="['draw-area-wrap', { 'draw-area-wrap-active': isDrawing }]"
  >
    <context-menu :options="options" @menu-show="menuShow">
      <div class="wrap" v-for="(item, index) in region" :key="item">
        <draw-area
          ref="drawArea"
          class="wrap-area"
          :color="item.enable === 1 ? color : disableColor"
          v-model="item.point"
          :index="index"
        ></draw-area>
      </div>
      <div class="draw-mask" v-show="!isDrawing"></div>
    </context-menu>
    <div class="alert" v-show="alertVisible">{{ alertText }}</div>
  </div>
</template>

<script>
import drawArea from './draw-area'
import contextMenu from '../context-menu/context-menu'

export default {
  props: {
    modelValue: {
      type: Array
    },
    curIndex: {
      type: Number
    },
    colorArr: {
      type: Array
    },
    limit: {
      type: Number,
      default: 4
    }
  },

  emits: ['update:modelValue', 'change', 'endDraw'],
  components: {
    drawArea,
    contextMenu
  },
  data() {
    return {
      region: [],
      isDrawing: false,
      alertText: '',
      alertVisible: false,
      options: [],
      clickAreaIndex: '',
      clickAreaEnable: 0,
      color: {
        //pointColor: 'rgba(220,20,60,1)',
        //bgColor: 'rgba(220,20,60,0.3)'
        pointColor: 'rgba(225,225,0,1)',
        bgColor: 'rgba(0,0,0,0)'
      },
      disableColor: {
        //pointColor: 'rgba(0,0,0,1)',
        //bgColor: 'rgba(0,0,0,0.3)'
        pointColor: 'rgba(0,0,0,1)',
        bgColor: 'rgba(0,0,0,0)'
      }
    }
  },
  computed: {
    areaMenuList() {
      return [
        {
          text: '新建区域',
          onClick: (e) => {
            this.addArea(e)
          }
        },
        {
          text: this.clickAreaEnable === 0 ? '启用该区域' : '禁用该区域',
          onClick: (e) => {
            this.changeAreaState(e)
          }
        },
        {
          text: '删除该区域',
          onClick: (e) => {
            this.deleteArea(e)
          }
        },
        {
          text: '清空所有区域',
          onClick: (e) => {
            this.clearArea(e)
          }
        },
        {
          text: '退出绘制',
          onClick: (e) => {
            this.endArea(e)
          }
        }
      ]
    },
    noAreaMenuList() {
      return [
        {
          text: '新建区域',
          onClick: (e) => {
            this.addArea(e)
          }
        },
        {
          text: '清空所有区域',
          onClick: (e) => {
            this.clearArea(e)
          }
        },
        {
          text: '退出绘制',
          onClick: (e) => {
            this.endArea(e)
          }
        }
      ]
    }
  },
  watch: {
    modelValue: {
      handler(newVal) {
        this.region = newVal
        //清除异常数据
        const index = newVal.findIndex((item) => item.point === null)
        if (index !== -1) {
          this.region.splice(index, 1)
        }
      },
      immediate: true
    },
    region: {
      handler(newVal) {
        this.$emit('change', newVal)
        this.$emit('update:modelValue', newVal)
      },
      deep: true
    }
  },
  methods: {
    menuShow(e) {
      const area = this.getClickArea(e)
      if (area.is) {
        this.clickAreaIndex = area.index
        this.clickAreaEnable = this.region[area.index].enable
        this.options = this.areaMenuList
      } else {
        this.options = this.noAreaMenuList
      }
    },
    checkCurrentPoint() {
      const length = this.region.length
      if (this.region.length > 0 && this.region[length - 1].point === null) {
        return false
      } else {
        return true
      }
    },
    checkLength() {
      return this.region.length < this.limit
    },
    addArea() {
      //判断当前绘制是否为空
      if (!this.checkCurrentPoint()) {
        this.showAlert('当前绘制区域不能为空')
        return
      }
      //判断绘制数量是否已达限制
      if (!this.checkLength()) {
        this.showAlert('区域数量已达限制')
        this.isDrawing = false
        return
      }
      this.region.push({ enable: 1, point: null })
      this.isDrawing = true
    },
    endArea() {
      this.isDrawing = false
      this.$emit('endDraw')
    },
    getClickArea(e) {
      if (this.region.length > 0) {
        const drawAreaEls = this.$refs.drawArea
        const wrapEl = this.$refs.drawAreaWrapRef
        const x = e.clientX - wrapEl.getBoundingClientRect().left
        const y = e.clientY - wrapEl.getBoundingClientRect().top
        for (const elIndex in drawAreaEls) {
          const { path, ctx, index } = drawAreaEls[elIndex]
          if (path) {
            let is = ctx.isPointInPath(path, x, y)
            if (is) {
              return {
                is,
                index
              }
            }
          }
          if (Number(elIndex) + 1 === drawAreaEls.length) {
            return {
              is: false
            }
          }
        }
      } else {
        return {
          is: false
        }
      }
    },
    changeAreaState() {
      this.region[this.clickAreaIndex].enable =
        this.region[this.clickAreaIndex].enable === 0 ? 1 : 0
    },
    deleteArea() {
      this.region.splice(this.clickAreaIndex, 1)
      this.isDrawing = false
    },
    clearArea() {
      this.region = []
      this.isDrawing = false
    },

    showAlert(text) {
      this.timer && clearTimeout(this.timer)
      this.alertText = text
      this.alertVisible = true
      this.timer = setTimeout(() => {
        this.alertVisible = false
      }, 5000)
    }
  }
}
</script>
