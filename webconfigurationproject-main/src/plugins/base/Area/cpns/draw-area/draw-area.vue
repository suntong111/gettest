<style lang="less" scoped>
#drawPolygonArea {
  .area-canvas {
    display: block;
  }
}
</style>

<template>
  <div
    id="drawPolygonArea"
    ref="drawPolygonArea"
    style="width: 100%; height: 100%"
  >
    <canvas ref="canvasRef" class="area-canvas" @click="handleClick"></canvas>
  </div>
</template>

<script>
import { nextTick } from 'vue'
export default {
  emits: ['update:modelValue'],
  data() {
    return {
      canvas: null,
      ctx: null,
      path: null,
      //绘制的点
      pointList: [],
      //圆点的定义
      isPointExist: false, //当前点是否存在
      curMovePoint: {}, //当前移动点的坐标
      curMovePointIndex: 0, //当前移动点的下标
      resizeObserver: null
    }
  },
  props: {
    modelValue: {
      type: Array
    },
    color: {
      type: Object,
      default: () => {
        return {
          pointColor: 'rgba(220,20,60,1)',
          bgColor: 'rgba(220,20,60,0.3)',
          curPointColor: 'rgba(220,220,220,1)'
        }
      }
    },
    index: {
      type: Number
    }
  },
  computed: {
    arcInfo() {
      return {
        radius: 6,
        //curPointColor: 'rgba(220,220,220,1)',
        curPointColor: this.color.curPointColor,
        pointColor: this.color.pointColor
      }
    },
    polygonInfo() {
      return {
        borderColor: this.color.pointColor,
        bgColor: this.color.bgColor
      }
    }
  },
  watch: {
    modelValue(newVal) {
      this.pointList = []
      this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height)
      if (newVal !== null) {
        this.pointList = this.rateToPx(newVal)
        this.redraw()
      }
    },
    color() {
      this.redraw()
    }
  },
  mounted() {
    nextTick(() => {
      this.canvas = this.$refs.canvasRef
      this.canvas.width = this.$refs.drawPolygonArea.clientWidth
      this.canvas.height = this.$refs.drawPolygonArea.clientHeight
      this.ctx = this.canvas.getContext('2d')
      if (this.modelValue !== null) {
        this.pointList = this.rateToPx(this.modelValue)
        this.redraw()
      }
      this.resizeObserver = new ResizeObserver(() => {
        this.canvas.width = this.$refs.drawPolygonArea.clientWidth
        this.canvas.height = this.$refs.drawPolygonArea.clientHeight
        if (this.modelValue !== null) {
          this.pointList = this.rateToPx(this.modelValue)
          this.redraw()
        }
      })
      this.resizeObserver.observe(this.$refs.drawPolygonArea)
    })
  },
  unmounted() {
    if (this.resizeObserver) {
      this.resizeObserver.disconnect()
    }
  },
  methods: {
    //获取dom元素上点击的坐标
    getPointOnEle(e) {
      const point = {
        x: e.offsetX,
        y: e.offsetY
      }
      return point
    },
    redraw() {
      this.drawPolygon()
      this.drawKeyPoints()
    },
    //绘制多边形
    drawPolygon() {
      this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height)
      this.ctx.strokeStyle = this.polygonInfo.borderColor
      this.ctx.fillStyle = this.polygonInfo.bgColor
      this.ctx.beginPath()

      this.path = new Path2D()
      this.path.moveTo(this.pointList[0].x, this.pointList[0].y)
      this.pointList.forEach((item) => {
        this.path.lineTo(item.x, item.y)
      })

      this.path.closePath()
      this.ctx.stroke(this.path)
      this.ctx.fill(this.path)
    },
    //绘制鼠标点击的关键点
    drawKeyPoints() {
      if (this.pointList.length === 0) {
        return
      }
      let pointList = this.pointList.slice(0)
      if (!this.isPointExist) {
        let curPoint = pointList.pop()
        //绘制最新的点
        this.drawArc(curPoint.x, curPoint.y, this.arcInfo.curPointColor)
      }
      pointList.forEach((item) => {
        this.drawArc(item.x, item.y, this.arcInfo.pointColor)
      })
    },
    //绘制圆点
    drawArc(x, y, color) {
      this.ctx.beginPath()
      this.ctx.fillStyle = color
      this.ctx.arc(x, y, this.arcInfo.radius, 0, 2 * Math.PI, false)
      this.ctx.fill()
      this.ctx.closePath()
    },
    handleClick(e) {
      const point = this.getPointOnEle(e)
      for (let index = 0; index < this.pointList.length; index++) {
        let item = this.pointList[index]
        if (
          Math.abs(item.x - point.x) < this.arcInfo.radius &&
          Math.abs(item.y - point.y) < this.arcInfo.radius
        ) {
          this.isPointExist = true
          this.curMovePoint = item
          this.curMovePointIndex = index
          return
        }
      }
      this.isPointExist = false
      this.pointList.push(point)
      if (!this.isIntersection()) {
        this.drawPolygon()
        this.drawKeyPoints()
        this.$emit('update:modelValue', this.pxToRate(this.pointList))
      } else {
        //this.$Message.warning('线段不可重叠')
        this.pointList.pop()
      }
    },
    //判断新增线段是否与已有线段相交
    isIntersection() {
      if (this.pointList.length < 4) {
        return false
      }
      const lastIndex = this.pointList.length - 1
      let l11 = null
      let l12 = null
      let l21 = null
      let l22 = null
      const arr1 = this.pointList.slice(1, lastIndex)
      for (let index = 0; index < arr1.length; index++) {
        //最后的点不代表线，所以不需要遍历
        if (index === arr1.length - 1) {
          break
        }
        l11 = this.pointList[0]
        l12 = this.pointList[lastIndex]
        l21 = arr1[index]
        l22 = arr1[index + 1]
        const result = this.handleIntersection(l11, l12, l21, l22)
        if (result) {
          return result
        }
      }

      const arr2 = this.pointList.slice(0, lastIndex - 1)
      for (let index = 0; index < arr2.length; index++) {
        //最后的点不代表线，所以不需要遍历
        if (index === arr2.length - 1) {
          break
        }
        l11 = this.pointList[lastIndex - 1]
        l12 = this.pointList[lastIndex]
        l21 = arr2[index]
        l22 = arr2[index + 1]
        const result = this.handleIntersection(l11, l12, l21, l22)
        if (result) {
          return result
        }
      }
      return false
    },
    handleIntersection(p1, p2, p3, p4) {
      const crossMul = (v1, v2) => {
        return v1.x * v2.y - v1.y * v2.x
      }
      var v1 = { x: p1.x - p3.x, y: p1.y - p3.y },
        v2 = { x: p2.x - p3.x, y: p2.y - p3.y },
        v3 = { x: p4.x - p3.x, y: p4.y - p3.y },
        v = crossMul(v1, v3) * crossMul(v2, v3)
      v1 = { x: p3.x - p1.x, y: p3.y - p1.y }
      v2 = { x: p4.x - p1.x, y: p4.y - p1.y }
      v3 = { x: p2.x - p1.x, y: p2.y - p1.y }
      return v <= 0 && crossMul(v1, v3) * crossMul(v2, v3) <= 0 ? true : false
    },
    //像素转比例
    pxToRate(arr) {
      const result = []
      arr.forEach((item) => {
        result.push({
          x: Math.floor((item.x / this.canvas.width) * 100) / 100,
          y: Math.floor((item.y / this.canvas.height) * 100) / 100
        })
      })
      return result
    },
    //比例转像素
    rateToPx(arr) {
      const result = []
      arr.forEach((item) => {
        result.push({
          x: item.x * this.canvas.width,
          y: item.y * this.canvas.height
        })
      })
      return result
    }
  }
}
</script>
