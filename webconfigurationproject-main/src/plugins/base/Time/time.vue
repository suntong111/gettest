<style lang="less" scoped>
#time {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
<template>
  <div id="time">
    {{ dateTime }}
  </div>
</template>

<script>
export default {
  name: 'MyTime',
  data() {
    return {
      dateTime: ''
    }
  },
  created() {
    this.dateTime = this.getDateTime()
    this.timer = setInterval(() => {
      this.dateTime = this.getDateTime()
    }, 1000)
  },
  unmounted() {
    if (this.timer) {
      clearInterval(this.timer)
    }
  },
  methods: {
    getYear(date) {
      return date.getFullYear()
    },
    getMonth(date) {
      let month = date.getMonth() + 1
      month = month < 10 ? '0' + month : month
      return month
    },
    getDay(date) {
      let day = date.getDate()
      day = day < 10 ? '0' + day : day
      return day
    },
    getHours(date) {
      let day = date.getHours()
      day = day < 10 ? '0' + day : day
      return day
    },
    getMinutes(date) {
      let day = date.getMinutes()
      day = day < 10 ? '0' + day : day
      return day
    },
    getSeconds(date) {
      let day = date.getSeconds()
      day = day < 10 ? '0' + day : day
      return day
    },
    getDateTime() {
      const nowDays = new Date()
      return `${this.getYear(nowDays)}/${this.getMonth(nowDays)}/${this.getDay(
        nowDays
      )} ${this.getHours(nowDays)}:${this.getMinutes(
        nowDays
      )}:${this.getSeconds(nowDays)}`
    }
  }
}
</script>
