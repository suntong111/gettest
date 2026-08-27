<template>
  <header class="screen-title">
    <span class="subtitle">{{ subtitle }}</span>
    <span class="title">{{ title }}</span>
    <span class="time">{{ time }}</span>
  </header>
</template>

<script lang="ts" setup>
import { onUnmounted, ref } from 'vue'
import { getDateTime } from '@/utils/time'
import { list as titleRequest } from '@/api/main/system-set/title-config'

const props = defineProps({
  type: {
    type: String,
    required: true
  }
})

//处理时间
const time = ref('')
const updateCurrentTime = () => {
  time.value = getDateTime()
}
updateCurrentTime()
const timer = setInterval(updateCurrentTime, 1000)
onUnmounted(() => {
  timer && clearInterval(timer)
})

//处理标题
const title = ref('')
const subtitle = ref('')
const getTitle = async () => {
  const { titleList } = await titleRequest()
  const val1 = titleList.find((i) => i.screenType === '标题')
  title.value = val1 ? val1.content : ''
  const val2 = titleList.find((i) => i.screenType === props.type)
  subtitle.value = val2 ? val2.content : ''
}
getTitle()
</script>

<style lang="less" scoped>
.screen-title {
  background: url(@/assets/img/screen/title.png) no-repeat;
  background-size: 100% 100%;
  height: 100px;
  position: relative;
  .title {
    position: absolute;
    left: 50%;
    top: 17px;
    transform: translateX(-50%);
    font-size: 36px;
    font-weight: 700;
    background-image: linear-gradient(
      0deg,
      #ffffff 0%,
      #ffffff 0%,
      #b7dafc 100%
    );
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
  }
  .subtitle,
  .time {
    font-size: 20px;
    position: absolute;
    top: 42px;
  }
  .subtitle {
    left: 86px;
  }
  .time {
    right: 86px;
  }
}
</style>
