<template>
  <video-player
    ref="videoPlayerRef"
    background-color="#032155"
    background-text-color="#ffffff"
    background-text=""
    :close-icon="closeIcon"
    :full-icon="fullIcon"
    v-model="areaData"
    @close="close"
  />
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import VideoPlayer from '@/components/video-player'
import { playRequest } from '@/api/video/video'

defineProps({
  closeIcon: {
    type: Boolean,
    default: false
  },
  fullIcon: {
    type: Boolean,
    default: false
  }
})
const emit = defineEmits(['close'])

const areaData = ref([])

const videoPlayerRef = ref()
const videoUuid = ref('')
const play = (uuid: string, subType = 'sub') => {
  videoUuid.value = uuid
  const params: any = {
    uuid,
    subType
  }
  playRequest(params).then(({ httpFlv }) => {
    videoPlayerRef.value.play(httpFlv)
  })
}

const destroy = () => {
  videoPlayerRef.value.destroy()
}
const close = () => {
  emit('close')
}

defineExpose({
  play,
  destroy,
  videoPlayerRef,
  areaData
})
</script>
<script lang="ts">
export default {
  name: 'player'
}
</script>
